package middleware

import (
	"context"
	"errors"
	"time"

	"github.com/labstack/echo/v5"
	emw "github.com/labstack/echo/v5/middleware"
)

const (
	DefaultTimeout  = 2 * time.Second
	TimeoutExport   = 10 * time.Second
	TimeoutImport   = 30 * time.Second
	TimeoutValidate = 30 * time.Second
	TimeoutEditMind = 30 * time.Second
	TimeoutRun      = 35 * time.Minute
)

var streamingPaths = map[string]struct{}{}

// RegisterStreaming 在 route.go 注册 SSE/WebSocket 等流式路由时显式调用。
func RegisterStreaming(path string) {
	streamingPaths[path] = struct{}{}
}

// Timeout 路由级 handler 超时上限；前端 abort 会立即 cancel，与此处时长无关。
func Timeout(d time.Duration) echo.MiddlewareFunc {
	return emw.ContextTimeoutWithConfig(emw.ContextTimeoutConfig{
		Timeout:      d,
		ErrorHandler: contextTimeoutErrorHandler,
	})
}

func contextTimeoutErrorHandler(c *echo.Context, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) {
		return nil
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return echo.ErrServiceUnavailable.Wrap(err)
	}
	return err
}

// IsStreamingRoute 供 Gzip / ApiCrypto 跳过流式响应。
func IsStreamingRoute(c *echo.Context) bool {
	_, ok := streamingPaths[c.Path()]
	return ok
}
