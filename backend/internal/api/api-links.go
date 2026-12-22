package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/sarat03/lanlookout/internal/prometheus"
	"github.com/sarat03/lanlookout/internal/routines"
)

// getLinks godoc
// @Summary      Suggested links
// @Description  Devices with a private MAC address that look like an older device under a new address
// @Tags         hosts
// @Produce      json
// @Success      200  {array}  routines.Suggestion
// @Router       /links [get]
func getLinks(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, routines.Suggestions())
}

// linkHost godoc
// @Summary      Link two hosts
// @Description  Host `id` is the same device as host `into`. `into` keeps its name, owner, tags and history and gets the address; `id` is removed
// @Tags         hosts
// @Produce      json
// @Param        id    path  string  true  "Host ID to merge"
// @Param        into  path  string  true  "Host ID to keep"
// @Success      200  {object}  models.Host
// @Router       /host/link/{id}/{into} [get]
func linkHost(c *gin.Context) {
	gone := getHostByID(c.Param("id"))
	into, _ := strconv.Atoi(c.Param("into"))
	if done(c, routines.Link(gone.ID, into)) {
		forget(gone)
		c.IndentedJSON(http.StatusOK, getHostByID(c.Param("into")))
	}
}

// unlink godoc
// @Summary      Unlink an address
// @Description  Make one of the MAC addresses of a linked host its own host again
// @Tags         hosts
// @Produce      json
// @Param        id   path  string  true  "Host ID"
// @Param        mac  path  string  true  "MAC address to split off"
// @Success      200  {object}  models.Host
// @Router       /host/unlink/{id}/{mac} [get]
func unlink(c *gin.Context) {
	host := getHostByID(c.Param("id"))
	if done(c, routines.Unlink(host.ID, c.Param("mac"))) {
		prometheus.Remove(host) // the next scan adds what's left
		c.IndentedJSON(http.StatusOK, getHostByID(c.Param("id")))
	}
}

// noLink godoc
// @Summary      Dismiss a suggested link
// @Tags         hosts
// @Produce      json
// @Param        id    path  string  true  "Host ID"
// @Param        into  path  string  true  "Host ID it was suggested to be"
// @Success      200  {string}  string  "OK"
// @Router       /host/nolink/{id}/{into} [get]
func noLink(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	into, _ := strconv.Atoi(c.Param("into"))
	if done(c, routines.NoLink(id, into)) {
		c.IndentedJSON(http.StatusOK, "OK")
	}
}

func done(c *gin.Context, err error) bool {
	if err != nil {
		c.IndentedJSON(http.StatusNotFound, err.Error())
	}
	return err == nil
}
