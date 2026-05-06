package http

import "github.com/gin-gonic/gin"

// Dependencies 聚合 HTTP 层需要的服务依赖。
type Dependencies struct {
	// RoomService 表示 HTTP 层依赖的房间业务服务。
	RoomService roomService
	// RoomSocketHandler 表示房间 WebSocket 连接入口处理函数。
	RoomSocketHandler gin.HandlerFunc
}

// createRoomRequest 表示建房接口的请求体。
type createRoomRequest struct {
	// Nickname 表示发起建房玩家的展示昵称。
	Nickname string `json:"nickname"`
	// TotalRounds 表示新房间整场预设的总局数。
	TotalRounds int `json:"totalRounds"`
}

// joinRoomRequest 表示入房接口的请求体。
type joinRoomRequest struct {
	// RoomCode 表示目标房间的房间编码。
	RoomCode string `json:"roomCode"`
	// Nickname 表示入房玩家的展示昵称。
	Nickname string `json:"nickname"`
}
