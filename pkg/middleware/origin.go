package middleware

import (
	"net/http"
	"net/url"
	"pkg/conf"
	"strings"

	"github.com/labstack/echo/v5"
)

var devAllowedOrigins = []string{
	"http://127.0.0.1:3006",
	"http://localhost:3006",
}

func AllowedOrigins() []string {
	origins := normalizeOrigins(conf.App.AllowedOrigins)
	if len(origins) > 0 {
		return origins
	}
	if strings.EqualFold(strings.TrimSpace(conf.App.Env), "dev") {
		return append([]string(nil), devAllowedOrigins...)
	}
	return nil
}

func IsOriginAllowed(r *http.Request) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	return isOriginAllowed(origin, r.Host)
}

func CORSAllowOriginFunc(c *echo.Context, origin string) (string, bool, error) {
	if isOriginAllowed(origin, c.Request().Host) {
		return strings.TrimSpace(origin), true, nil
	}
	return "", false, nil
}

func isOriginAllowed(origin string, host string) bool {
	origin = strings.TrimSpace(origin)
	if origin == "" {
		return true
	}
	if isSameHostOrigin(origin, host) {
		return true
	}
	for _, allowed := range AllowedOrigins() {
		if allowed == "*" || strings.EqualFold(allowed, origin) {
			return true
		}
	}
	return false
}

func normalizeOrigins(origins []string) []string {
	out := make([]string, 0, len(origins))
	for _, origin := range origins {
		origin = strings.TrimSpace(origin)
		if origin != "" {
			out = append(out, origin)
		}
	}
	return out
}

func isSameHostOrigin(origin string, host string) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || host == "" {
		return false
	}
	return strings.EqualFold(u.Host, host)
}
