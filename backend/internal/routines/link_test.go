package routines

import (
	"testing"

	"github.com/sarat03/lanlookout/internal/conf"
	"github.com/sarat03/lanlookout/internal/gdb"
	"github.com/sarat03/lanlookout/internal/models"
)

const oldMac, newMac = "a2:00:00:00:00:01", "b6:00:00:00:00:02"

func linkSetup(t *testing.T) {
	conf.AppConfig = models.Conf{UseDB: "sqlite", DBPath: t.TempDir() + "/t.db", OfflineAfter: 2}
	gdb.Start()
}

func found(macs ...string) map[string]models.Host {
	m := map[string]models.Host{}
	for _, mac := range macs {
		m[mac] = models.Host{Mac: mac, IP: "10.0.0.9", Iface: "eth0", Date: "2026-12-22 10:00:00"}
	}
	return m
}

func TestLinkFollowsMacChanges(t *testing.T) {
	linkSetup(t)
	gdb.Update("now", models.Host{Mac: oldMac, Name: "Sam's phone", Owner: "Sam", Known: 1, Date: "2026-12-22 08:00:00"})
	compareHosts(found(oldMac), nil)
	compareHosts(found(newMac), nil)
	hosts, _ := gdb.Select("now")
	if len(hosts) != 2 {
		t.Fatalf("before linking: %d hosts", len(hosts))
	}

	if err := Link(2, 1); err != nil {
		t.Fatal(err)
	}
	compareHosts(found(newMac), nil)
	compareHosts(found(oldMac), nil)         // and back
	compareHosts(found(oldMac, newMac), nil) // both: still one device
	hosts, _ = gdb.Select("now")
	if len(hosts) != 1 {
		t.Fatalf("after linking: %d hosts", len(hosts))
	}
	h := hosts[0]
	if h.ID != 1 || h.Name != "Sam's phone" || h.Owner != "Sam" || h.Known != 1 || h.Now != 1 || h.Mac != oldMac || h.AllMacs()[1] != newMac {
		t.Fatalf("got %+v", h)
	}
	if n := len(gdb.SelectLatest(newMac, 100)); n != 5 { // 5 scans for the device, whichever MAC is asked for
		t.Errorf("history has %d rows, want 5", n)
	}

	if err := Unlink(1, newMac); err != nil {
		t.Fatal(err)
	}
	hosts, _ = gdb.Select("now")
	if len(hosts) != 2 || hosts[0].Macs != "" || hosts[0].Now != 1 || hosts[1].Mac != newMac || hosts[1].Known != 0 {
		t.Fatalf("after unlinking: %+v", hosts)
	}
	if Link(1, 1) == nil || Link(1, 99) == nil || Unlink(1, oldMac) == nil {
		t.Error("nonsense accepted")
	}
}

func TestUnlinkActiveAddress(t *testing.T) {
	linkSetup(t)
	gdb.Update("now", models.Host{Mac: newMac, Macs: oldMac + "," + newMac, Name: "Sam", Now: 1, IP: "10.0.0.9", Known: 1})
	if err := Unlink(1, newMac); err != nil {
		t.Fatal(err)
	}
	hosts, _ := gdb.Select("now")
	if hosts[0].Mac != oldMac || hosts[0].Now != 0 || hosts[1].Now != 1 || hosts[1].Name != "" || hosts[1].Known != 0 {
		t.Fatalf("got %+v", hosts)
	}
}

func TestMatch(t *testing.T) {
	const first = "2026-12-22 10:00:00"
	for name, tc := range map[string]struct {
		h, old models.Host
		want   bool
	}{
		"same announced name, renamed by the user": {models.Host{Hostname: "Sams-iPhone", Now: 1}, models.Host{Name: "Dad", Hostname: "sams-iphone.local", Date: "2026-12-01 10:00:00"}, true},
		"generic name":            {models.Host{Hostname: "iPhone", Now: 1}, models.Host{Hostname: "iPhone", Date: "2026-12-22 09:58:00"}, false},
		"generic name with model": {models.Host{Name: "iPhone 15 Pro", Now: 1}, models.Host{Name: "iPhone-15-Pro", Date: "2026-12-22 09:58:00"}, false},
		"both online":             {models.Host{Hostname: "Sams-iPhone", Now: 1}, models.Host{Hostname: "Sams-iPhone", Now: 1}, false},
		"both online earlier":     {models.Host{Hostname: "Sams-iPhone", Now: 1}, models.Host{Hostname: "Sams-iPhone", Date: "2026-12-22 11:00:00"}, false},
		"same model right after":  {models.Host{Model: "iPhone15,2", Now: 1}, models.Host{Model: "iPhone15,2", Date: "2026-12-22 09:58:00"}, true},
		"same model days later":   {models.Host{Model: "iPhone15,2", Now: 1}, models.Host{Model: "iPhone15,2", Date: "2026-12-19 09:58:00"}, false},
		"nothing but timing":      {models.Host{Now: 1}, models.Host{Date: "2026-12-22 09:58:00"}, false},
	} {
		if score, reasons := match(tc.h, tc.old, first); (score > 0) != tc.want {
			t.Errorf("%s: score %d %v", name, score, reasons)
		}
	}
}

func TestSuggestions(t *testing.T) {
	linkSetup(t)
	gdb.Update("now", models.Host{Mac: oldMac, Name: "Dad", Hostname: "Sams-iPhone", Date: "2026-12-20 08:00:00"})
	gdb.Update("now", models.Host{Mac: newMac, Hostname: "Sams-iPhone", Now: 1, Date: "2026-12-22 10:00:00"})
	gdb.Update("now", models.Host{Mac: "00:11:22:00:00:03", Hostname: "Sams-iPhone", Date: "2026-12-21 10:00:00"}) // real MAC: can't have changed

	s := Suggestions()
	if len(s) != 1 || s[0].ID != 2 || s[0].Into != 1 || s[0].IntoName != "Dad" {
		t.Fatalf("got %+v", s)
	}
	NoLink(2, 1)
	if s := Suggestions(); len(s) != 0 {
		t.Fatalf("dismissed but still there: %+v", s)
	}

	// Two old devices match equally well
	gdb.Update("now", models.Host{Mac: "a2:00:00:00:00:04", Hostname: "Kids-iPad", Date: "2026-12-20 08:00:00"})
	gdb.Update("now", models.Host{Mac: "a2:00:00:00:00:05", Hostname: "Kids-iPad", Date: "2026-12-20 08:00:00", NoLink: "4"})
	gdb.Update("now", models.Host{Mac: "a2:00:00:00:00:06", Hostname: "Kids-iPad", Now: 1, Date: "2026-12-22 10:00:00"})
	if s := Suggestions(); len(s) != 0 {
		t.Fatalf("ambiguous match suggested: %+v", s)
	}
}
