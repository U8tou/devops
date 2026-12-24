package dev_process

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"admin/internal/datapermctx"
	devimpl "devops/impl/dev_process"
	"pkg/conf"
	"pkg/devflow"
	"pkg/errs"
	r "pkg/resp"
	"pkg/tools/datacv"

	"github.com/labstack/echo/v5"
)

const runStreamHeartbeat = 10 * time.Second

type sseProgressPayload struct {
	Type          string `json:"type"`
	NodeID        string `json:"nodeId,omitempty"`
	Kind          string `json:"kind,omitempty"`
	Line          string `json:"line,omitempty"`
	OK            bool   `json:"ok,omitempty"`
	Error         string `json:"error,omitempty"`
	StartedAtMs   int64  `json:"startedAtMs,omitempty"`
	DurationMs    int64  `json:"durationMs,omitempty"`
	TransferBytes int64  `json:"transferBytes,omitempty"`
	Skipped       bool   `json:"skipped,omitempty"`
}

type sseDonePayload struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

func appendSSE(event string, data []byte) []byte {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "event: %s\ndata: %s\n\n", event, data)
	return buf.Bytes()
}

func sseKeepaliveComment() []byte {
	return []byte(": keepalive\n\n")
}

// RunStream GET /dev_process/run_stream?id=流程ID — SSE 实时推送执行进度与日志
func RunStream(c *echo.Context) error {
	id := strings.TrimSpace(c.QueryParam("id"))
	if id == "" {
		return errs.New("id required")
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
	row, err := impl.Get(c.Request().Context(), id)
	if err != nil {
		return err
	}
	if row == nil {
		return errs.ERR_DB_NO_EXIST
	}
	if err := datapermctx.CheckCreateByWith(c, loginId, isRoot, row.CreateBy); err != nil {
		return err
	}

	flow := row.Flow
	procEnv := envJSONToMap(row.EnvJson)
	pid := datacv.StrToInt(id)
	reqCtx := c.Request().Context()

	runCtx, _, endRun := beginRunExecution(reqCtx, loginId, id, 30*time.Minute)
	defer endRun()

	res := c.Response()
	res.Header().Set(echo.HeaderContentType, "text/event-stream")
	res.Header().Set(echo.HeaderCacheControl, "no-cache")
	res.Header().Set(echo.HeaderConnection, "keep-alive")
	res.Header().Set("X-Accel-Buffering", "no")
	res.WriteHeader(http.StatusOK)

	flusher, ok := res.(http.Flusher)
	if !ok {
		return echo.NewHTTPError(http.StatusInternalServerError, "streaming unsupported")
	}
	w := res

	events := make(chan []byte, 256)
	heartbeat := time.NewTicker(runStreamHeartbeat)
	defer heartbeat.Stop()

	go func() {
		defer close(events)

		send := func(p sseProgressPayload) {
			if runCtx.Err() != nil {
				return
			}
			b, err := json.Marshal(p)
			if err != nil {
				return
			}
			var buf bytes.Buffer
			fmt.Fprintf(&buf, "event: progress\ndata: %s\n\n", b)
			select {
			case events <- buf.Bytes():
			case <-runCtx.Done():
			}
		}

		progress := &devflow.RunProgress{
			OnLog: func(line string) {
				send(sseProgressPayload{Type: "log", Line: line})
			},
			OnNodeStart: func(nodeID, kind string, startedAt time.Time) {
				send(sseProgressPayload{
					Type:        "node_start",
					NodeID:      nodeID,
					Kind:        kind,
					StartedAtMs: startedAt.UnixMilli(),
				})
			},
			OnNodeEnd: func(nodeID, kind string, stepErr error, duration time.Duration, transferBytes int64, skipped bool) {
				p := sseProgressPayload{
					Type:          "node_end",
					NodeID:        nodeID,
					Kind:          kind,
					OK:            stepErr == nil,
					DurationMs:    duration.Milliseconds(),
					TransferBytes: transferBytes,
					Skipped:       skipped,
				}
				if stepErr != nil {
					p.Error = stepErr.Error()
				}
				send(p)
			},
		}

		runStart := time.Now()
		started := runStart.Unix()
		logOut, runErr := devflow.Run(runCtx, flow, root, id, procEnv, progress)
		durationMs := time.Since(runStart).Milliseconds()
		status, logText := devflow.BuildLastExecRecord(logOut, runErr)
		if _, uerr := impl.UpdateLastExec(context.Background(), pid, started, durationMs, status, logText, loginId); uerr != nil {
			select {
			case events <- appendSSE("run_error", mustJSON(sseDonePayload{OK: false, Error: uerr.Error()})):
			case <-runCtx.Done():
			}
			return
		}

		if runErr != nil {
			if errors.Is(runErr, context.Canceled) || errors.Is(runErr, context.DeadlineExceeded) {
				select {
				case events <- appendSSE("cancelled", mustJSON(map[string]string{"reason": "cancelled"})):
				case <-runCtx.Done():
				}
				return
			}
			select {
			case events <- appendSSE("done", mustJSON(sseDonePayload{OK: false, Error: runErr.Error()})):
			case <-runCtx.Done():
			}
			return
		}
		select {
		case events <- appendSSE("done", mustJSON(sseDonePayload{OK: true})):
		case <-runCtx.Done():
		}
	}()

	write := func(chunk []byte) bool {
		if _, err := w.Write(chunk); err != nil {
			return false
		}
		flusher.Flush()
		return true
	}

	for {
		select {
		case <-reqCtx.Done():
			cancelRunExecution(loginId, id)
			return nil
		case chunk, ok := <-events:
			if !ok {
				return nil
			}
			if !write(chunk) {
				cancelRunExecution(loginId, id)
				return nil
			}
		case <-heartbeat.C:
			if !write(sseKeepaliveComment()) {
				cancelRunExecution(loginId, id)
				return nil
			}
		}
	}
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

// RunCancel POST /dev_process/run_cancel?id=
func RunCancel(c *echo.Context) error {
	id := strings.TrimSpace(c.QueryParam("id"))
	if id == "" {
		return errs.New("id required")
	}
	loginId, isRoot, err := datapermctx.LoginRoot(c)
	if err != nil {
		return err
	}
	impl := devimpl.Impl()
	row, err := impl.Get(c.Request().Context(), id)
	if err != nil {
		return err
	}
	if row == nil {
		return errs.ERR_DB_NO_EXIST
	}
	if err := datapermctx.CheckCreateByWith(c, loginId, isRoot, row.CreateBy); err != nil {
		return err
	}
	cancelRunExecution(loginId, id)
	return r.Resp(c, map[string]bool{"ok": true})
}
