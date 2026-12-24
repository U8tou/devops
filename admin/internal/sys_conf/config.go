package sysconf

import (
	"pkg/constx"
	"pkg/errs"
	r "pkg/resp"
	sysconf "system/impl/sys_conf"

	"github.com/labstack/echo/v5"
)

type EditReq struct {
	AllowRegister *bool `json:"allowRegister" validate:"required"`
}

// @Summary 保存系统动态配置
// @Tags SysConfApi
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param args body EditReq true "是否允许用户注册"
// @Success 200 {object} r.MyResp
// @Router /sys_conf/edit [put]
func Edit(c *echo.Context) error {
	userID, err := constx.GetLoginId(c)
	if err != nil {
		return err
	}
	var req EditReq
	if err := c.Bind(&req); err != nil {
		return err
	}
	if req.AllowRegister == nil {
		return errs.New("请指定是否允许用户注册")
	}
	if err := sysconf.SetAllowRegister(c.Request().Context(), *req.AllowRegister, userID); err != nil {
		return err
	}
	return r.Ok(c)
}
