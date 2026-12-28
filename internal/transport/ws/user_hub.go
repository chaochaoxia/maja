package ws

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"maja/internal/domain"
)

type userAuthVerifier interface {
	Authenticate(token string) (domain.User, bool)
}

type userClient struct {
	userID string
	conn   *websocket.Conn
	send   chan Event
	close  sync.Once
}

func (c *userClient) enqueue(ev Event) {
	select {
	case c.send <- ev:
	default:
	}
}

func (c *userClient) closeConn() {
	c.close.Do(func() {
		close(c.send)
		_ = c.conn.Close()
	})
}

// UserHub 管理登录用户的全局在线长连接，用于推送好友申请、私聊消息与 10 秒房间邀请弹窗。
type UserHub struct {
	mu      sync.RWMutex
	auth    userAuthVerifier
	clients map[string]map[*userClient]struct{}
}

// NewUserHub 创建用户级实时推送中心。
func NewUserHub(auth userAuthVerifier) *UserHub {
	return &UserHub{
		auth:    auth,
		clients: map[string]map[*userClient]struct{}{},
	}
}

// IsUserOnline 返回指定登录用户当前是否保持着在线长连接。
func (h *UserHub) IsUserOnline(userID string) bool {
	if userID == "" {
		return false
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients[userID]) > 0
}

// PushToUser 向指定登录用户的所有在线端推送一条事件。
func (h *UserHub) PushToUser(userID string, eventType string, data any) {
	if userID == "" {
		return
	}
	h.mu.RLock()
	set := h.clients[userID]
	targets := make([]*userClient, 0, len(set))
	for c := range set {
		targets = append(targets, c)
	}
	h.mu.RUnlock()

	ev := Event{Type: eventType, Data: data}
	for _, c := range targets {
		c.enqueue(ev)
	}
}

var userWSUpgrader = websocket.Upgrader{
	CheckOrigin: func(*http.Request) bool { return true },
}

// Handle 升级并维护 GET /ws/user?token=<authToken> 连接（游客禁止接入）。
func (h *UserHub) Handle(c *gin.Context) {
	if h.auth == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "auth unavailable"})
		return
	}
	token := strings.TrimSpace(c.Query("token"))
	if token == "" {
		token = strings.TrimSpace(c.GetHeader("X-Auth-Token"))
	}
	user, ok := h.auth.Authenticate(token)
	if !ok || user.UserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	conn, err := userWSUpgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	client := &userClient{
		userID: user.UserID,
		conn:   conn,
		send:   make(chan Event, 32),
	}

	h.mu.Lock()
	if h.clients[user.UserID] == nil {
		h.clients[user.UserID] = map[*userClient]struct{}{}
	}
	h.clients[user.UserID][client] = struct{}{}
	h.mu.Unlock()

	defer func() {
		h.mu.Lock()
		if set := h.clients[user.UserID]; set != nil {
			delete(set, client)
			if len(set) == 0 {
				delete(h.clients, user.UserID)
			}
		}
		h.mu.Unlock()
		client.closeConn()
	}()

	// Writer goroutine
	go func() {
		ticker := time.NewTicker(25 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case ev, open := <-client.send:
				if !open {
					return
				}
				_ = conn.SetWriteDeadline(time.Now().Add(8 * time.Second))
				if err := conn.WriteJSON(ev); err != nil {
					client.closeConn()
					return
				}
			case <-ticker.C:
				_ = conn.SetWriteDeadline(time.Now().Add(8 * time.Second))
				if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
					client.closeConn()
					return
				}
			}
		}
	}()

	_ = conn.SetReadDeadline(time.Now().Add(70 * time.Second))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(70 * time.Second))
	})
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
		_ = conn.SetReadDeadline(time.Now().Add(70 * time.Second))
	}
}
