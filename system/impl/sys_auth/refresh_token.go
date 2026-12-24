package sysauth

import (
	"context"
	"pkg/auth"
	"system/model"
)

// RefreshToken 校验续签凭证并同步当前授权，之后再签发新的访问令牌。
func (m *SysAuthImpl) RefreshToken(ctx context.Context, device string, refreshToken string) (*model.RefreshTokenResp, error) {
	loginID := auth.CheckRefreshToken(ctx, device, refreshToken)
	if loginID == "" {
		return nil, auth.ErrTokenInvalid
	}
	info, err := m.Info(ctx, loginID)
	if err != nil {
		return nil, err
	}
	newAccessToken, err := auth.RefreshToken(ctx, device, refreshToken)
	if err != nil {
		return nil, err
	}
	return &model.RefreshTokenResp{
		LoginResp: model.LoginResp{Token: newAccessToken, RefreshToken: refreshToken},
		UserType:  info.UserType,
		Roles:     info.Roles,
		Menus:     info.Menus,
		Buttons:   info.Buttons,
	}, nil
}
