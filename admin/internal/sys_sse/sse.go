package syssse

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand"
	"net/http"
	"pkg/auth"
	"pkg/middleware"
	"pkg/sse"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/yitter/idgenerator-go/idgen"
)

const (
	heartbeatInterval = 15 * time.Second
	guestPrefix       = "guest"
)

var motivationalQuotes = []string{
	"天道酬勤，每一份努力都会开花结果。",
	"越努力，越幸运，坚持就是胜利。",
	"今日事今日毕，明天会更好。",
	"心怀希望，向阳而生。",
	"行动是治愈恐惧的良药。",
	"做最好的自己，遇见更好的未来。",
	"每一次付出，都是在为成功铺路。",
	"相信自己，你一定可以。",
	"保持热爱，奔赴山海。",
	"星光不问赶路人，时光不负有心人。",
}

func sseComment(msg string) []byte {
	return fmt.Appendf(nil, ": %s\n\n", msg)
}

func getTimeGreeting() string {
	hour := time.Now().Hour()
	switch {
	case hour >= 0 && hour < 5:
		return "凌晨好"
	case hour >= 5 && hour < 8:
		return "早上好"
	case hour >= 8 && hour < 11:
		return "上午好"
	case hour >= 11 && hour < 13:
		return "中午好"
	case hour >= 13 && hour < 17:
		return "下午好"
	case hour >= 17 && hour < 19:
		return "傍晚好"
	default:
		return "晚上好"
	}
}

func randomMotivational() string {
	return motivationalQuotes[rand.Intn(len(motivationalQuotes))]
}

func buildWelcomeGreeting(ctx context.Context, sseId string) string {
	var name string
	if strings.HasPrefix(sseId, guestPrefix) {
		name = "游客"
	} else {
		if idx := strings.Index(sseId, "_"); idx > 0 {
			loginId := sseId[:idx]
			if v, err := auth.GetSessField(ctx, loginId, "nickName"); err == nil && v != nil {
				if s, ok := v.(string); ok && s != "" {
					name = s
				} else {
					name = "用户"
				}
			} else {
				name = "用户"
			}
		} else {
			name = "用户"
		}
	}
	return fmt.Sprintf("%s，%s，%s", getTimeGreeting(), name, randomMotivational())
}

// Sse GET /sys_sse — Server-Sent Events 长连接
func Sse(c *echo.Context) error {
	connId := strconv.FormatInt(idgen.NextId(), 10)
	reqCtx := c.Request().Context()

	token := middleware.RequestToken(c)
	var sseId string
	if token != "" {
		device := middleware.ClientDevice(c)
		loginId := auth.CheckToken(reqCtx, device, token)
		if loginId != "" {
			sseId = loginId + "_" + connId
		} else {
			sseId = guestPrefix + "_" + connId
		}
	} else {
		sseId = guestPrefix + "_" + connId
	}

	client := &sse.SseClient{}
	client.Create(sseId)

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
	client.SetCli(sseId, client)
	_ = sse.TargetedText(sseId, sse.TagGreeting, buildWelcomeGreeting(context.Background(), sseId))
	ticker := time.NewTicker(heartbeatInterval)
	defer func() {
		ticker.Stop()
		client.DelCli(sseId)
		slog.Debug("SSE connection closed", "sseId", sseId)
	}()

	write := func(data []byte) bool {
		if _, err := w.Write(data); err != nil {
			return false
		}
		flusher.Flush()
		return true
	}

	for {
		select {
		case <-reqCtx.Done():
			return nil
		case data, ok := <-client.GetData():
			if !ok {
				return nil
			}
			if !write(data) {
				return nil
			}
		case <-ticker.C:
			if !write(sseComment("heartbeat")) {
				return nil
			}
		}
	}
}

func SendToUser(username, tag, msg string) int {
	return sse.SendToUser(username, tag, msg)
}

func BroadcastText(tag, msg string) int {
	return sse.BroadcastText(tag, msg)
}
