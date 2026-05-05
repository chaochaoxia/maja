package ws

import "github.com/gorilla/websocket"

// Client 表示单个 WebSocket 连接的占位骨架。
type Client struct {
    conn *websocket.Conn
}

// NewClient 创建一个新的 WebSocket 客户端包装。
func NewClient(conn *websocket.Conn) *Client {
    return &Client{conn: conn}
}

// Send 发送一条事件到当前连接。
func (c *Client) Send(event Event) error {
    return c.conn.WriteJSON(event)
}

// Read 读取一条来自当前连接的事件。
func (c *Client) Read(event *Event) error {
    return c.conn.ReadJSON(event)
}
