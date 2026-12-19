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
    registerAuthRoutes(router, deps)
    registerRoomRoutes(router, deps)
    return router
}

// newTestDeps 为 HTTP 测试构造最小可用依赖。
func newTestDeps(repo store.Repository) *Dependencies {
	sessions := service.NewSessionService(repo)
	var userRepo store.UserRepository
	if repo != nil {
		if typed, ok := repo.(store.UserRepository); ok {
			userRepo = typed
		}
	}
	authService := service.NewAuthService(userRepo)
	_ = authService.RestoreFromRepository()
	roomHub := appws.NewHub()
	roomService := service.NewRoomService(sessions, repo, roomHub)
	roomService.SetAuthService(authService)
	roomService.SetRoomCodeGenerator(func() string { return "824613" })
	_ = roomService.RestoreFromRepository()
	roomSocketHandler := appws.NewHandler(roomService, sessions, roomHub)
	return &Dependencies{
		RoomService:       roomService,
		AuthService:       authService,
		RoomSocketHandler: roomSocketHandler.Handle,
	}
}
