package routines

import (
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/sarat03/lanlookout/internal/arp"
	"github.com/sarat03/lanlookout/internal/check"
	"github.com/sarat03/lanlookout/internal/conf"
	"github.com/sarat03/lanlookout/internal/gdb"
	"github.com/sarat03/lanlookout/internal/identify"
	"github.com/sarat03/lanlookout/internal/influx"
	"github.com/sarat03/lanlookout/internal/leases"
	"github.com/sarat03/lanlookout/internal/models"
	"github.com/sarat03/lanlookout/internal/mqtt"
	"github.com/sarat03/lanlookout/internal/notify"
	"github.com/sarat03/lanlookout/internal/prometheus"
)

func startScan(quit chan bool) {

	for {
		foundHosts, failed := arp.Scan(conf.AppConfig.Ifaces, conf.AppConfig.ArpArgs, conf.AppConfig.ArpStrs)

		// Make map of found hosts
		foundHostsMap := make(map[string]models.Host)
		for _, fHost := range foundHosts {
			foundHostsMap[fHost.Mac] = fHost
		}

		// Leases only add hosts arp-scan missed; arp data wins.
		if conf.AppConfig.DHCPLeases != "" {
			lHosts, err := leases.Read(conf.AppConfig.DHCPLeases)
			if err != nil {
				failed[leases.Iface] = err
			}
			for _, lHost := range lHosts {
				if _, ok := foundHostsMap[lHost.Mac]; !ok {
					foundHostsMap[lHost.Mac] = lHost
				}
			}
		}

		select {
		case <-quit: // restarted while scanning: the new routine does the compare
			return
		default:
		}
		export(compareHosts(foundHostsMap, failed))

		select {
		case <-quit:
			return
		case <-time.After(time.Duration(max(conf.AppConfig.Timeout, 1)) * time.Second):
		}
	}
}

// offlineAfter - missed scans before a watched host counts as offline.
// arp-scan sometimes misses a reply; raise OFFLINE_AFTER if alerts flap.
func offlineAfter() int {
	return max(conf.AppConfig.OfflineAfter, 1)
}

// lastScan - when compareHosts last finished, for the "Scan now" button
var lastScan time.Time

// LastScan - time the last scan finished (zero before the first one)
func LastScan() time.Time {
	compareMu.Lock()
	defer compareMu.Unlock()
	return lastScan
}

// scanErr - what the last scan couldn't check, "" = all good
var scanErr string

// ScanError - why some devices may be out of date, for the warning in the UI
func ScanError() string {
	compareMu.Lock()
	defer compareMu.Unlock()
	return scanErr
}

func joinErrors(failed map[string]error) string {
	list := make([]string, 0, len(failed))
	for iface, err := range failed {
		list = append(list, iface+": "+err.Error())
	}
	slices.Sort(list)
	return strings.Join(list, "; ")
}

// misses - consecutive missed scans per device (its first MAC).
// ponytail: in memory, so a restart can repeat one offline alert.
var misses = map[string]int{}

// compareMu - a rescan can start while the old scan goroutine is still comparing.
var compareMu sync.Mutex

// exportMu - one export at a time, so an older scan can't overwrite a newer one halfway
var exportMu sync.Mutex

// export - send the hosts to InfluxDB and MQTT. Without compareMu: an unreachable
// server takes seconds to time out, and the API must not wait for that.
func export(hosts []models.Host) {
	exportMu.Lock()
	defer exportMu.Unlock()

	if conf.AppConfig.InfluxEnable {
		influx.Add(conf.AppConfig, hosts)
	}
	if conf.AppConfig.MqttURL != "" {
		mqtt.Add(hosts)
	}
}

// compareHosts - returns the known hosts with their new state. failed: interfaces that couldn't be scanned. Their missing hosts keep
// the last known state, a broken scan is not "everyone left".
func compareHosts(foundHostsMap map[string]models.Host, failed map[string]error) (scanned []models.Host) {

	compareMu.Lock()
	defer compareMu.Unlock()

	allHosts, ok := gdb.Select("now")
	if !ok {
		return nil
	}

	for _, aHost := range allHosts {

		// Any address of a linked device counts; the current one wins.
		macs := aHost.AllMacs()
		fHost, exists := foundHostsMap[aHost.Mac]
		for _, mac := range macs {
			if f, ok := foundHostsMap[mac]; ok && !exists {
				fHost, exists = f, true
			}
			if mac != aHost.Mac {
				delete(foundHostsMap, mac)
			}
		}
		if _, unknown := failed[aHost.Iface]; !exists && unknown {
			continue
		}
		oldIP := aHost.IP
		hadName, hadType := aHost.Name != "", aHost.Type != ""
		if exists {

			aHost.Iface = fHost.Iface
			aHost.IP = fHost.IP
			aHost.Date = fHost.Date
			aHost.Now = 1

			// Retry names the first lookup missed (DNS may learn them later).
			// A name set by the user is never overwritten.
			if aHost.Name == "" {
				aHost.Name, aHost.DNS = check.DNS(aHost)
				if aHost.Name == "" {
					aHost.Name = fHost.Name // from DHCP lease, if any
				}
			}

			delete(foundHostsMap, aHost.Mac)
			if fHost.Mac != "" && fHost.Mac != aHost.Mac {
				aHost.Mac, aHost.Hw = fHost.Mac, fHost.Hw
				gdb.UpdateFields(aHost.ID, map[string]any{"MAC": aHost.Mac, "HW": aHost.Hw})
			}

			if conf.AppConfig.IdentifyEnable {
				identify.Apply(&aHost)
			}
			if aHost.Hostname == "" {
				aHost.Hostname = fHost.Name
			}

			if aHost.Watch == 1 && misses[macs[0]] >= offlineAfter() {
				notify.Status(aHost)
			}
			misses[macs[0]] = 0

			if aHost.Known == 1 && oldIP != "" && oldIP != aHost.IP {
				notify.IPChange(aHost, oldIP)
			}

		} else {
			aHost.Now = 0
			misses[macs[0]]++
			if aHost.Watch == 1 && misses[macs[0]] == offlineAfter() {
				notify.Status(aHost)
			}
		}
		gdb.UpdateScan(aHost, !hadName && aHost.Name != "", !hadType && aHost.Type != "")

		aHost.ID = 0
		aHost.Date = time.Now().Format("2006-01-02 15:04:05")
		gdb.Update("history", aHost)

		if conf.AppConfig.PrometheusEnable {
			prometheus.Add(aHost)
		}
		scanned = append(scanned, aHost)
	}

	for _, fHost := range foundHostsMap {

		if name, dns := check.DNS(fHost); name != "" {
			fHost.Name, fHost.DNS = name, dns
		}
		if conf.AppConfig.IdentifyEnable {
			identify.Apply(&fHost)
		}
		if fHost.Hostname == "" {
			fHost.Hostname = fHost.Name
		}
		notify.Unknown(fHost) // Log and Shoutrrr

		gdb.Update("now", fHost)
	}

	lastScan = time.Now()
	scanErr = joinErrors(failed)
	return scanned
}
