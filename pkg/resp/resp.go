package resp

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"pkg/apicrypt"
	"pkg/conf"
	"pkg/errs"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"
)

// MyResp 统一响应结构
// @Description 统一响应结构
type MyResp struct {
	Code      int    `json:"code"`
	Msg       string `json:"msg"`
	Data      any    `json:"data,omitempty"`
	Timestamp string `json:"timestamp"`
}

func sendJSON(c *echo.Context, httpStatus int, body *MyResp) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	key := strings.TrimSpace(conf.App.EncryptKey)
	if key != "" {
		if v, ok := c.Get(apicrypt.LocalsEncResponse).(bool); ok && v {
			enc, err := apicrypt.EncryptToEnvelopeJSON(raw, key)
			if err != nil {
				return err
			}
			c.Response().Header().Set(apicrypt.HeaderName, apicrypt.HeaderValue)
			c.Response().Header().Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			return c.Blob(httpStatus, echo.MIMEApplicationJSON, enc)
		}
	}
	return c.JSON(httpStatus, body)
}

func Ok(c *echo.Context) error {
	resp := &MyResp{
		Code:      200,
		Msg:       "success",
		Timestamp: strconv.FormatInt(time.Now().Unix(), 10),
	}
	return sendJSON(c, http.StatusOK, resp)
}

func Resp(c *echo.Context, data any) error {
	resp := &MyResp{
		Code:      200,
		Msg:       "success",
		Data:      data,
		Timestamp: strconv.FormatInt(time.Now().Unix(), 10),
	}
	return sendJSON(c, http.StatusOK, resp)
}

func Error(c *echo.Context, err error) error {
	if errors.Is(err, context.Canceled) {
		return nil
	}
	var resp MyResp
	resp.Timestamp = strconv.FormatInt(time.Now().Unix(), 10)
	httpStatus := http.StatusOK

	var errsErr *errs.Errs
	if errors.As(err, &errsErr) {
		resp.Code = errsErr.Code
		resp.Msg = errsErr.Msg
		resp.Data = errsErr.Data
		if errsErr.Code >= 400 && errsErr.Code < 600 {
			httpStatus = errsErr.Code
		}
		return sendJSON(c, httpStatus, &resp)
	}

	var fieldError validator.ValidationErrors
	if errors.As(err, &fieldError) {
		resp.Code = http.StatusBadRequest
		resp.Msg = http.StatusText(http.StatusBadRequest)
		resp.Data = fieldError.Error()
		return sendJSON(c, http.StatusBadRequest, &resp)
	}

	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		resp.Code = http.StatusBadRequest
		resp.Msg = http.StatusText(http.StatusBadRequest)
		return sendJSON(c, http.StatusBadRequest, &resp)
	}

	var he *echo.HTTPError
	if errors.As(err, &he) {
		resp.Code = he.Code
		if he.Message != "" {
			resp.Msg = he.Message
		} else {
			resp.Msg = http.StatusText(he.Code)
		}
		return sendJSON(c, he.Code, &resp)
	}

	// Echo v5 内置 ErrNotFound 等实现 HTTPStatusCoder，但不是 *HTTPError
	var statusCoder echo.HTTPStatusCoder
	if errors.As(err, &statusCoder) {
		code := statusCoder.StatusCode()
		resp.Code = code
		resp.Msg = http.StatusText(code)
		return sendJSON(c, code, &resp)
	}

	log.Println("❌ 系统异常:", err.Error())
	resp.Code = errs.ERR_SYS_DEFAULT.Code
	resp.Msg = errs.ERR_SYS_DEFAULT.Msg
	return sendJSON(c, http.StatusInternalServerError, &resp)
}
