package sysauth

import (
	"pkg/constx"
	"pkg/middleware"
	r "pkg/resp"
	sysauth "system/impl/sys_auth"

	"github.com/labstack/echo/v5"
)

// @Summary		系统认证_登出
// @Description	用户登出
// @Tags			SysAuthApi
// @Security		ApiKeyAuth
// @Accept			json
// @Produce		json
// @Router			/sys_auth/logout [post]
func Logout(c *echo.Context) error {
	token := middleware.RequestToken(c)
	if token == "" {
		return r.ErrUnauthorized()
	}
	device := middleware.ClientDevice(c)
	_, _ = constx.GetLoginId(c)
	impl := sysauth.Impl()
	if err := impl.Logout(c.Request().Context(), device, token); err != nil {
		return err
	}
	return r.Ok(c)
}
