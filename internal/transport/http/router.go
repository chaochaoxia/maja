package http

import (
	"github.com/gin-gonic/gin"
	"maja/internal/service"
	"maja/internal/store"
	appws "maja/internal/transport/ws"
)

// NewRouter 创建 Gin 路由，并挂载当前已实现的接口。
func NewRouter(deps *Dependencies) *gin.Engine {
    if deps == nil {
        deps = newTestDeps(nil)
    }

    router := gin.New()
    router.GET("/health", func(c *gin.Context) {
        c.String(200, "ok")
    })
    if deps.RoomSocketHandler != nil {
        router.GET("/ws/rooms/:roomCode", deps.RoomSocketHandler)
    }
    registerRoomRoutes(router, deps)
    return router
}

// newTestDeps 为 HTTP 测试构造最小可用依赖。
func newTestDeps(repo store.Repository) *Dependencies {
	sessions := service.NewSessionService(repo)
	roomHub := appws.NewHub()
	roomService := service.NewRoomService(sessions, repo, roomHub)
	roomService.SetRoomCodeGenerator(func() string { return "824613" })
	_ = roomService.RestoreFromRepository()
	roomSocketHandler := appws.NewHandler(roomService, sessions, roomHub)
	return &Dependencies{RoomService: roomService, RoomSocketHandler: roomSocketHandler.Handle}
}
