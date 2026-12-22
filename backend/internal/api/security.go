package api

import (
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/sarat03/lanlookout/internal/conf"
	"github.com/sarat03/lanlookout/internal/models"
)

// appHeader - sent by the web UI with every API call. Another site can't add a custom
// header without a CORS preflight, which this server never approves.
const appHeader = "X-LanLookout"

// sameSiteOnly - refuse API calls a browser makes on behalf of another site.
// The API has no login and changes data on GET, so without this any web page
// could load <img src="http://lanlookout:8840/api/host/del/1">.
// Scripts, curl and Home Assistant are not browsers and are not affected.
func sameSiteOnly(c *gin.Context) {

	if !allowed(c.Request, c.FullPath()) {
		c.AbortWithStatusJSON(http.StatusForbidden, "Cross-site request blocked")
		return
	}
	c.Next()
}

func allowed(r *http.Request, route string) bool {

	if r.Header.Get(appHeader) != "" {
		return true
	}

	switch r.Header.Get("Sec-Fetch-Site") {
	case "same-origin", "none": // none = typed or bookmarked
		return true
	case "":
	default: // cross-site, or same-site: another app on this machine
		return false
	}

	// Browsers send Sec-Fetch-Site only over HTTPS or to localhost, so on a plain
	// http:// LAN address these are all there is.
	if origin := r.Header.Get("Origin"); origin != "" {
		return sameHost(origin, r.Host)
	}
	if referer := r.Header.Get("Referer"); referer != "" {
		return sameHost(referer, r.Host)
	}

	// No hint at all. A page can hide its Referer but can't change the User-Agent of
	// an <img> or link, so a browser may only read here, not change anything.
	return !changesOnGet[route] || !strings.Contains(r.UserAgent(), "Mozilla/")
}

func sameHost(raw, host string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Host == host
}

// changesOnGet - GET routes that do something
var changesOnGet = map[string]bool{
	"/api/edit/:id/:name/*known": true,
	"/api/host/del/:id":          true,
	"/api/host/add/:mac":         true,
	"/api/host/meta/:id":         true,
	"/api/known/all":             true,
	"/api/host/link/:id/:into":   true,
	"/api/host/unlink/:id/:mac":  true,
	"/api/host/nolink/:id/:into": true,
	"/api/notify_test":           true,
	"/api/rescan":                true,
	"/api/net/speedtest":         true,
	"/api/security/scan":         true,
	"/api/port/:addr/:port":      true,
	"/api/wol/:mac":              true,
}

// localSuffixes - names nobody can point at this machine from the public DNS
var localSuffixes = []string{".local", ".lan", ".home", ".internal", ".home.arpa", ".localdomain", ".localhost", ".fritz.box", ".ts.net"}

// KnownHost - stop DNS rebinding: a site can point its own domain at this machine's
// LAN address and then count as the same origin. Such a request must use our port, so
// a public name on it is refused unless listed in ALLOWED_HOSTS.
// ponytail: a reverse proxy has its own port (80/443) and has to check names itself.
func KnownHost(c *gin.Context) {

	if !knownHost(c.Request.Host, serverPort(c.Request), conf.AppConfig.AllowedHosts) {
		c.String(http.StatusForbidden, "LanLookout doesn't know the name '%s'. If it is yours, add it to ALLOWED_HOSTS and restart, or use the IP address.", c.Request.Host)
		c.Abort()
		return
	}
	c.Next()
}

func serverPort(r *http.Request) string {
	if addr, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr); ok {
		if _, port, err := net.SplitHostPort(addr.String()); err == nil {
			return port
		}
	}
	return conf.AppConfig.Port
}

func knownHost(hostport, ownPort, allowed string) bool {

	host, port, err := net.SplitHostPort(hostport)
	if err != nil { // no port in it
		host, port = strings.Trim(hostport, "[]"), "80"
	}
	host = strings.ToLower(strings.TrimSuffix(host, "."))

	if port != ownPort || net.ParseIP(host) != nil || !strings.Contains(host, ".") {
		return true
	}
	for _, s := range localSuffixes {
		if strings.HasSuffix(host, s) {
			return true
		}
	}
	for _, a := range strings.FieldsFunc(allowed, func(r rune) bool { return r == ',' || r == ' ' }) {
		if strings.EqualFold(a, host) {
			return true
		}
	}
	return false
}

const hidden = "********"

// masked - config without secrets, for /api/config
func masked(cfg models.Conf) models.Conf {
	cfg.ShoutURL = maskURL(cfg.ShoutURL)
	cfg.PGConnect = maskURL(cfg.PGConnect)
	cfg.InfluxToken = maskAll(cfg.InfluxToken)
	cfg.MqttPass = maskAll(cfg.MqttPass)
	cfg.DNSPass = maskAll(cfg.DNSPass)
	return cfg
}

func maskAll(s string) string {
	if s == "" {
		return ""
	}
	return hidden
}

// maskURL hides the user-info part: the password, or the token Shoutrrr keeps there.
// Also password=... in a PostgreSQL "host=db password=x" string or a query.
func maskURL(s string) string {
	return secretParam.ReplaceAllString(maskUser(s), "${1}"+hidden)
}

var secretParam = regexp.MustCompile(`(?i)(\b(?:password|passwd|pwd|pass|token|apikey|api_key|secret|key)\s*=\s*)('[^']*'|[^\s&]+)`)

func maskUser(s string) string {
	u, err := url.Parse(s)
	if err != nil || u.User == nil {
		return s
	}
	if _, ok := u.User.Password(); ok {
		u.User = url.UserPassword(u.User.Username(), "MASK")
	} else {
		u.User = url.User("MASK")
	}
	return strings.ReplaceAll(u.String(), "MASK", hidden)
}

// keep - a form sent back the masked value unchanged: keep the real one
func keep(sent, current string, mask func(string) string) string {
	if current != "" && sent == mask(current) {
		return current
	}
	return sent
}

const retypeSecret = "Enter the password or token again: the server address changed"

// secretRedirected - the address changed but the secret came back masked. Keeping it
// would send the stored password to whatever server the new address points at.
func secretRedirected(sentSecret, secret, sentURL, currentURL string) bool {
	return secret != "" && sentSecret == maskAll(secret) && sentURL != "" &&
		strings.TrimRight(sentURL, "/") != strings.TrimRight(currentURL, "/")
}
