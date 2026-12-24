package middleware

import (
	"bytes"
	"io"
	"net/http"
	"strings"

	"pkg/apicrypt"
	"pkg/conf"
	"pkg/resp"

	"github.com/labstack/echo/v5"
)

// ApiCrypto 处理 X-Shh-Encrypted 约定：解密请求体、标记响应需加密（实际加密在 pkg/resp 写入时完成）
func ApiCrypto() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			passphrase := strings.TrimSpace(conf.App.EncryptKey)
			if IsStreamingRoute(c) {
				return next(c)
			}

			clientWants := c.Request().Header.Get(apicrypt.HeaderName) == apicrypt.HeaderValue
			serverOn := passphrase != ""
			if serverOn && clientWants {
				c.Set(apicrypt.LocalsEncResponse, true)
			}

			if !serverOn {
				return next(c)
			}

			if clientWants {
				ct := strings.ToLower(c.Request().Header.Get(echo.HeaderContentType))
				if strings.Contains(ct, "multipart/form-data") {
					return next(c)
				}
				if hasJSONBody(c) {
					body, err := io.ReadAll(c.Request().Body)
					if err != nil {
						return err
					}
					if len(body) > 0 {
						plain, err := apicrypt.DecryptEnvelopeToPlain(body, passphrase)
						if err != nil {
							return resp.ErrBadRequest("invalid encrypted body")
						}
						c.Request().Body = io.NopCloser(bytes.NewReader(plain))
						c.Request().ContentLength = int64(len(plain))
						c.Request().Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
					}
				}
			}

			return next(c)
		}
	}
}

func hasJSONBody(c *echo.Context) bool {
	switch c.Request().Method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
	default:
		return false
	}
	ct := strings.ToLower(c.Request().Header.Get(echo.HeaderContentType))
	return strings.Contains(ct, echo.MIMEApplicationJSON) || strings.Contains(ct, "application/json")
}
