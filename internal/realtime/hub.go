package realtime

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type Message struct {
	Type      string `json:"type"`
	ProjectID int64  `json:"projectId"`
	Author    string `json:"author"`
	Body      string `json:"body"`
	Timestamp string `json:"timestamp"`
}

type Client struct {
	Conn      *websocket.Conn
	ProjectID int64
}

type Hub struct {
	mu       sync.RWMutex
	rooms    map[int64]map[*Client]bool
	upgrader websocket.Upgrader
}

func NewHub() *Hub {
	return &Hub{
		rooms: make(map[int64]map[*Client]bool),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}
}

func (h *Hub) Serve(c *gin.Context, projectID int64) (*Client, error) {
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return nil, err
	}

	client := &Client{Conn: conn, ProjectID: projectID}

	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.rooms[projectID]; !ok {
		h.rooms[projectID] = make(map[*Client]bool)
	}
	h.rooms[projectID][client] = true

	return client, nil
}

func (h *Hub) Remove(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if clients, ok := h.rooms[client.ProjectID]; ok {
		delete(clients, client)
		if len(clients) == 0 {
			delete(h.rooms, client.ProjectID)
		}
	}

	_ = client.Conn.Close()
}

func (h *Hub) Broadcast(projectID int64, message Message) {
	h.mu.RLock()
	clients := h.rooms[projectID]
	h.mu.RUnlock()

	for client := range clients {
		_ = client.Conn.WriteJSON(message)
	}
}
