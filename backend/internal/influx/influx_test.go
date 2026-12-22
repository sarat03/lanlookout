package influx

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sarat03/lanlookout/internal/models"
)

func TestAddWritesAllHostsAtOnce(t *testing.T) {
	writes, body := 0, ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v2/write" {
			writes++
			z, err := gzip.NewReader(r.Body)
			if err != nil {
				t.Error(err)
				return
			}
			b, _ := io.ReadAll(z)
			body = string(b)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	Add(models.Conf{InfluxAddr: srv.URL, InfluxOrg: "o", InfluxBucket: "b"}, []models.Host{
		{Mac: "a", IP: "10.0.0.1", Iface: "eth0", Name: "Sam's TV, big", Known: 1, Now: 1},
		{Mac: "b"},
	})
	want := "LanLookout,IP=10.0.0.1,iface=eth0,name=Sam's\\ TV\\,\\ big,mac=a,known=1 state=1\n" +
		"LanLookout,name=unknown,mac=b,known=0 state=0"
	if writes != 1 || body != want {
		t.Errorf("%d writes, got\n%s\nwant\n%s", writes, body, want)
	}
}
