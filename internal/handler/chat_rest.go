package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/example/webapp/internal/middleware"
	"github.com/gin-gonic/gin"
)

type dmReq struct {
	PeerID uint `json:"peer_id" binding:"required"`
}

type groupReq struct {
	Name      string `json:"name" binding:"required,min=1,max=128"`
	MemberIDs []uint `json:"member_ids"`
}

type postMsgReq struct {
	Content string `json:"content" binding:"required,min=1"`
}

// SearchUsers finds accounts by username/email fragment (for starting DMs).
func (h *ChatHandler) SearchUsers(c *gin.Context) {
	q := c.Query("q")
	list, err := h.Users.SearchByQuery(q, 20)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}
	out := make([]gin.H, 0, len(list))
	for _, u := range list {
		out = append(out, gin.H{
			"id":       u.ID,
			"username": u.Username,
		})
	}
	c.JSON(http.StatusOK, gin.H{"users": out})
}

// ListRooms returns rooms for the current user with display titles.
func (h *ChatHandler) ListRooms(c *gin.Context) {
	self, ok := middleware.AuthUserIDUint(c)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "会话异常"})
		return
	}
	rooms, err := h.Rooms.ListForUser(self)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}
	out := make([]gin.H, 0, len(rooms))
	for _, r := range rooms {
		item := gin.H{
			"id":         r.ID,
			"type":       r.Type,
			"name":       r.Name,
			"updated_at": r.UpdatedAt,
		}
		if r.Type == "direct" {
			peer, err := h.Rooms.OtherMemberInDirect(r.ID, self)
			if err == nil && peer != nil {
				item["title"] = peer.Username
				item["peer_id"] = peer.ID
			} else {
				item["title"] = "私聊"
			}
		} else {
			item["title"] = r.Name
		}
		out = append(out, item)
	}
	c.JSON(http.StatusOK, gin.H{"rooms": out})
}

// CreateDM opens or returns existing 1:1 room.
func (h *ChatHandler) CreateDM(c *gin.Context) {
	var req dmReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数无效"})
		return
	}
	self, ok := middleware.AuthUserIDUint(c)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "会话异常"})
		return
	}
	if req.PeerID == self {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能与自己私聊"})
		return
	}
	if _, err := h.Users.FindByID(req.PeerID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}
	room, err := h.Rooms.FindOrCreateDirect(self, req.PeerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"room": room})
}

// CreateGroup creates a named group and adds members (including creator).
func (h *ChatHandler) CreateGroup(c *gin.Context) {
	var req groupReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数无效"})
		return
	}
	self, ok := middleware.AuthUserIDUint(c)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "会话异常"})
		return
	}
	room, err := h.Rooms.CreateGroup(req.Name, self, req.MemberIDs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"room": room})
}

// ListMessages returns history for a room (member only).
func (h *ChatHandler) ListMessages(c *gin.Context) {
	self, ok := middleware.AuthUserIDUint(c)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "会话异常"})
		return
	}
	rid, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效房间"})
		return
	}
	memberOk, err := h.Rooms.IsMember(uint(rid), self)
	if err != nil || !memberOk {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权查看"})
		return
	}
	limit := 50
	if v := c.Query("limit"); v != "" {
		if n, e := strconv.Atoi(v); e == nil && n > 0 && n <= 200 {
			limit = n
		}
	}
	var before uint
	if v := c.Query("before"); v != "" {
		if n, e := strconv.ParseUint(v, 10, 64); e == nil {
			before = uint(n)
		}
	}
	list, err := h.Messages.ListByRoom(uint(rid), limit, before)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"messages": list})
}

// PostMessageREST saves a message without WebSocket (fallback / notifications).
func (h *ChatHandler) PostMessageREST(c *gin.Context) {
	var req postMsgReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数无效"})
		return
	}
	self, ok := middleware.AuthUserIDUint(c)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "会话异常"})
		return
	}
	rid, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效房间"})
		return
	}
	memberOk, err := h.Rooms.IsMember(uint(rid), self)
	if err != nil || !memberOk {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权发送"})
		return
	}
	msg, err := h.Messages.Create(uint(rid), self, req.Content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "发送失败"})
		return
	}
	if h.Hub != nil {
		uname := msg.User.Username
		if uname == "" {
			if v, ok := c.Get(middleware.AuthUsernameKey); ok {
				uname, _ = v.(string)
			}
		}
		payload, err := json.Marshal(gin.H{
			"id":         msg.ID,
			"room_id":    msg.RoomID,
			"user_id":    msg.UserID,
			"username":   uname,
			"content":    msg.Content,
			"created_at": msg.CreatedAt,
		})
		if err == nil {
			h.Hub.BroadcastToRoom(uint(rid), payload)
		}
	}
	c.JSON(http.StatusCreated, msg)
}
