package sysauth

import (
	"pkg/auth"
	"pkg/conf"
	"pkg/errs"
	r "pkg/resp"
	"pkg/validator"
	"strings"
	sysauth "system/impl/sys_auth"
	"system/model"

	"github.com/labstack/echo/v5"
)

// @Summary		系统认证_登入
// @Description	用户登陆
// @Tags			SysAuthApi
// @Accept			json
// @Produce		json
// @Param			args	body		LoginReq					true	"Request Parameters"
// @Success		200		{object}	r.MyResp{data=LoginResp}	"Success"
// @Failure		500		{object}	r.MyResp					"Failure"
// @Router			/sys_auth/login [post]
func Login(c *echo.Context) error {
	// 请求
	var req LoginReq
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := validator.Struct(req); err != nil {
		return err
	}
	if conf.Auth.Captcha {
		codeId := strings.TrimSpace(req.CodeId)
		code := strings.TrimSpace(req.Code)
		if codeId == "" || code == "" {
			return errs.New("请填写图形验证码")
		}
		if len(code) != auth.LoginCaptchaLength {
			return errs.ERR_LOGIN_VERIFY
		}

		req.CodeId, req.Code = codeId, code
	}
	// 处理
	sysAuthImpl := sysauth.Impl()
	tokenInfo, err := sysAuthImpl.Login(c.Request().Context(), &model.LoginReq{
		UserName: req.UserName,
		Password: req.Password,
		CodeId:   req.CodeId,
		Code:     req.Code,
	})
	if err != nil {
		return err
	}

	// 响应
	resp := LoginResp{
		Token:        tokenInfo.Token,
		RefreshToken: tokenInfo.RefreshToken,
	}
	return r.Resp(c, resp)
}
