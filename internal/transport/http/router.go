package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"maja/internal/service"
	"maja/internal/store"
	appws "maja/internal/transport/ws"
)

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
		} else {
			c.Header("Access-Control-Allow-Origin", "*")
		}
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Auth-Token, X-Player-Token")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// NewRouter 创建 Gin 路由，并挂载当前已实现的接口。
func NewRouter(deps *Dependencies) *gin.Engine {
	if deps == nil {
		deps = newTestDeps(nil)
	}

	router := gin.New()
	router.Use(corsMiddleware())
	router.GET("/health", func(c *gin.Context) {
		c.String(200, "ok")
	})
	if deps.RoomSocketHandler != nil {
		router.GET("/ws/rooms/:roomCode", deps.RoomSocketHandler)
	}
	if deps.UserSocketHandler != nil {
		router.GET("/ws/user", deps.UserSocketHandler)
	}
	registerAuthRoutes(router, deps)
	registerRoomRoutes(router, deps)
	registerVoiceRoutes(router, deps)
	registerSocialRoutes(router, deps)
	registerLeaderboardRoutes(router, deps)
	registerAdminRoutes(router, deps)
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
	userHub := appws.NewUserHub(authService)
	var socialRepo store.SocialRepository
	if repo != nil {
		if typed, ok := repo.(store.SocialRepository); ok {
			socialRepo = typed
		}
	}
	socialService := service.NewSocialService(authService, roomService, socialRepo, userHub)
	_ = socialService.RestoreFromRepository()
	return &Dependencies{
		RoomService:       roomService,
		AuthService:       authService,
		SocialService:     socialService,
		RoomSocketHandler: roomSocketHandler.Handle,
		UserSocketHandler: userHub.Handle,
		WSStats:           roomHub,
	}
}
