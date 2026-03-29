package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/example/webapp/internal/auth"
	"github.com/example/webapp/internal/repository"
	appws "github.com/example/webapp/internal/websocket"
	gorillaws "github.com/gorilla/websocket"
	"github.com/gin-gonic/gin"
)

var chatUpgrader = gorillaws.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// ChatHandler handles room-scoped WebSocket and depends on repositories.
type ChatHandler struct {
	Hub       *appws.RoomHub
	JWTSecret []byte
	Rooms     *repository.RoomRepository
	Messages  *repository.ChatMessageRepository
	Users     *repository.UserRepository
}

func (h *ChatHandler) tokenFrom(c *gin.Context) string {
	tok := c.Query("token")
	if tok != "" {
		return tok
	}
	tok, _ = c.Cookie(auth.CookieName)
	return tok
}

// HandleWebSocket connects to /ws/chat?room_id=1 (token via query or HttpOnly cookie).
func (h *ChatHandler) HandleWebSocket(c *gin.Context) {
	token := h.tokenFrom(c)
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "缺少 token"})
		return
	}
	claims, err := auth.ParseJWT(h.JWTSecret, token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "令牌无效"})
		return
	}
	rid64, err := strconv.ParseUint(c.Query("room_id"), 10, 64)
	if err != nil || rid64 == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少或无效 room_id"})
		return
	}
	roomID := uint(rid64)
	ok, err := h.Rooms.IsMember(roomID, claims.UserID)
	if err != nil || !ok {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权进入该会话"})
		return
	}
	conn, err := chatUpgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	client := appws.NewClient(h.Hub, conn, roomID, claims.UserID, claims.Username)
	h.Hub.Register(roomID, client)
	uid := claims.UserID
	uname := claims.Username
	go client.ReadLoop(func(content string) {
		msg, err := h.Messages.Create(roomID, uid, content)
		if err != nil {
			return
		}
		u := uname
		if msg.User.Username != "" {
			u = msg.User.Username
		}
		payload, err := json.Marshal(gin.H{
			"id":         msg.ID,
			"room_id":    msg.RoomID,
			"user_id":    msg.UserID,
			"username":   u,
			"content":    msg.Content,
			"created_at": msg.CreatedAt,
		})
		if err != nil {
			return
		}
		h.Hub.BroadcastToRoom(roomID, payload)
	})
}
