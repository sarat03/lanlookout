package api

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/sarat03/lanlookout/internal/conf"
	"github.com/sarat03/lanlookout/internal/models"
)

func TestMaskKeep(t *testing.T) {
	cases := map[string]string{
		"postgres://u:secret@db:5432/x":   "postgres://u:********@db:5432/x",
		"telegram://123:abc@telegram?c=1": "telegram://123:********@telegram?c=1",
		"discord://tok@chan":              "discord://********@chan",
		"generic+http://h/hook":           "generic+http://h/hook",
		"gotify://h/x?token=abc&title=t":  "gotify://h/x?token=********&title=t",
		"host=db password=hunter2 port=1": "host=db password=******** port=1",
		"password='a b' host=db":          "password=******** host=db",
		"":                                "",
	}
	for in, want := range cases {
		if got := maskURL(in); got != want {
			t.Errorf("maskURL(%q) = %q, want %q", in, got, want)
		}
		if got := keep(maskURL(in), in, maskURL); got != in {
			t.Errorf("keep lost %q, got %q", in, got)
		}
	}
	if keep("new", "old", maskAll) != "new" || keep(hidden, "old", maskAll) != "old" {
		t.Error("keep with maskAll")
	}
}

func TestSameSiteOnly(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	Routes(r) // the real routes, so a renamed one shows up here

	const del, read = "/api/host/del/:id", "/api/all"
	const browser = "Mozilla/5.0 (X11) Chrome/140"
	for _, tc := range []struct {
		name, route string
		headers     map[string]string
		want        bool
	}{
		{"curl", del, map[string]string{"User-Agent": "curl/8"}, true},
		{"the app itself", del, map[string]string{"User-Agent": browser, "Sec-Fetch-Site": "same-origin"}, true},
		{"the app over http", del, map[string]string{"User-Agent": browser, appHeader: "1"}, true},
		{"img from another site, https", del, map[string]string{"User-Agent": browser, "Sec-Fetch-Site": "cross-site"}, false},
		{"another app on this machine", del, map[string]string{"User-Agent": browser, "Sec-Fetch-Site": "same-site"}, false},
		{"img from another site, http", del, map[string]string{"User-Agent": browser, "Referer": "http://evil.example/"}, false},
		{"same with the Referer hidden", del, map[string]string{"User-Agent": browser}, false},
		{"reading in the address bar", read, map[string]string{"User-Agent": browser}, true},
		{"swagger over http", del, map[string]string{"User-Agent": browser, "Referer": "http://wyl.lan:8840/swagger/index.html"}, true},
		{"foreign Origin", read, map[string]string{"Origin": "http://evil.example"}, false},
		{"own Origin", read, map[string]string{"Origin": "http://wyl.lan:8840"}, true},
	} {
		req := httptest.NewRequest("GET", "http://wyl.lan:8840/", nil)
		for k, v := range tc.headers {
			req.Header.Set(k, v)
		}
		if got := allowed(req, tc.route); got != tc.want {
			t.Errorf("%s: got %v", tc.name, got)
		}
	}

	routes := map[string]bool{}
	for _, ri := range r.Routes() {
		routes[ri.Path] = true
	}
	for p := range changesOnGet {
		if !routes[p] {
			t.Errorf("changesOnGet has %s, which is not a route", p)
		}
	}
}

func TestKnownHost(t *testing.T) {
	for host, want := range map[string]bool{
		"192.168.1.5:8840":        true,
		"[fd00::1]:8840":          true,
		"localhost:8840":          true,
		"nas:8840":                true,
		"umbrel.local:8840":       true,
		"box.tail1.ts.net:8840":   true,
		"evil.example:8840":       false,
		"EVIL.example.:8840":      false,
		"nas.mydomain.com:8840":   true, // in ALLOWED_HOSTS
		"lan.mydomain.com":        true, // reverse proxy on 443
		"local.evil.example:8840": false,
		"":                        true,
	} {
		if got := knownHost(host, "8840", "other.com, nas.mydomain.com"); got != want {
			t.Errorf("%q: got %v", host, got)
		}
	}
	if knownHost("evil.example", "80", "") {
		t.Error("no port means 80")
	}
}

// A masked password must not follow a changed address.
func TestMaskedSecretStaysWithItsServer(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	Routes(r)

	post := func(path string, form url.Values) int {
		req := httptest.NewRequest("POST", path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}
	for _, tc := range []struct {
		path, url, pass string
		cfg             func() (string, string)
	}{
		{"/api/config_dns/", "url", "pass", func() (string, string) { return conf.AppConfig.DNSURL, conf.AppConfig.DNSPass }},
		{"/api/config_mqtt/", "url", "pass", func() (string, string) { return conf.AppConfig.MqttURL, conf.AppConfig.MqttPass }},
		{"/api/config_influx/", "addr", "token", func() (string, string) { return conf.AppConfig.InfluxAddr, conf.AppConfig.InfluxToken }},
	} {
		conf.AppConfig = models.Conf{ConfPath: t.TempDir() + "/c.yaml", DNSURL: "http://a", DNSPass: "s", MqttURL: "http://a", MqttPass: "s", InfluxAddr: "http://a", InfluxToken: "s"}

		if code := post(tc.path, url.Values{tc.url: {"http://evil"}, tc.pass: {hidden}}); code != 400 {
			t.Errorf("%s: masked secret with new address: %d", tc.path, code)
		}
		if u, p := tc.cfg(); u != "http://a" || p != "s" {
			t.Errorf("%s: refused save changed the config to %q %q", tc.path, u, p)
		}
		if code := post(tc.path, url.Values{tc.url: {"http://a/"}, tc.pass: {hidden}}); code != 302 {
			t.Errorf("%s: same address: %d", tc.path, code)
		}
		if _, p := tc.cfg(); p != "s" {
			t.Errorf("%s: secret lost: %q", tc.path, p)
		}
		if code := post(tc.path, url.Values{tc.url: {"http://b"}, tc.pass: {"new"}}); code != 302 {
			t.Errorf("%s: retyped secret: %d", tc.path, code)
		}
	}
}
