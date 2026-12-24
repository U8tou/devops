package sysauth

import (
	"pkg/middleware"
	r "pkg/resp"
	sysauth "system/impl/sys_auth"
	"system/model"

	"github.com/labstack/echo/v5"
)

type RefreshTokenResp = model.RefreshTokenResp

// @Summary		系统认证_Token刷新
// @Description	使用 RefreshToken 换取新的 AccessToken，同时同步用户角色、菜单和按钮权限
// @Tags			SysAuthApi
// @Accept			json
// @Produce		json
// @Param			args	body		RefreshTokenReq				true	"Request Parameters"
// @Success		200		{object}	r.MyResp{data=RefreshTokenResp}	"Success"
// @Failure		500		{object}	r.MyResp					"Failure"
// @Router			/sys_auth/refresh_token [post]
func RefreshToken(c *echo.Context) error {
	var req RefreshTokenReq
	err := c.Bind(&req)
	if err != nil {
		return err
	}
	device := middleware.ClientDevice(c)
	sysAuthImpl := sysauth.Impl()
	tokenInfo, err := sysAuthImpl.RefreshToken(c.Request().Context(), device, req.RefreshToken)
	if err != nil {
		return err
	}
	return r.Resp(c, tokenInfo)
}
