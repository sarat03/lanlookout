package routines

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/sarat03/lanlookout/internal/gdb"
	"github.com/sarat03/lanlookout/internal/models"
)

// Linking: one device, several MAC addresses. Phones make up a private address and may
// change it, and then look like a new device. Nothing is linked without the user: names
// are easy to fake, so a match is only ever a suggestion.

var errNoHost = errors.New("no such host")

// Suggestion - host ID may be the same device as host Into
type Suggestion struct {
	ID       int
	Into     int
	Name     string
	IntoName string
	Mac      string
	Reasons  []string
}

// Link - host id is really host into: keep the name, owner, tags and history of into,
// and the address and state of whichever was seen last.
func Link(id, into int) error {

	compareMu.Lock() // not in the middle of a scan
	defer compareMu.Unlock()

	gone, kept := gdb.SelectByID(id), gdb.SelectByID(into)
	if gone.ID == 0 || kept.ID == 0 || id == into {
		return errNoHost
	}

	cur := kept
	if gone.Now > kept.Now || (gone.Now == kept.Now && gone.Date > kept.Date) {
		cur = gone
	}
	fields := map[string]any{
		"MAC": cur.Mac, "MACS": strings.Join(append(kept.AllMacs(), gone.AllMacs()...), ","),
		"IFACE": cur.Iface, "IP": cur.IP, "HW": cur.Hw, "DATE": cur.Date, "NOW": cur.Now, "DNS": cur.DNS,
		"MODEL": either(cur.Model, kept.Model), "OS": either(cur.OS, kept.OS), "SERVICES": cur.Services,
		"PORTS": cur.Ports, "HOSTNAME": either(cur.Hostname, kept.Hostname),
		"NAME": either(kept.Name, gone.Name), "TYPE": either(kept.Type, gone.Type), "TAGS": either(kept.Tags, gone.Tags),
	}
	if kept.Owner == models.SharedOwner {
		fields["OWNER"] = either(gone.Owner, kept.Owner)
	}
	if !gdb.UpdateFields(into, fields) {
		return errors.New("could not save the link")
	}
	gdb.Delete("now", id)
	return nil
}

// Unlink - this address is another device after all. Its history goes with it.
func Unlink(id int, mac string) error {

	compareMu.Lock()
	defer compareMu.Unlock()

	host := gdb.SelectByID(id)
	macs := host.AllMacs()
	i := slices.Index(macs, mac)
	if host.ID == 0 || i < 0 || len(macs) < 2 {
		return errNoHost
	}

	other := models.Host{Mac: mac, Date: host.Date, Iface: host.Iface, NoLink: strconv.Itoa(id)}
	macs = slices.Delete(macs, i, i+1)
	fields := map[string]any{"MACS": strings.Join(macs, ",")}
	if len(macs) == 1 {
		fields["MACS"] = ""
	}
	if host.Mac == mac { // it was the active one: the state is about the other device
		other.IP, other.Hw, other.Now, other.Hostname, other.Model, other.OS = host.IP, host.Hw, host.Now, host.Hostname, host.Model, host.OS
		fields["MAC"], fields["NOW"], fields["HOSTNAME"] = macs[len(macs)-1], 0, ""
	}
	if !gdb.UpdateFields(id, fields) {
		return errors.New("could not save")
	}
	gdb.Update("now", other)
	return nil
}

// NoLink - never suggest this pair again
func NoLink(id, into int) error {
	host := gdb.SelectByID(id)
	if host.ID == 0 {
		return errNoHost
	}
	list := append(ids(host.NoLink), strconv.Itoa(into))
	gdb.UpdateFields(id, map[string]any{"NOLINK": strings.Join(list, ",")})
	return nil
}

func ids(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ',' })
}

func either(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// Suggestions - newer devices with a private address that look like an older, gone one
func Suggestions() []Suggestion {

	list := []Suggestion{}
	hosts, _ := gdb.Select("now")

	for _, h := range hosts {
		if !h.PrivateMac() || h.Macs != "" {
			continue
		}
		first := gdb.FirstSeen(h.Mac)
		var best Suggestion
		bestScore, tie := 0, false
		for _, old := range hosts {
			if old.ID >= h.ID || slices.Contains(ids(h.NoLink), strconv.Itoa(old.ID)) {
				continue
			}
			score, reasons := match(h, old, first)
			switch {
			case score > bestScore:
				bestScore, tie = score, false
				best = Suggestion{ID: h.ID, Into: old.ID, Name: title(h), IntoName: title(old), Mac: h.Mac, Reasons: reasons}
			case score == bestScore:
				tie = true
			}
		}
		if bestScore > 0 && !tie { // two equally good: a guess, so say nothing
			list = append(list, best)
		}
	}
	return list
}

func title(h models.Host) string {
	return either(h.Name, either(h.Hostname, either(h.IP, h.Mac)))
}

// swapTime - how soon after the old address goes quiet the new one shows up
const swapTime = time.Hour

// match - 0 = not a match. first: when h was first seen, "" = unknown
func match(h, old models.Host, first string) (score int, reasons []string) {

	if h.Now == 1 && old.Now == 1 || first != "" && old.Date > first {
		return 0, nil // seen at the same time: two devices
	}

	name := sharedName(h, old)
	if name != "" {
		score += 4
		reasons = append(reasons, "same name \""+name+"\"")
	}
	model := h.Model != "" && h.Model == old.Model
	if model {
		score += 2
		reasons = append(reasons, "same model "+h.Model)
	}
	soon := false
	const layout = "2006-01-02 15:04:05"
	if t1, err := time.Parse(layout, first); err == nil {
		if t0, err := time.Parse(layout, old.Date); err == nil && t1.Sub(t0) <= swapTime {
			soon = true
			score++
			reasons = append(reasons, "appeared when the other one disappeared")
		}
	}
	if name == "" && !(model && soon) {
		return 0, nil
	}
	return score, reasons
}

// generic - names many devices share: "iPhone", "iPad-2", "iPhone 15 Pro", "Galaxy-S24"
var generic = regexp.MustCompile(`^(apple|iphone|ipad|ipod|macbook|imac|mac|watch|appletv|tv|android|phone|tablet|laptop|desktop|galaxy|samsung|pixel|google|unknown|unnamed|device|host|localhost|wlan|dhcp|client|pro|max|plus|mini|air|ultra|fold|flip|se|fe|[as]?\d+)+$`)

var notAlnum = regexp.MustCompile(`[^\p{L}\p{N}]+`)

func sharedName(a, b models.Host) string {
	names := func(h models.Host) map[string]string {
		m := map[string]string{}
		for _, n := range append(strings.Fields(h.DNS), h.Hostname, h.Name) {
			n, _, _ = strings.Cut(n, ".") // sams-iphone.lan
			key := notAlnum.ReplaceAllString(strings.ToLower(n), "")
			if len(key) > 3 && !generic.MatchString(key) {
				m[key] = n
			}
		}
		return m
	}
	other := names(b)
	var found []string
	for key, n := range names(a) {
		if _, ok := other[key]; ok {
			found = append(found, n)
		}
	}
	if len(found) == 0 {
		return ""
	}
	return slices.Min(found)
}
