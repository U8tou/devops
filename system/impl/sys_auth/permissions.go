package sysauth

import (
	"context"
	"pkg/auth"
	"pkg/errs"
	"pkg/tools/datacv"
	sysmenu "system/impl/sys_menu"
	"system/model"
)

// 登录、刷新页面和续签都按最新角色同步权限，查询失败时不写入空权限。
func syncUserSession(ctx context.Context, user *model.SysUserVo, roleIDs []int64) ([]string, []string, error) {
	var rows []model.SysMenuVo
	var err error
	if user.UserType == model.UserTypeRoot {
		rows, err = sysmenu.Impl().All(ctx)
	} else {
		// 已登录账号被移除全部角色时，清空之前的授权。
		rows, err = sysmenu.Impl().GetByRoleIds(ctx, roleIDs)
	}
	if err != nil {
		return nil, nil, errs.Sys(err)
	}

	menus, buttons := []string{}, []string{}
	for _, row := range rows {
		if row.Permis == "" {
			continue
		}
		switch row.Types {
		case 1:
			menus = append(menus, row.Permis)
		case 2:
			buttons = append(buttons, row.Permis)
		}
	}
	loginID := datacv.IntToStr(user.Id)
	if err := auth.SetMenu(ctx, loginID, menus); err != nil {
		return nil, nil, errs.Sys(err)
	}
	if err := auth.SetPermis(ctx, loginID, buttons); err != nil {
		return nil, nil, errs.Sys(err)
	}
	if err := auth.SetSess(ctx, loginID, map[string]any{
		"loginId":  user.Id,
		"userName": user.UserName,
		"nickName": user.NickName,
		"avatar":   user.Avatar,
		"email":    user.Email,
		"userType": user.UserType,
	}); err != nil {
		return nil, nil, errs.Sys(err)
	}
	return menus, buttons, nil
}
