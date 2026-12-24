package dev_process

import (
	devimpl "devops/impl/dev_process"
	"pkg/constx"
	r "pkg/resp"
	"pkg/tools/datacv"

	"pkg/validator"

	"github.com/labstack/echo/v5"
)

func TagAdd(c *echo.Context) error {
	var rq TagAddReq
	if err := c.Bind(&rq); err != nil {
		return err
	}
	if err := validator.Struct(rq); err != nil {
		return err
	}
	if _, err := constx.GetLoginId(c); err != nil {
		return err
	}
	id, err := devimpl.Impl().TagAdd(c.Request().Context(), rq.Name)
	if err != nil {
		return err
	}
	return r.Resp(c, TagAddResp{Id: datacv.IntToStr(id)})
}
