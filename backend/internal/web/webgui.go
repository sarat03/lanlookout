package web

import (
	"embed"
	"html/template"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sarat03/lanlookout/internal/api"
	"github.com/sarat03/lanlookout/internal/check"
	"github.com/sarat03/lanlookout/internal/conf"
	"github.com/sarat03/lanlookout/internal/prometheus"
)

// templFS - html templates
//
//go:embed templates/*
var templFS embed.FS

// pubFS - public folder
//
//go:embed public/*
var pubFS embed.FS

// Gui - start web server
func Gui() {
	const (
		colorCyan  = "\033[36m"
		colorReset = "\033[0m"
	)

	file, err := pubFS.ReadFile("public/version")
	check.IfError(err)
	conf.AppConfig.Version = strings.TrimSpace(strings.TrimPrefix(string(file), "VERSION="))

	address := conf.AppConfig.Host + ":" + conf.AppConfig.Port

	slog.Info(colorCyan + "\n=================================== " +
		"\n  LanLookout Version: " + conf.AppConfig.Version +
		"\n  Config dir: " + conf.AppConfig.DirPath +
		"\n  Default DB: " + conf.AppConfig.UseDB +
		"\n  Log level: " + conf.AppConfig.LogLevel +
		"\n  Web GUI: http://" + address +
		"\n=================================== " + colorReset)

	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery(), api.KnownHost)

	templ := template.Must(template.New("").ParseFS(templFS, "templates/*"))
	router.SetHTMLTemplate(templ) // templates

	router.StaticFS("/fs/", http.FS(pubFS)) // public

	router.GET("/theme/:name", themeHandler) // index.go

	router.GET("/", indexHandler)          // index.go
	router.GET("/config", indexHandler)    // index.go
	router.GET("/home", indexHandler)      // index.go
	router.GET("/hosts", indexHandler)     // index.go
	router.GET("/history", indexHandler)   // index.go
	router.GET("/internet", indexHandler)  // index.go
	router.GET("/security", indexHandler)  // index.go
	router.GET("/host/*any", indexHandler) // index.go
	router.GET("/metrics", prometheus.Handler())

	api.Routes(router)

	err = router.Run(address)
	check.IfError(err)
}
