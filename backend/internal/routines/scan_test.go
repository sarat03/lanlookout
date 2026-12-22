package routines

import (
	"errors"
	"testing"
	"time"

	"github.com/sarat03/lanlookout/internal/conf"
	"github.com/sarat03/lanlookout/internal/gdb"
	"github.com/sarat03/lanlookout/internal/models"
	"github.com/sarat03/lanlookout/internal/notify"
)

// Watched host: miss, miss (offline alert), back with new IP (online + IP alert).
func TestCompareHostsAlerts(t *testing.T) {
	conf.AppConfig = models.Conf{UseDB: "sqlite", DBPath: t.TempDir() + "/t.db", OfflineAfter: 2}
	gdb.Start()

	mac := "aa:bb:cc:00:00:01"
	gdb.Update("now", models.Host{Mac: mac, IP: "10.0.0.5", Name: "phone", Known: 1, Watch: 1, Now: 1})
	seen := func(ip string) map[string]models.Host {
		return map[string]models.Host{mac: {Mac: mac, IP: ip, Date: "d"}}
	}
	none := map[string]models.Host{}

	compareHosts(seen("10.0.0.5"), nil)
	compareHosts(none, nil)
	if n := len(gdb.SelectEvents(10)); n != 0 {
		t.Fatalf("1 miss should not alert, got %d events", n)
	}
	compareHosts(none, nil)
	compareHosts(none, nil) // still offline: no repeat
	compareHosts(seen("10.0.0.9"), nil)
	compareHosts(map[string]models.Host{"aa:bb:cc:00:00:02": {Mac: "aa:bb:cc:00:00:02", IP: "10.0.0.7"}}, nil)

	var kinds []string
	ev := gdb.SelectEvents(10)
	for i := len(ev) - 1; i >= 0; i-- {
		kinds = append(kinds, ev[i].Kind)
	}
	want := []string{"offline", "online", "ip", "new"}
	if len(kinds) != len(want) {
		t.Fatalf("events %v, want %v", kinds, want)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("events %v, want %v", kinds, want)
		}
	}
	if LastScan().IsZero() {
		t.Error("lastScan not set")
	}
}

func TestQuiet(t *testing.T) {
	at := func(h, m int) time.Time { return time.Date(2026, 1, 1, h, m, 0, 0, time.Local) }
	for _, tc := range []struct {
		h, m     int
		from, to string
		want     bool
	}{
		{23, 0, "22:00", "07:00", true},
		{6, 59, "22:00", "07:00", true},
		{7, 0, "22:00", "07:00", false},
		{12, 0, "09:00", "17:00", true},
		{18, 0, "09:00", "17:00", false},
		{12, 0, "", "", false},
		{12, 0, "bad", "07:00", false},
	} {
		if got := notify.Quiet(at(tc.h, tc.m), tc.from, tc.to); got != tc.want {
			t.Errorf("%+v: got %v", tc, got)
		}
	}
}

// A scan holds a snapshot of hosts; its write must not undo edits made meanwhile.
func TestScanKeepsConcurrentEdits(t *testing.T) {
	conf.AppConfig = models.Conf{UseDB: "sqlite", DBPath: t.TempDir() + "/t.db", OfflineAfter: 2}
	gdb.Start()

	gdb.Update("now", models.Host{Mac: "aa:00:00:00:00:01", IP: "10.0.0.2"})
	snap, _ := gdb.Select("now")

	edited := snap[0]
	edited.Tags, edited.Watch, edited.Name = "family", 1, "Dad"
	gdb.Update("now", edited)      // user edit during the scan
	gdb.SetPorts(snap[0].ID, "22") // security scan during the scan

	snap[0].Now, snap[0].IP = 1, "10.0.0.3"
	gdb.UpdateScan(snap[0], snap[0].Name != "", snap[0].Type != "") // scan found no name/type

	h := gdb.SelectByID(snap[0].ID)
	if h.Name != "Dad" || h.Tags != "family" || h.Watch != 1 || h.Ports != "22" || h.IP != "10.0.0.3" || h.Now != 1 {
		t.Errorf("got %+v", h)
	}
}

// Owner is never empty: new devices start Shared, and old empty rows are migrated.
func TestOwnerDefaultsShared(t *testing.T) {
	conf.AppConfig = models.Conf{UseDB: "sqlite", DBPath: t.TempDir() + "/t.db", OfflineAfter: 2}
	gdb.Start()

	compareHosts(map[string]models.Host{"aa:bb:cc:00:00:03": {Mac: "aa:bb:cc:00:00:03", IP: "10.0.0.8"}}, nil)
	gdb.Update("now", models.Host{Mac: "aa:bb:cc:00:00:04", Owner: "Sarat"})
	hosts, _ := gdb.Select("now")
	if len(hosts) != 2 {
		t.Fatalf("want 2 hosts, got %d", len(hosts))
	}
	for _, h := range hosts {
		want := models.SharedOwner
		if h.Mac == "aa:bb:cc:00:00:04" {
			want = "Sarat"
		}
		if h.Owner != want {
			t.Fatalf("%s: owner %q, want %q", h.Mac, h.Owner, want)
		}
	}
}

// A scan that failed knows nothing: its hosts keep their state, others go offline.
func TestFailedScanKeepsHostsOnline(t *testing.T) {
	conf.AppConfig = models.Conf{UseDB: "sqlite", DBPath: t.TempDir() + "/t.db", OfflineAfter: 1}
	gdb.Start()
	gdb.Update("now", models.Host{Mac: "aa:bb:cc:00:01:01", Iface: "eth0", Known: 1, Watch: 1, Now: 1})
	gdb.Update("now", models.Host{Mac: "aa:bb:cc:00:01:02", Iface: "eth1", Known: 1, Watch: 1, Now: 1})

	compareHosts(map[string]models.Host{}, map[string]error{"eth0": errors.New("no such device")})

	hosts, _ := gdb.Select("now")
	if hosts[0].Now != 1 || hosts[1].Now != 0 {
		t.Errorf("eth0 host Now=%d (want 1), eth1 host Now=%d (want 0)", hosts[0].Now, hosts[1].Now)
	}
	if n := len(gdb.SelectEvents(10)); n != 1 {
		t.Errorf("want 1 offline alert, got %d", n)
	}
	if ScanError() != "eth0: no such device" {
		t.Errorf("ScanError %q", ScanError())
	}
	compareHosts(map[string]models.Host{}, nil)
	if ScanError() != "" {
		t.Error("ScanError not cleared by a good scan")
	}
}
