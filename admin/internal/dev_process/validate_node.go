package dev_process

import (
	"pkg/devflow"
	r "pkg/resp"

	"pkg/validator"

	"github.com/labstack/echo/v5"
)

type ValidateNodeReq struct {
	Kind   string                 `json:"kind" validate:"required"`
	Params map[string]interface{} `json:"params"`
}

type ValidateNodeResp struct {
	Ok      bool   `json:"ok"`
	Message string `json:"message"`
	Detail  string `json:"detail"`
}

func ValidateNode(c *echo.Context) error {
	var rq ValidateNodeReq
	if err := c.Bind(&rq); err != nil {
		return err
	}
	if err := validator.Struct(rq); err != nil {
		return err
	}
	if rq.Params == nil {
		rq.Params = map[string]interface{}{}
	}
	err := devflow.ValidateNode(c.Request().Context(), rq.Kind, rq.Params)
	if err != nil {
		return r.Resp(c, ValidateNodeResp{
			Ok:      false,
			Message: err.Error(),
			Detail:  "",
		})
	}
	return r.Resp(c, ValidateNodeResp{
		Ok:      true,
		Message: "ok",
		Detail:  "",
	})
}
