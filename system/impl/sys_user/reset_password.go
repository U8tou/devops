package sysuser

import (
	"context"
	"pkg/crypto"
	"system/model"
)

func (m *SysUserImpl) ResetPassword(ctx context.Context, userId int64, newPassword string) (int64, error) {
	hashedPwd, err := crypto.HashPassword(newPassword)
	if err != nil {
		return 0, err
	}
	return m.UpdatePasswordHash(ctx, userId, hashedPwd)
}

func (m *SysUserImpl) UpdatePasswordHash(ctx context.Context, userId int64, passwordHash string) (int64, error) {
	return m.engine.Context(ctx).
		Table(&model.SysUser{}).
		ID(userId).
		Cols("password").
		Update(&model.SysUser{Password: passwordHash})
}
