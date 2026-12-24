package dev_process

import (
	"context"
	"errors"
	"strings"
	"time"

	"admin/internal/datapermctx"
	devimpl "devops/impl/dev_process"
	"pkg/conf"
	"pkg/devflow"
	"pkg/errs"
	r "pkg/resp"
	"pkg/tools/datacv"

	"pkg/validator"

	"github.com/labstack/echo/v5"
)

type RunReq struct {
	Id string `json:"id" validate:"required,number"`
}

type RunResp struct {
	Ok  bool   `json:"ok"`
	Log string `json:"log"`
}

func Run(c *echo.Context) error {
	var rq RunReq
	if err := c.Bind(&rq); err != nil {
		return err
	}
	if err := validator.Struct(rq); err != nil {
		return err
	}
	root := strings.TrimSpace(conf.Devops.WorkspaceRoot)
	if root == "" {
		return errs.New("devops.workspaceRoot 未配置，请在 setting.yaml 中设置 devops.workspaceRoot")
	}
	loginId, isRoot, err := datapermctx.LoginRoot(c)
	if err != nil {
		return err
	}
	impl := devimpl.Impl()
	row, err := impl.Get(c.Request().Context(), rq.Id)
	if err != nil {
		return err
	}
	if row == nil {
		return errs.ERR_DB_NO_EXIST
	}
	if err := datapermctx.CheckCreateByWith(c, loginId, isRoot, row.CreateBy); err != nil {
		return err
	}

	parent := c.Request().Context()
	if parent == nil {
		parent = context.Background()
	}
	runCtx, _, endRun := beginRunExecution(parent, loginId, rq.Id, 0)
	defer endRun()

	runStart := time.Now()
	started := runStart.Unix()
	procEnv := envJSONToMap(row.EnvJson)
	logOut, runErr := devflow.Run(runCtx, row.Flow, root, rq.Id, procEnv, nil)
	durationMs := time.Since(runStart).Milliseconds()
	status, logText := devflow.BuildLastExecRecord(logOut, runErr)
	pid := datacv.StrToInt(rq.Id)
	if _, uerr := impl.UpdateLastExec(c.Request().Context(), pid, started, durationMs, status, logText, loginId); uerr != nil {
		return uerr
	}
	if runErr != nil {
		if errors.Is(runErr, context.Canceled) || errors.Is(runErr, context.DeadlineExceeded) {
			return echo.ErrServiceUnavailable
		}
		return errs.Sys(runErr)
	}
	return r.Resp(c, RunResp{Ok: true, Log: logOut})
}
