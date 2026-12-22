package api

import (
	"log/slog"
	"net"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/sarat03/lanlookout/internal/check"
	"github.com/sarat03/lanlookout/internal/gdb"
	"github.com/sarat03/lanlookout/internal/models"
	"github.com/sarat03/lanlookout/internal/mqtt"
	"github.com/sarat03/lanlookout/internal/prometheus"
)

// getAllHosts godoc
// @Summary      Get all hosts
// @Description  Retrieve all hosts from the database
// @Tags         hosts
// @Produce      json
// @Success      200  {array}   models.Host
// @Router       /all [get]
func getAllHosts(c *gin.Context) {
	allHosts, _ := gdb.Select("now")
	c.IndentedJSON(http.StatusOK, allHosts)
}

// getHost godoc
// @Summary      Get host by ID
// @Description  Retrieve detailed information about a host by its unique ID
// @Tags         hosts
// @Produce      json
// @Param        id   path      string  true  "Host ID"
// @Success      200  {object}  models.Host
// @Router       /host/{id} [get]
func getHost(c *gin.Context) {
	idStr := c.Param("id")
	host := getHostByID(idStr) // functions.go
	if host.ID == 0 {
		c.IndentedJSON(http.StatusNotFound, "Host not found")
		return
	}
	_, host.DNS = check.DNS(host)
	c.IndentedJSON(http.StatusOK, host)
}

// delHost godoc
// @Summary      Delete host
// @Description  Remove a host from the database by its unique ID
// @Tags         hosts
// @Produce      json
// @Param        id   path      string  true  "Host ID"
// @Success      200  {string}  string  "OK"
// @Router       /host/del/{id} [get]
func delHost(c *gin.Context) {
	idStr := c.Param("id")
	host := getHostByID(idStr) // functions.go
	gdb.Delete("now", host.ID)
	if host.Mac != "" {
		gdb.DeleteHistoryByMAC(host.AllMacs())
		forget(host)
	}
	slog.Info("Deleting from DB", "host", host)
	c.IndentedJSON(http.StatusOK, "OK")
}

// forget - a removed host must not stay "up" in the integrations
func forget(host models.Host) {
	prometheus.Remove(host)
	go mqtt.Remove(host)
}

// addHost godoc
// @Summary      Add host manually
// @Description  Add host by MAC, with optional Name, IP, Hardware
// @Description  Returns `models.Host` with this MAC form DB, either just added or existing
// @Tags         hosts
// @Produce      json
// @Param        mac   path      string  true   "Host MAC"
// @Param        name  query     string  false  "Name"
// @Param        ip    query     string  false  "IP"
// @Param        hw    query     string  false  "Hardware"
// @Success      200  {object}  models.Host
// @Router       /host/add/{mac} [get]
func addHost(c *gin.Context) {

	// Same form as arp-scan prints, or the next scan adds the device a second time.
	hw, err := net.ParseMAC(c.Param("mac"))
	if err != nil || len(hw) != 6 {
		c.IndentedJSON(http.StatusBadRequest, "Not a MAC address")
		return
	}
	mac := hw.String()

	host, exists := gdb.SelectHostByMAC(mac)
	if exists {
		slog.Warn("Host with this MAC already exists", "host", host)
	} else {
		gdb.Update("now", models.Host{Mac: mac, Name: c.Query("name"), IP: c.Query("ip"), Hw: c.Query("hw")})
		host, _ = gdb.SelectHostByMAC(mac)

		slog.Info("Added host to DB", "host", host)
	}

	c.IndentedJSON(http.StatusOK, host)
}

// editHost godoc
// @Summary      Edit host
// @Description  Update a host's name and optionally toggle its "known" status.
// @Description  Names with / ? or # don't fit in the path, use /host/meta/{id} for those
// @Tags         hosts
// @Produce      json
// @Param        id     path      string  true  "Host ID"
// @Param        name   path      string  true  "New name for the host"
// @Param        known  path      string  false "Pass 'toggle' to flip the known/unknown status"
// @Success      200    {string}  string  "OK"
// @Router       /edit/{id}/{name}/{known} [get]
func editHost(c *gin.Context) {

	idStr := c.Param("id")
	name := c.Param("name")
	toggleKnown := c.Param("known")

	host := getHostByID(idStr) // functions.go

	fields := map[string]any{"NAME": name}
	if toggleKnown == "/toggle" {
		fields["KNOWN"] = 1 - host.Known
	}
	if host.ID == 0 || !gdb.UpdateFields(host.ID, fields) {
		c.IndentedJSON(http.StatusNotFound, "Host not found")
		return
	}

	c.IndentedJSON(http.StatusOK, "OK")
}

// knownAll godoc
// @Summary      Mark all hosts as known
// @Tags         hosts
// @Produce      json
// @Success      200  {integer}  int  "Number of hosts changed"
// @Router       /known/all [get]
func knownAll(c *gin.Context) {

	c.IndentedJSON(http.StatusOK, gdb.SetAllKnown())
}

// metaHost godoc
// @Summary      Edit host name, known, watch, type, tags and owner
// @Description  Only the query params passed are changed
// @Tags         hosts
// @Produce      json
// @Param        id     path   string  true   "Host ID"
// @Param        name   query  string  false  "Name"
// @Param        known  query  string  false  "1 = known, 0 = not reviewed"
// @Param        watch  query  string  false  "1 = notify when it goes offline or comes back, 0 = don't"
// @Param        type   query  string  false  "Device type, e.g. phone"
// @Param        tags   query  string  false  "Comma separated tags"
// @Param        owner  query  string  false  "Household member who owns it, empty = shared"
// @Success      200  {object}  models.Host
// @Router       /host/meta/{id} [get]
func metaHost(c *gin.Context) {

	host := getHostByID(c.Param("id")) // functions.go
	if host.ID == 0 {
		c.IndentedJSON(http.StatusNotFound, "Host not found")
		return
	}

	fields := map[string]any{}
	for param, column := range map[string]string{"known": "KNOWN", "watch": "WATCH"} {
		if v, ok := c.GetQuery(param); ok {
			fields[column] = 0
			if v == "1" {
				fields[column] = 1
			}
		}
	}
	for param, column := range map[string]string{"name": "NAME", "type": "TYPE", "tags": "TAGS"} {
		if v, ok := c.GetQuery(param); ok {
			fields[column] = v
		}
	}
	if o, ok := c.GetQuery("owner"); ok {
		o = strings.TrimSpace(o)
		if o == "" || strings.EqualFold(o, models.SharedOwner) {
			o = models.SharedOwner
		}
		fields["OWNER"] = o
	}
	if len(fields) > 0 && !gdb.UpdateFields(host.ID, fields) {
		c.IndentedJSON(http.StatusInternalServerError, "Could not save")
		return
	}

	c.IndentedJSON(http.StatusOK, getHostByID(c.Param("id")))
}
