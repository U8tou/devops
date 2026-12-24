package middleware

import (
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
)

var sensitiveRoutes = map[string]bool{
	"/api/sys_auth/login":           true,
	"/api/sys_auth/register":        true,
	"/api/sys_auth/send_code":       true,
	"/api/sys_auth/reset_password":  true,
	"/api/sys_auth/change_password": true,
	"/api/sys_auth/refresh_token":   true,
	"/api/sys_auth/logout":          true,
	"/api/sys_user/reset_pwd":       true,
	"/api/sys_user/import":          true,
}

var sensitiveQueryKeys = map[string]bool{
	"authorization": true,
	"token":         true,
	"accesstoken":   true,
	"refreshtoken":  true,
	"password":      true,
	"secret":        true,
	"secretkey":     true,
	"apikey":        true,
	"key":           true,
}

func Oper() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			start := time.Now()
			err := next(c)
			elapsed := time.Since(start)

			path := c.Request().URL.Path
			status := 0
			if res, unwrapErr := echo.UnwrapResponse(c.Response()); unwrapErr == nil {
				status = res.Status
			}
			attrs := []any{
				"method", c.Request().Method,
				"path", path,
				"status", status,
				"elapsed", elapsed.String(),
			}
			if !sensitiveRoutes[strings.ToLower(path)] && c.Request().Method == http.MethodGet {
				if query := sanitizedQuery(c.QueryParams()); query != "" {
					attrs = append(attrs, "query", query)
				}
			}
			if err != nil {
				attrs = append(attrs, "error", err.Error())
			}
			slog.Info("operation", attrs...)
			return err
		}
	}
}

func sanitizedQuery(values url.Values) string {
	if len(values) == 0 {
		return ""
	}
	cloned := make(url.Values, len(values))
	for k, v := range values {
		if sensitiveQueryKeys[strings.ToLower(k)] {
			cloned[k] = []string{"***"}
			continue
		}
		cloned[k] = append([]string(nil), v...)
	}
	return cloned.Encode()
}
