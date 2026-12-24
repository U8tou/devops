package dev_process

import (
	devimpl "devops/impl/dev_process"
	"pkg/constx"
	r "pkg/resp"
	"pkg/tools/datacv"

	"pkg/validator"

	"github.com/labstack/echo/v5"
)

func TagDel(c *echo.Context) error {
	var rq TagDelReq
	rq.Id = c.QueryParam("id")
	if err := validator.Struct(rq); err != nil {
		return err
	}
	if _, err := constx.GetLoginId(c); err != nil {
		return err
	}
	affect, err := devimpl.Impl().TagDel(c.Request().Context(), datacv.StrToInt(rq.Id))
	if err != nil {
		return err
	}
	return r.Resp(c, map[string]string{"affect": datacv.IntToStr(affect)})
}
