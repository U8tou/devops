package dev_process

import (
	devimpl "devops/impl/dev_process"
	"pkg/constx"
	r "pkg/resp"
	"pkg/tools/datacv"

	"pkg/validator"

	"github.com/labstack/echo/v5"
)

func TagEdit(c *echo.Context) error {
	var rq TagEditReq
	if err := c.Bind(&rq); err != nil {
		return err
	}
	if err := validator.Struct(rq); err != nil {
		return err
	}
	if _, err := constx.GetLoginId(c); err != nil {
		return err
	}
	affect, err := devimpl.Impl().TagEdit(c.Request().Context(), datacv.StrToInt(rq.Id), rq.Name)
	if err != nil {
		return err
	}
	return r.Resp(c, map[string]string{"affect": datacv.IntToStr(affect)})
}
