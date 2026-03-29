package websocket

import (
	"encoding/json"
	"sync"
	"time"

	gorillaws "github.com/gorilla/websocket"
)

// RoomHub routes WebSocket clients by room ID (private DMs and groups).
type RoomHub struct {
	mu    sync.RWMutex
	rooms map[uint]map[*Client]struct{}
}

func NewRoomHub() *RoomHub {
	return &RoomHub{rooms: make(map[uint]map[*Client]struct{})}
}

func (h *RoomHub) Register(roomID uint, c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.rooms[roomID] == nil {
		h.rooms[roomID] = make(map[*Client]struct{})
	}
	h.rooms[roomID][c] = struct{}{}
	c.RoomID = roomID
}

func (h *RoomHub) Unregister(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	rid := c.RoomID
	if m, ok := h.rooms[rid]; ok {
		delete(m, c)
		if len(m) == 0 {
			delete(h.rooms, rid)
		}
	}
	_ = c.conn.Close()
}

// BroadcastToRoom sends a text frame to all subscribers of a room.
func (h *RoomHub) BroadcastToRoom(roomID uint, payload []byte) {
	h.mu.RLock()
	clients := make([]*Client, 0)
	if m, ok := h.rooms[roomID]; ok {
		for c := range m {
			clients = append(clients, c)
		}
	}
	h.mu.RUnlock()
	deadline := time.Now().Add(10 * time.Second)
	var failed []*Client
	for _, c := range clients {
		_ = c.conn.SetWriteDeadline(deadline)
		if err := c.conn.WriteMessage(gorillaws.TextMessage, payload); err != nil {
			failed = append(failed, c)
		}
	}
	for _, c := range failed {
		h.Unregister(c)
	}
}

// Client is one WebSocket connection in a room.
type Client struct {
	hub      *RoomHub
	conn     *gorillaws.Conn
	RoomID   uint
	UserID   uint
	Username string
}

func NewClient(hub *RoomHub, conn *gorillaws.Conn, roomID, userID uint, username string) *Client {
	return &Client{
		hub: hub, conn: conn, RoomID: roomID, UserID: userID, Username: username,
	}
}

// ReadLoop invokes onMessage for each JSON object {"content":"..."}.
func (c *Client) ReadLoop(onMessage func(content string)) {
	defer c.hub.Unregister(c)
	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		var m struct {
			Content string `json:"content"`
		}
		if err := json.Unmarshal(data, &m); err != nil {
			continue
		}
		if m.Content == "" {
			continue
		}
		if onMessage != nil {
			onMessage(m.Content)
		}
	}
}
