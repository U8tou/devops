package sysim

import (
	"encoding/json"
	"log/slog"
	"pkg/auth"
	"pkg/conf"
	"pkg/middleware"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v5"
	"github.com/yitter/idgenerator-go/idgen"
)

const (
	writeChanSize = 100
	maxIMMsgSize  = 16 << 10
	maxRoomIDLen  = 128
	maxContentLen = 2000
)

var imUpgrader = websocket.Upgrader{
	CheckOrigin: middleware.IsOriginAllowed,
}

// Handler IM 聊天室 WebSocket 处理器
func Handler(c *echo.Context) error {
	reqCtx := c.Request().Context()
	token := middleware.RequestToken(c)
	device := middleware.ClientDevice(c)

	var clientId, nickName, avatar string
	if token != "" {
		loginId := auth.CheckToken(reqCtx, device, token)
		if loginId != "" {
			clientId = loginId
			if v, err := auth.GetSessField(reqCtx, loginId, "nickName"); err == nil && v != nil {
				if s, ok := v.(string); ok {
					nickName = s
				}
			}
			if nickName == "" {
				nickName = "用户" + loginId
			}
			if v, err := auth.GetSessField(reqCtx, loginId, "avatar"); err == nil && v != nil {
				if s, ok := v.(string); ok {
					avatar = conf.FileUrl(s)
				}
			}
		}
	}
	if clientId == "" {
		clientId = "0"
		nickName = "游客"
	}

	conn, err := imUpgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		return err
	}
	conn.SetReadLimit(maxIMMsgSize)

	connId := strconv.FormatInt(idgen.NextId(), 10)
	clientId = clientId + "_" + connId

	client := &ImClient{
		ID:        clientId,
		NickName:  nickName,
		WriteChan: make(chan []byte, writeChanSize),
	}

	var joinedRooms []string
	var roomsMu sync.Mutex

	defer func() {
		close(client.WriteChan)
		roomsMu.Lock()
		rooms := make([]string, len(joinedRooms))
		copy(rooms, joinedRooms)
		roomsMu.Unlock()
		LeaveAllRooms(clientId, rooms)
		for _, rid := range rooms {
			broadcastOffline(rid, clientId, nickName, avatar, GetRoomMemberCount(rid))
		}
		_ = conn.Close()
		slog.Debug("sys_im connection closed", "clientId", clientId)
	}()

	go func() {
		for data := range client.WriteChan {
			if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}
		}
	}()

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			return nil
		}

		var cm clientMsg
		if err := json.Unmarshal(msg, &cm); err != nil {
			sendError(client, "invalid json")
			continue
		}

		switch cm.Type {
		case "join":
			cm.RoomId = strings.TrimSpace(cm.RoomId)
			if !validRoomID(cm.RoomId) {
				sendError(client, "roomId required")
				continue
			}
			JoinRoom(cm.RoomId, clientId, client)
			roomsMu.Lock()
			joinedRooms = append(joinedRooms, cm.RoomId)
			roomsMu.Unlock()
			count := GetRoomMemberCount(cm.RoomId)
			sendJoined(client, cm.RoomId, count)
			broadcastOnline(cm.RoomId, clientId, nickName, avatar, count)

		case "leave":
			cm.RoomId = strings.TrimSpace(cm.RoomId)
			if !validRoomID(cm.RoomId) {
				sendError(client, "roomId required")
				continue
			}
			broadcastOffline(cm.RoomId, clientId, nickName, avatar, GetRoomMemberCount(cm.RoomId)-1)
			LeaveRoom(cm.RoomId, clientId)
			roomsMu.Lock()
			for i, r := range joinedRooms {
				if r == cm.RoomId {
					joinedRooms = append(joinedRooms[:i], joinedRooms[i+1:]...)
					break
				}
			}
			roomsMu.Unlock()
			sendLeft(client, cm.RoomId, GetRoomMemberCount(cm.RoomId))

		case "message":
			cm.RoomId = strings.TrimSpace(cm.RoomId)
			cm.Content = strings.TrimSpace(cm.Content)
			if !validRoomID(cm.RoomId) || cm.Content == "" {
				sendError(client, "roomId and content required")
				continue
			}
			if len(cm.Content) > maxContentLen {
				sendError(client, "content too long")
				continue
			}
			sm := buildServerMsg("message", cm.RoomId, clientId, nickName, avatar, cm.Content, "", time.Now().UnixMilli(), 0)
			data, _ := json.Marshal(sm)
			BroadcastToRoom(cm.RoomId, data, clientId)
			select {
			case client.WriteChan <- data:
			default:
			}

		default:
			sendError(client, "unknown type: "+cm.Type)
		}
	}
}

func validRoomID(roomID string) bool {
	if roomID == "" || len(roomID) > maxRoomIDLen {
		return false
	}
	return !strings.ContainsAny(roomID, "\r\n\t")
}

func sendError(client *ImClient, msg string) {
	data, _ := json.Marshal(serverMsg{Type: "error", Msg: msg})
	select {
	case client.WriteChan <- data:
	default:
	}
}

func sendJoined(client *ImClient, roomId string, memberCount int) {
	data, _ := json.Marshal(serverMsg{Type: "joined", RoomId: roomId, MemberCount: memberCount})
	select {
	case client.WriteChan <- data:
	default:
	}
}

func sendLeft(client *ImClient, roomId string, memberCount int) {
	data, _ := json.Marshal(serverMsg{Type: "left", RoomId: roomId, MemberCount: memberCount})
	select {
	case client.WriteChan <- data:
	default:
	}
}

func buildServerMsg(typ, roomId, from, nickName, avatar, content, msg string, t int64, memberCount int) serverMsg {
	loginId, connId := parseFrom(from)
	return serverMsg{
		Type:        typ,
		RoomId:      roomId,
		From:        from,
		LoginId:     loginId,
		ConnId:      connId,
		NickName:    nickName,
		Avatar:      avatar,
		Content:     content,
		Msg:         msg,
		Time:        t,
		MemberCount: memberCount,
	}
}

func parseFrom(from string) (loginId, connId string) {
	if idx := strings.Index(from, "_"); idx >= 0 {
		return from[:idx], from[idx+1:]
	}
	return from, ""
}

func broadcastOnline(roomId, from, nickName, avatar string, memberCount int) {
	sm := buildServerMsg("online", roomId, from, nickName, avatar, "", nickName+" 上线了", time.Now().UnixMilli(), memberCount)
	data, _ := json.Marshal(sm)
	BroadcastToRoom(roomId, data, from)
}

func broadcastOffline(roomId, from, nickName, avatar string, memberCount int) {
	sm := buildServerMsg("offline", roomId, from, nickName, avatar, "", nickName+" 下线了", time.Now().UnixMilli(), memberCount)
	data, _ := json.Marshal(sm)
	BroadcastToRoom(roomId, data, from)
}
