package arp

import (
	"errors"
	"log/slog"
	"net"
	"os/exec"
	"strings"
	"time"

	"github.com/sarat03/lanlookout/internal/check"
	"github.com/sarat03/lanlookout/internal/models"
)

var arpArgs string

func scanIface(iface string) (string, error) {
	var cmd *exec.Cmd

	if arpArgs != "" {
		cmd = exec.Command("arp-scan", "-glNx", arpArgs, "-I", iface)
	} else {
		cmd = exec.Command("arp-scan", "-glNx", "-I", iface)
	}
	return run(cmd)
}

func scanStr(str string) (string, error) {
	return run(exec.Command("arp-scan", strings.Split(str, " ")...))
}

func run(cmd *exec.Cmd) (string, error) {

	out, err := cmd.Output()
	slog.Debug(cmd.String())

	// "exit status 1" says nothing; the reason is on stderr
	var exit *exec.ExitError
	if errors.As(err, &exit) && len(exit.Stderr) > 0 {
		err = errors.New("arp-scan: " + strings.TrimSpace(string(exit.Stderr)))
	}
	check.IfError(err)

	return string(out), err
}

// parseOutput - "ip<TAB>mac<TAB>vendor" lines. Anything else is skipped: without -x
// arp-scan also prints a header and a summary.
func parseOutput(text, iface string) []models.Host {
	var foundHosts = []models.Host{}

	p := strings.Split(text, "\n")

	for _, host := range p {
		p := strings.Split(host, "\t")
		if len(p) < 2 || net.ParseIP(p[0]) == nil {
			continue
		}
		if _, err := net.ParseMAC(p[1]); err != nil {
			continue
		}

		var oneHost models.Host
		oneHost.Iface = iface
		oneHost.IP = p[0]
		oneHost.Mac = p[1]
		if len(p) > 2 { // no vendor with -q
			oneHost.Hw = p[2]
		}
		oneHost.Date = time.Now().Format("2006-01-02 15:04:05")
		oneHost.Now = 1
		foundHosts = append(foundHosts, oneHost)
	}

	return foundHosts
}

// Scan all interfaces. failed holds the error of every interface that couldn't be
// scanned: nothing is known about its hosts, so they must not be marked offline.
func Scan(ifaces, args string, strs []string) (foundHosts []models.Host, failed map[string]error) {
	var text string
	var err error
	var p []string
	failed = map[string]error{}
	arpArgs = args

	if ifaces != "" {

		p = strings.Split(ifaces, " ")

		for _, iface := range p {
			slog.Debug("Scanning interface " + iface)
			text, err = scanIface(iface)
			if err != nil {
				failed[iface] = err
			}
			slog.Debug("Found IPs: \n" + text)

			foundHosts = append(foundHosts, parseOutput(text, iface)...)
		}
	}

	for _, s := range strs {
		slog.Debug("Scanning string " + s)
		text, err = scanStr(s)
		slog.Debug("Found IPs: \n" + text)
		p = strings.Split(s, " ")
		iface := p[len(p)-1]
		if err != nil {
			failed[iface] = err
		}

		foundHosts = append(foundHosts, parseOutput(text, iface)...)
	}

	return foundHosts, failed
}
