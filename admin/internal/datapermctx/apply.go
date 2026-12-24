package datapermctx

import (
	devopsmodel "devops/model"
	"pkg/auth"
	"pkg/constx"
	"pkg/tools/datacv"
	dataperm "system/impl/dataperm"
	"system/model"

	"github.com/labstack/echo/v5"
)

// LoginRoot 当前请求登录用户 ID 与是否根用户。
func LoginRoot(c *echo.Context) (loginId int64, isRoot bool, err error) {
	loginId, err = constx.GetLoginId(c)
	if err != nil {
		return 0, false, err
	}
	isRoot = auth.IsRootUser(c.Request().Context(), datacv.IntToStr(loginId))
	return loginId, isRoot, nil
}

func applyScope(c *echo.Context, fn func(active bool, ids []int64)) error {
	loginId, isRoot, err := LoginRoot(c)
	if err != nil {
		return err
	}
	if isRoot {
		return nil
	}
	scope, err := dataperm.ResolveDeptScope(c.Request().Context(), loginId)
	if err != nil {
		return err
	}
	fn(true, scope)
	return nil
}

func ApplyUserDto(c *echo.Context, args *model.SysUserDto) error {
	return applyScope(c, func(active bool, ids []int64) {
		args.DataScopeActive = active
		args.DataScopeDeptIds = ids
	})
}

func ApplyDevProjectDto(c *echo.Context, args *devopsmodel.DevProjectDto) error {
	return applyScope(c, func(active bool, ids []int64) {
		args.DataScopeActive = active
		args.DataScopeDeptIds = ids
	})
}

func ApplyDevProcessDto(c *echo.Context, args *devopsmodel.DevProcessDto) error {
	return applyScope(c, func(active bool, ids []int64) {
		args.DataScopeActive = active
		args.DataScopeDeptIds = ids
	})
}

func CheckSubjectUser(c *echo.Context, subjectUserId int64) error {
	loginId, isRoot, err := LoginRoot(c)
	if err != nil {
		return err
	}
	return CheckSubjectUserWith(c, loginId, isRoot, subjectUserId)
}

func CheckSubjectUserWith(c *echo.Context, loginId int64, isRoot bool, subjectUserId int64) error {
	return dataperm.CheckSubjectUser(c.Request().Context(), loginId, isRoot, subjectUserId)
}

func CheckCreateBy(c *echo.Context, createBy int64) error {
	loginId, isRoot, err := LoginRoot(c)
	if err != nil {
		return err
	}
	return CheckCreateByWith(c, loginId, isRoot, createBy)
}

func CheckCreateByWith(c *echo.Context, loginId int64, isRoot bool, createBy int64) error {
	return dataperm.CheckCreateBy(c.Request().Context(), loginId, isRoot, createBy)
}
