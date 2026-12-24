package middleware

import (
	"pkg/auth"
	"pkg/conf"
	"pkg/constx"
	"pkg/resp"
	"strings"

	"github.com/labstack/echo/v5"
)

const maxAuthTokenLen = 512

func ClientDevice(c *echo.Context) string {
	if v := strings.TrimSpace(c.Request().Header.Get("X-Device")); v != "" {
		if len(v) > 64 {
			return v[:64]
		}
		return v
	}
	return "web"
}

func RequestToken(c *echo.Context) string {
	return requestToken(c, conf.Auth.AllowQueryToken)
}

func requestToken(c *echo.Context, allowQueryToken bool) string {
	tokenName := strings.TrimSpace(conf.Auth.TokenName)
	if tokenName == "" {
		tokenName = echo.HeaderAuthorization
	}
	token := tokenFromHeader(c.Request().Header.Get(tokenName))
	if token == "" && !strings.EqualFold(tokenName, echo.HeaderAuthorization) {
		token = tokenFromHeader(c.Request().Header.Get(echo.HeaderAuthorization))
	}
	if token == "" && allowQueryToken {
		token = c.QueryParam(tokenName)
	}
	if token == "" && allowQueryToken {
		token = c.QueryParam("token")
	}
	token = strings.TrimSpace(token)
	if len(token) > maxAuthTokenLen {
		return ""
	}
	return token
}

func tokenFromHeader(raw string) string {
	raw = strings.TrimSpace(raw)
	if len(raw) > 7 && strings.EqualFold(raw[:7], "Bearer ") {
		return strings.TrimSpace(raw[7:])
	}
	return raw
}

func Auth(permis ...string) echo.MiddlewareFunc {
	return authMiddleware(false, permis...)
}

// AuthQueryToken enables URL query-token authentication for a route that cannot
// send an Authorization header, such as a native EventSource connection.
func AuthQueryToken(permis ...string) echo.MiddlewareFunc {
	return authMiddleware(true, permis...)
}

func authMiddleware(allowQueryToken bool, permis ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			token := requestToken(c, conf.Auth.AllowQueryToken || allowQueryToken)
			if token == "" {
				return resp.ErrUnauthorized()
			}

			device := ClientDevice(c)
			loginId := auth.CheckToken(c.Request().Context(), device, token)
			if loginId == "" {
				return resp.ErrUnauthorized()
			}

			constx.SetLoginId(c, loginId)

			if len(permis) > 0 && !auth.IsRootUser(c.Request().Context(), loginId) {
				if !auth.HasAnyPermis(c.Request().Context(), loginId, permis) {
					return resp.ErrForbidden()
				}
			}

			return next(c)
		}
	}
}
