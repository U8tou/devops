package sysauth

import (
	"strings"

	"pkg/errs"
	"pkg/notify"
	r "pkg/resp"
	"pkg/validator"
	sysauth "system/impl/sys_auth"
	sysconf "system/impl/sys_conf"

	"github.com/labstack/echo/v5"
)

type Verification struct{ Codes *notify.Service }

// @Summary 认证通知方式和注册开关
// @Tags SysAuthApi
// @Produce json
// @Success 200 {object} r.MyResp{data=VerificationResp}
// @Router /sys_auth/verification [get]
func (v Verification) Config(c *echo.Context) error {
	c.Response().Header().Set(echo.HeaderCacheControl, "no-store")
	allowed, err := sysconf.AllowRegister(c.Request().Context())
	if err != nil {
		return err
	}
	return r.Resp(c, VerificationResp{
		AllowRegister: allowed, Notify: v.Codes.Mode(), Cooldown: int(notify.Cooldown.Seconds()),
	})
}

// @Summary 获取注册或重置密码验证码
// @Tags SysAuthApi
// @Accept json
// @Produce json
// @Param args body SendCodeReq true "验证码用途、账号，注册时还需提供邮箱或手机号"
// @Success 200 {object} r.MyResp{data=SendCodeResp}
// @Router /sys_auth/send_code [post]
func (v Verification) SendCode(c *echo.Context) error {
	var req SendCodeReq
	if err := c.Bind(&req); err != nil {
		return err
	}
	req.UserName = strings.TrimSpace(req.UserName)
	if req.Purpose == notify.Reset {
		// 找回密码一律使用账号当前绑定的联系方式，不信任客户端传入值。
		req.Contact = ""
	} else {
		req.Contact = strings.TrimSpace(req.Contact)
	}
	if err := validator.Struct(req); err != nil {
		return err
	}
	if req.Purpose == notify.Register {
		if err := sysconf.RequireRegistration(c.Request().Context()); err != nil {
			return err
		}
	}
	if v.Codes.Mode() == notify.None {
		return errs.New(notify.ErrDisabled.Error())
	}
	var challenge notify.Challenge
	var err error
	if req.Purpose == notify.Reset {
		challenge, err = sysauth.Impl().RecoveryChallenge(c.Request().Context(), req.UserName, v.Codes.Mode())
	} else {
		challenge, err = v.registrationChallenge(req.UserName, req.Contact)
	}
	if err != nil {
		return err
	}
	if err = v.Codes.Send(c.Request().Context(), challenge, c.RealIP()); err != nil {
		return errs.New(err.Error())
	}
	maskedRecipient := ""
	if challenge.Subject != "" {
		maskedRecipient = maskRecipient(v.Codes.Mode(), challenge.Recipient)
	}
	return r.Resp(c, SendCodeResp{MaskedRecipient: maskedRecipient})
}

// @Summary 通过已绑定的邮箱或手机号重置密码
// @Tags SysAuthApi
// @Accept json
// @Produce json
// @Param args body ResetPasswordReq true "账号、验证码和新密码"
// @Success 200 {object} r.MyResp
// @Router /sys_auth/reset_password [post]
func (v Verification) ResetPassword(c *echo.Context) error {
	if v.Codes.Mode() == notify.None {
		return errs.New("请联系管理员重置密码")
	}
	var req ResetPasswordReq
	if err := c.Bind(&req); err != nil {
		return err
	}
	req.UserName = strings.TrimSpace(req.UserName)
	if err := validator.Struct(req); err != nil {
		return err
	}
	ctx := c.Request().Context()
	impl := sysauth.Impl()
	challenge, err := impl.RecoveryChallenge(ctx, req.UserName, v.Codes.Mode())
	if err != nil {
		return err
	}
	if err = v.Codes.Verify(ctx, challenge, req.Code); err != nil {
		return errs.New(err.Error())
	}
	if err = impl.RecoverPassword(ctx, req.UserName, challenge, req.NewPassword); err != nil {
		return err
	}
	return r.Ok(c)
}

// @Summary 系统认证_注册
// @Description 用户注册（公开接口，无需登录）
// @Tags SysAuthApi
// @Accept json
// @Produce json
// @Param args body RegisterReq true "Request Parameters"
// @Success 200 {object} r.MyResp{data=RegisterResp}
// @Router /sys_auth/register [post]
func (v Verification) Register(c *echo.Context) error {
	if err := sysconf.RequireRegistration(c.Request().Context()); err != nil {
		return err
	}
	var req RegisterReq
	if err := c.Bind(&req); err != nil {
		return err
	}
	req.UserName = strings.TrimSpace(req.UserName)
	req.Email = strings.TrimSpace(req.Email)
	req.PhoneArea = strings.TrimSpace(req.PhoneArea)
	req.Phone = strings.TrimSpace(req.Phone)
	if req.PhoneArea == "" {
		req.PhoneArea = "+86"
	}
	if err := validator.Struct(req); err != nil {
		return err
	}
	phoneContact := req.PhoneArea + req.Phone
	if validator.DefaultValidator.Var(phoneContact, "e164") != nil {
		return errs.New("请输入正确的区号和手机号")
	}
	if v.Codes.Mode() != notify.None {
		contact := req.Email
		if v.Codes.Mode() == notify.SMS {
			contact = phoneContact
		}
		challenge, err := v.registrationChallenge(req.UserName, contact)
		if err != nil {
			return err
		}
		if err = v.Codes.Verify(c.Request().Context(), challenge, req.Code); err != nil {
			return errs.New(err.Error())
		}
	}
	if err := sysauth.Impl().Register(c.Request().Context(), req.UserName, req.Password, req.Email, req.PhoneArea, req.Phone); err != nil {
		return err
	}
	return r.Resp(c, RegisterResp{UserName: req.UserName})
}

func (v Verification) registrationChallenge(name, contact string) (notify.Challenge, error) {
	ch := notify.Challenge{Purpose: notify.Register, Recipient: contact, Subject: name}
	if validator.DefaultValidator.Var(name, "required,min=3,max=20") != nil {
		return ch, errs.New("注册账号长度应为 3 到 20 个字符")
	}
	if v.Codes.Mode() == notify.Email {
		if validator.DefaultValidator.Var(contact, "required,email,max=50") != nil {
			return ch, errs.New("请输入有效的邮箱地址")
		}
	} else {
		if validator.DefaultValidator.Var(contact, "mobile_cn") == nil {
			ch.Recipient = "+86" + contact
		} else if validator.DefaultValidator.Var(contact, "e164") != nil {
			return ch, errs.New("请输入正确的手机号")
		}
	}
	return ch, nil
}

func maskRecipient(mode, recipient string) string {
	switch mode {
	case notify.Email:
		at := strings.LastIndexByte(recipient, '@')
		if at <= 0 || at == len(recipient)-1 {
			return ""
		}
		return recipient[:1] + "***" + recipient[at:]
	case notify.SMS:
		digits := strings.TrimPrefix(strings.TrimSpace(recipient), "+")
		if len(digits) <= 4 {
			return strings.Repeat("*", len(digits))
		}
		return "+" + strings.Repeat("*", len(digits)-4) + digits[len(digits)-4:]
	default:
		return ""
	}
}
