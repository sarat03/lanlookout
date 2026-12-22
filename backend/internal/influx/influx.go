package influx

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/influxdata/influxdb-client-go/v2"

	"github.com/sarat03/lanlookout/internal/check"
	"github.com/sarat03/lanlookout/internal/models"
)

var escaper = strings.NewReplacer(" ", "\\ ", ",", "\\,", "=", "\\=")

// Add - write the state of all hosts to InfluxDB2 in one request
func Add(appConfig models.Conf, hosts []models.Host) {
	if len(hosts) == 0 {
		return
	}

	client := influxdb2.NewClientWithOptions(appConfig.InfluxAddr, appConfig.InfluxToken,
		influxdb2.DefaultOptions().
			SetUseGZip(true).
			SetTLSConfig(&tls.Config{
				InsecureSkipVerify: appConfig.InfluxSkipTLS,
			}))
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if ping, err := client.Ping(ctx); !ping {
		slog.Error("Can't connect to InfluxDB server")
		check.IfError(err)
		return
	}

	lines := make([]string, len(hosts))
	for i, h := range hosts {
		lines[i] = line(h)
	}
	err := client.WriteAPIBlocking(appConfig.InfluxOrg, appConfig.InfluxBucket).WriteRecord(ctx, lines...)
	check.IfError(err)
}

func line(h models.Host) string {
	name := h.Name
	if name == "" {
		name = "unknown"
	}
	s := "LanLookout"
	// InfluxDB refuses a tag without a value, and with it the whole request
	for _, tag := range [][2]string{{"IP", h.IP}, {"iface", h.Iface}, {"name", name}, {"mac", h.Mac}} {
		if tag[1] != "" {
			s += "," + tag[0] + "=" + escaper.Replace(tag[1])
		}
	}
	return s + fmt.Sprintf(",known=%d state=%d", h.Known, h.Now)
}
