package gdb

import (
	"testing"

	"github.com/sarat03/lanlookout/internal/conf"
	"github.com/sarat03/lanlookout/internal/models"
)

// Changing the DB in Settings must leave a usable one, also when it's empty.
func TestSwitchToEmptyDB(t *testing.T) {
	for _, name := range []string{"/a.db", "/b.db"} {
		conf.AppConfig = models.Conf{UseDB: "sqlite", DBPath: t.TempDir() + name}
		Start()
		Update("now", models.Host{Mac: "aa:bb:cc:00:00:01"})
		if hosts, ok := Select("now"); !ok || len(hosts) != 1 {
			t.Fatalf("%s: ok=%v hosts=%d", name, ok, len(hosts))
		}
	}
}
