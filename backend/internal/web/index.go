package web

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func indexHandler(c *gin.Context) {

	c.HTML(http.StatusOK, "index.html", true)
}

// themeHandler - Bootswatch themes are embedded gzipped (make vendor in frontend/)
func themeHandler(c *gin.Context) {

	css, err := pubFS.ReadFile("public/themes/" + c.Param("name") + ".gz")
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	c.Header("Content-Encoding", "gzip")
	c.Header("Cache-Control", "max-age=86400")
	c.Data(http.StatusOK, "text/css; charset=utf-8", css)
}
