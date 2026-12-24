package sysauth

import (
	"pkg/auth"
	"pkg/conf"
	r "pkg/resp"

	"github.com/labstack/echo/v5"
)

// @Summary		系统认证_验证码
// @Description	获取登录图形验证码
// @Tags			SysAuthApi
// @Produce		json
// @Success		200	{object}	r.MyResp{data=CaptchaResp}	"Success"
// @Failure		500	{object}	r.MyResp					"Failure"
// @Router			/sys_auth/captcha [get]
func Captcha(c *echo.Context) error {
	resp := CaptchaResp{Enabled: conf.Auth.Captcha}
	if !conf.Auth.Captcha {
		return r.Resp(c, resp)
	}

	info, err := auth.SetCode(c.Request().Context())
	if err != nil {
		return err
	}
	resp.CodeId = info.Id
	resp.Image = info.Image
	return r.Resp(c, resp)
}
