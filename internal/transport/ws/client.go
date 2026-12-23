package ws

import (
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// CloseCodeSuperseded 表示同一座位被其他设备的新连接顶号接管。
const CloseCodeSuperseded = 4009

// Client 表示单个 WebSocket 连接的并发安全包装。
type Client struct {
	// writeMu 保护底层连接的并发写入与关闭帧发送。
	writeMu sync.Mutex
	// conn 表示当前客户端底层复用的 WebSocket 连接。
	conn *websocket.Conn
	// playerID 表示当前连接对应的玩家标识。
	playerID string
}

// NewClient 创建一个新的 WebSocket 客户端包装。
func NewClient(conn *websocket.Conn, playerID string) *Client {
	return &Client{conn: conn, playerID: playerID}
}

// Send 发送一条事件到当前连接。
func (c *Client) Send(event Event) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	return c.conn.WriteJSON(event)
}

// Read 读取一条来自当前连接的事件。
func (c *Client) Read(event *Event) error {
	return c.conn.ReadJSON(event)
}

// CloseSuperseded 向旧连接发送 4009 顶号关闭帧并关闭底层连接。
func (c *Client) CloseSuperseded() {
	if c == nil || c.conn == nil {
		return
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	_ = c.conn.WriteControl(
		websocket.CloseMessage,
		websocket.FormatCloseMessage(CloseCodeSuperseded, "superseded"),
		time.Now().Add(time.Second),
	)
	_ = c.conn.Close()
}
