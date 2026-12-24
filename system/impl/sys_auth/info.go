package sysauth

import (
	"context"
	"fmt"
	"pkg/conf"
	"pkg/errs"
	"pkg/tools/datacv"
	"system/model"

	sysuser "system/impl/sys_user"
)

// Info 每次刷新页面都重新读取用户角色和权限，不复用上一次登录的授权结果。
func (_ *SysAuthImpl) Info(ctx context.Context, loginId string) (*model.InfoResp, error) {
	user, err := sysuser.Impl().Get(ctx, loginId)
	if err != nil {
		return nil, fmt.Errorf("sys_user.Get(ctx, %s): %w", loginId, err)
	}
	if user == nil || user.Id == 0 {
		return nil, fmt.Errorf("sys_user.Get(ctx, %s): user not found", loginId)
	}
	if user.Status != 1 {
		return nil, errs.ERR_SYS_405
	}

	menus, permis, err := syncUserSession(ctx, user, datacv.StrSliceToInt64Slice(user.Roles))
	if err != nil {
		return nil, err
	}
	avatar := conf.FileUrl(user.Avatar)

	return &model.InfoResp{
		UserId:     user.Id,
		UserName:   user.UserName,
		NickName:   user.NickName,
		UserType:   user.UserType,
		Email:      user.Email,
		PhoneArea:  user.PhoneArea,
		Phone:      user.Phone,
		Sex:        user.Sex,
		Avatar:     avatar,
		Status:     user.Status,
		Address:    user.Address,
		Remark:     user.Remark,
		CreateTime: datacv.IntToStr(user.CreateTime),
		CreateBy:   datacv.IntToStr(user.CreateBy),
		UpdateTime: datacv.IntToStr(user.UpdateTime),
		UpdateBy:   datacv.IntToStr(user.UpdateBy),
		Depts:      user.Depts,
		Roles:      user.Roles,
		Posts:      user.Posts,
		Buttons:    permis,
		Menus:      menus,
	}, nil
}
