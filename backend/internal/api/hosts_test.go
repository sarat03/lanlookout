package api

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/sarat03/lanlookout/internal/conf"
	"github.com/sarat03/lanlookout/internal/gdb"
	"github.com/sarat03/lanlookout/internal/models"
)

func TestHostEdits(t *testing.T) {
	gin.SetMode(gin.TestMode)
	conf.AppConfig = models.Conf{UseDB: "sqlite", DBPath: t.TempDir() + "/t.db"}
	gdb.Start()
	r := gin.New()
	Routes(r)
	get := func(path string, want int) {
		t.Helper()
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != want {
			t.Errorf("%s: %d, want %d: %s", path, w.Code, want, w.Body)
		}
	}

	get("/api/host/add/AA-BB-CC-00-00-01?name=x", 200)
	get("/api/host/add/aa:bb:cc:00:00:01", 200) // the same one
	get("/api/host/add/nonsense", 400)
	get("/api/edit/99/ghost/", 404)
	get("/api/host/99", 404)
	get("/api/host/meta/1?name=TV%2FPC+%231%3F&known=1", 200)

	hosts, _ := gdb.Select("now")
	if len(hosts) != 1 || hosts[0].Mac != "aa:bb:cc:00:00:01" || hosts[0].Name != "TV/PC #1?" || hosts[0].Known != 1 {
		t.Fatalf("got %+v", hosts)
	}
	get("/api/edit/1//toggle", 200)
	if h := gdb.SelectByID(1); h.Name != "" || h.Known != 0 {
		t.Errorf("clear name and toggle: %+v", h)
	}
	get("/api/notify_test", 502)
}
