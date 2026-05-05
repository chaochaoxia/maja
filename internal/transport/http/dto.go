package http

import "github.com/gin-gonic/gin"

// Dependencies 聚合 HTTP 层需要的服务依赖。
type Dependencies struct {
    RoomService       roomService
    RoomSocketHandler gin.HandlerFunc
}

// createRoomRequest 表示建房接口的请求体。
type createRoomRequest struct {
    Nickname    string `json:"nickname"`
    TotalRounds int    `json:"totalRounds"`
}

// joinRoomRequest 表示入房接口的请求体。
type joinRoomRequest struct {
    RoomCode string `json:"roomCode"`
    Nickname string `json:"nickname"`
}
