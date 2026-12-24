package sysauth

import (
	"context"
	"log"
	"pkg/auth"
	"pkg/conf"
	"pkg/crypto"
	"pkg/errs"
	"pkg/tools/datacv"
	"system/model"

	sysuser "system/impl/sys_user"
)

// Login 登录：从 DB 查用户，bcrypt 校验密码，设置权限与 Token
func (_ *SysAuthImpl) Login(ctx context.Context, args *model.LoginReq) (*model.LoginResp, error) {
	if conf.Auth.Captcha && !auth.CheckCode(ctx, args.CodeId, args.Code) {
		return nil, errs.ERR_LOGIN_VERIFY
	}

	isLogin := false
	_, err := auth.TryLogin(ctx, args.UserName)
	if err != nil {
		return nil, err
	}
	defer func() {
		if isLogin {
			_ = auth.TryClean(ctx, args.UserName)
		}
	}()

	// 按用户名查用户
	userImpl := sysuser.Impl()
	user, err := userImpl.GetByUserName(ctx, args.UserName)
	if err != nil {
		return nil, errs.Sys(err)
	}
	if user == nil {
		return nil, errs.ERR_NOT_ACCOUNT
	}

	// 校验密码（支持 bcrypt 与明文兼容）
	checkPassword := crypto.CheckPasswordHash
	if conf.Auth.AllowLegacyPlaintextPasswd {
		checkPassword = crypto.CheckPasswordHashLegacy
	}
	if !checkPassword(args.Password, user.Password) {
		return nil, errs.ERR_PWD
	}
	if conf.Auth.AllowLegacyPlaintextPasswd && !crypto.IsBcryptHash(user.Password) {
		if hashedPwd, hashErr := crypto.HashPassword(args.Password); hashErr == nil {
			_, _ = userImpl.UpdatePasswordHash(ctx, user.Id, hashedPwd)
		}
	}

	// 状态检查
	if user.Status != 1 {
		return nil, errs.ERR_SYS_405
	}

	var roleIDs []int64
	if user.UserType != model.UserTypeRoot {
		roleIDs, err = userImpl.GetUserRoleIds(ctx, user.Id)
		if err != nil {
			return nil, errs.Sys(err)
		}
		if len(roleIDs) == 0 {
			return nil, errs.New("该账号正在等待管理员审核，审核通过后才能登录")
		}
	}
	if _, _, err = syncUserSession(ctx, user, roleIDs); err != nil {
		return nil, err
	}

	loginId := datacv.IntToStr(user.Id)
	device := "web"
	tokenInfo := auth.GetToken(ctx, loginId, device)
	if tokenInfo.AccessToken == "" || tokenInfo.RefreshToken == "" {
		return nil, errs.ERR_SYS_500
	}
	log.Println("✅ Login ok! userName:", args.UserName)

	isLogin = true
	return &model.LoginResp{
		Token:        tokenInfo.AccessToken,
		RefreshToken: tokenInfo.RefreshToken,
	}, nil
}
