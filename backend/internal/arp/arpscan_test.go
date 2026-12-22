package arp

import (
	"os"
	"testing"
)

func TestParseOutputSkipsNoise(t *testing.T) {
	out := "Interface: eth0, type: EN10MB, MAC: 00:00:00:00:00:01, IPv4: 10.0.0.1\n" +
		"Starting arp-scan 1.10.0 with 256 hosts\n" +
		"10.0.0.5\taa:bb:cc:00:00:01\tApple, Inc.\n" +
		"10.0.0.6\taa:bb:cc:00:00:02\n" +
		"foo\tbar\tbaz\n\n" +
		"2 packets received by filter, 0 packets dropped by kernel\n"
	h := parseOutput(out, "eth0")
	if len(h) != 2 || h[0].Hw != "Apple, Inc." || h[1].IP != "10.0.0.6" || h[1].Hw != "" {
		t.Fatalf("got %+v", h)
	}
}

func TestScanReportsFailedInterface(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\ncase \"$*\" in *bad0*) echo 'no such device' >&2; exit 1;; esac\n" +
		"printf '10.0.0.5\\taa:bb:cc:00:00:01\\tX\\n'\n"
	if err := os.WriteFile(dir+"/arp-scan", []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))

	hosts, failed := Scan("eth0 bad0", "", []string{"-glNx -I bad0.7"})
	if len(hosts) != 1 || len(failed) != 2 || failed["bad0"] == nil || failed["bad0.7"] == nil {
		t.Fatalf("hosts %+v, failed %v", hosts, failed)
	}
	if got := failed["bad0"].Error(); got != "arp-scan: no such device" {
		t.Errorf("error %q", got)
	}
}
