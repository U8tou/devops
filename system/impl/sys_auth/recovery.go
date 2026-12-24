package sysauth

import (
	"context"
	"crypto/sha256"
	"fmt"
	"pkg/auth"
	"pkg/crypto"
	"pkg/errs"
	"pkg/notify"
	"strconv"
	"strings"
	sysuser "system/impl/sys_user"
	"system/model"

	"xorm.io/xorm"
)

// 绑定账号 ID、当前密码版本和联系方式，避免账号变更后仍能使用旧验证码。
func recoverySubject(user *model.SysUserVo) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%d\x00%s\x00%s\x00%s\x00%s", user.Id, user.Password, user.Email, user.PhoneArea, user.Phone))))
}

func (m *SysAuthImpl) RecoveryChallenge(ctx context.Context, name, mode string) (notify.Challenge, error) {
	ch := notify.Challenge{Purpose: notify.Reset}
	user, err := sysuser.Impl().GetByUserName(ctx, name)
	if err != nil {
		return ch, errs.ERR_SYS_500
	}
	if user == nil {
		return ch, errs.New("系统不存在该用户")
	}
	if user.Status != 1 {
		return ch, errs.New(recoveryUnavailableMessage(mode))
	}
	switch mode {
	case notify.Email:
		if strings.TrimSpace(user.Email) == "" {
			return ch, errs.New(recoveryUnavailableMessage(mode))
		}
		ch.Recipient = strings.TrimSpace(user.Email)
	case notify.SMS:
		phone := strings.TrimSpace(user.Phone)
		if phone == "" {
			return ch, errs.New(recoveryUnavailableMessage(mode))
		}
		area := strings.TrimPrefix(strings.TrimSpace(user.PhoneArea), "+")
		if area == "" {
			area = "86"
		}
		ch.Recipient = "+" + area + phone
	default:
		return ch, notify.ErrDisabled
	}
	ch.Subject = recoverySubject(user)
	return ch, nil
}

func recoveryUnavailableMessage(mode string) string {
	contact := "邮箱"
	if mode == notify.SMS {
		contact = "手机号"
	}
	return fmt.Sprintf("该账号未绑定%s或已被停用，无法进行操作，请联系管理员", contact)
}

func (m *SysAuthImpl) RecoverPassword(ctx context.Context, name string, ch notify.Challenge, newPassword string) error {
	user, err := sysuser.Impl().GetByUserName(ctx, name)
	if err != nil {
		return errs.ERR_SYS_500
	}
	if user == nil || user.Status != 1 || ch.Purpose != notify.Reset || ch.Subject != recoverySubject(user) {
		return errs.New(notify.ErrInvalid.Error())
	}
	hash, err := crypto.HashPassword(newPassword)
	if err != nil {
		return errs.ERR_SYS_500
	}
	// 条件更新防止并发改密或联系方式变更。旧令牌失效失败时回滚改密。
	_, err = m.engine.Transaction(func(tx *xorm.Session) (any, error) {
		affected, err := tx.Context(ctx).Table(&model.SysUser{}).ID(user.Id).
			Where("status = ? AND password = ? AND email = ? AND phone_area = ? AND phone = ?", 1, user.Password, user.Email, user.PhoneArea, user.Phone).
			Cols("password").Update(&model.SysUser{Password: hash})
		if err != nil {
			return nil, err
		}
		if affected != 1 {
			return nil, notify.ErrInvalid
		}
		return nil, auth.Get().RevokeTokens(ctx, strconv.FormatInt(user.Id, 10))
	})
	if err == notify.ErrInvalid {
		return errs.New(notify.ErrInvalid.Error())
	}
	if err != nil {
		return errs.ERR_SYS_500
	}
	_ = auth.TryClean(ctx, user.UserName)
	return nil
}
