package syswebsocket

import (
	"encoding/json"
	"log/slog"
	"pkg/middleware"
	r "pkg/resp"
	wsclient "pkg/websocket"
	"strings"
	"unicode"

	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v5"
)

const (
	writeChanSize       = 100
	maxWebSocketMsgSize = 32 << 10
	maxUUIDLen          = 128
)

var upgrader = websocket.Upgrader{
	CheckOrigin: middleware.IsOriginAllowed,
}

// Handler WebSocket 全双工连接
func Handler(c *echo.Context) error {
	uuid := strings.TrimSpace(c.QueryParam("uuid"))
	if !validClientID(uuid) {
		return r.ErrBadRequest("uuid is required")
	}

	conn, err := upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		return err
	}
	conn.SetReadLimit(maxWebSocketMsgSize)

	client := &wsclient.Client{
		ID:        uuid,
		WriteChan: make(chan []byte, writeChanSize),
	}
	client.SetClient(uuid, client)

	defer func() {
		close(client.WriteChan)
		client.DelClient(uuid)
		_ = conn.Close()
		slog.Debug("WebSocket connection closed", "uuid", uuid)
	}()

	go func() {
		for data := range client.WriteChan {
			if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}
		}
	}()

	for {
		mt, msg, err := conn.ReadMessage()
		if err != nil {
			return nil
		}
		switch mt {
		case websocket.TextMessage:
			slog.Debug("WebSocket recv text", "uuid", uuid, "msg", string(msg))
			_ = conn.WriteMessage(websocket.TextMessage, msg)
		case websocket.BinaryMessage:
			slog.Debug("WebSocket recv binary", "uuid", uuid)
		case websocket.CloseMessage:
			return nil
		}
	}
}

func validClientID(id string) bool {
	if id == "" || len(id) > maxUUIDLen {
		return false
	}
	for _, r := range id {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' || r == '.' || r == ':' {
			continue
		}
		return false
	}
	return true
}

func SendMsg(uuid string, tag string, msg string) {
	payload, _ := json.Marshal(map[string]any{
		"event": "message",
		"tag":   tag,
		"data":  msg,
	})
	wsclient.SendTo(uuid, payload)
}
