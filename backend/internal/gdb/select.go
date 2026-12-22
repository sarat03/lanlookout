package gdb

import (
	"slices"

	"github.com/sarat03/lanlookout/internal/check"
	"github.com/sarat03/lanlookout/internal/models"
)

// Select - get all hosts
func Select(table string) (dbHosts []models.Host, ok bool) {

	tab := db.Table(table)
	err := tab.Find(&dbHosts).Error

	return dbHosts, !check.IfError(err)
}

// SelectByID - get host by ID
func SelectByID(id int) (host models.Host) {

	tab := db.Table("now")
	tab.First(&host, id)

	return host
}

// macsOf - all addresses of the device that has or had this one
func macsOf(mac string) []string {
	var hosts []models.Host
	db.Table("now").Where("\"MACS\" LIKE ?", "%"+mac+"%").Find(&hosts)
	for _, h := range hosts {
		if macs := h.AllMacs(); slices.Contains(macs, mac) {
			return macs
		}
	}
	return []string{mac}
}

// SelectHostByMAC - the device that has or had this address
func SelectHostByMAC(mac string) (host models.Host, ok bool) {
	hosts, _ := Select("now")
	for _, h := range hosts {
		if slices.Contains(h.AllMacs(), mac) {
			return h, true
		}
	}
	return host, false
}

// FirstSeen - date of the "new device" event of this address, "" if it's too long ago
func FirstSeen(mac string) string {
	var e models.Event
	db.Table("events").Where("\"MAC\" = ? AND \"KIND\" = ?", mac, "new").Order("\"ID\"").Limit(1).Find(&e)
	return e.Date
}

// SelectByDate - get all hosts by MAC and DATE
func SelectByDate(mac, date string) (hosts []models.Host) {

	tab := db.Table("history")
	tab.
		Where("\"MAC\" IN ?", macsOf(mac)).
		Where("\"DATE\" LIKE ?", date+"%").
		Find(&hosts)

	return hosts
}

// SelectLatest - get latest hosts by MAC
func SelectLatest(mac string, number int) (hosts []models.Host) {

	tab := db.Table("history")
	tab.
		Where("\"MAC\" IN ?", macsOf(mac)).
		Order("\"DATE\" DESC").
		Limit(number).
		Find(&hosts)

	return hosts
}

// SelectEvents - latest events, newest first
func SelectEvents(number int) (events []models.Event) {

	tab := db.Table("events")
	tab.Order("\"ID\" DESC").Limit(number).Find(&events)

	return events
}

// SelectByIP - hosts with this IP
func SelectByIP(ip string) (hosts []models.Host) {
	db.Table("now").Where("\"IP\" = ?", ip).Find(&hosts)
	return hosts
}
