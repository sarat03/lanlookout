package prometheus

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/sarat03/lanlookout/internal/models"
)

func TestRenameLeavesOneSeries(t *testing.T) {
	Add(models.Host{Mac: "a", Name: "old", Now: 1})
	Add(models.Host{Mac: "a", Name: "new", Now: 1})
	Add(models.Host{Mac: "b", Macs: "a,b", Name: "new", Now: 1}) // linked, changed address
	series := make(chan prometheus.Metric, 10)
	up.Collect(series)
	if n := len(series); n != 1 {
		t.Errorf("%d series, want 1", n)
	}
}
