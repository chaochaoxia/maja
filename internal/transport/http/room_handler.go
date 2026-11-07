package http

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"maja/internal/domain"
	"maja/internal/service"
)

// roomService 约束 HTTP 层依赖的最小房间能力。
type roomService interface {
	CreateRoom(nickname string, totalRounds int) (*domain.Room, string, string, error)
	CreateSoloMatch(nickname string, totalRounds int) (*domain.Room, string, string, error)
	JoinRoom(roomCode string, nickname string) (*domain.Room, string, string, error)
	GetRoom(roomCode string) (*domain.Room, error)
	GetMatchSummary(roomCode string) (domain.MatchSummary, error)
	GetRoundLog(roomCode string, roundIndex int) (service.RoundLog, error)
	StartMatchByToken(roomCode string, token string) (*domain.RoundState, error)
	StartNextRoundByToken(roomCode string, token string) (*domain.RoundState, error)
	LeaveRoomByToken(roomCode string, token string) (*domain.Room, error)
	DismissRoomByToken(roomCode string, token string) error
}

// registerRoomRoutes 注册房间相关接口。
func registerRoomRoutes(router *gin.Engine, deps *Dependencies) {
	router.POST("/api/rooms", func(c *gin.Context) {
		var req createRoomRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		room, playerID, token, err := deps.RoomService.CreateRoom(req.Nickname, req.TotalRounds)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"room":        room,
			"playerId":    playerID,
			"playerToken": token,
		})
	})

	router.POST("/api/rooms/solo", func(c *gin.Context) {
		var req createRoomRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		room, playerID, token, err := deps.RoomService.CreateSoloMatch(req.Nickname, req.TotalRounds)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"room":        room,
			"playerId":    playerID,
			"playerToken": token,
		})
	})

	router.POST("/api/rooms/join", func(c *gin.Context) {
		var req joinRoomRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		room, playerID, token, err := deps.RoomService.JoinRoom(req.RoomCode, req.Nickname)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"room":        room,
			"playerId":    playerID,
			"playerToken": token,
		})
	})

	router.GET("/api/rooms/:roomCode", func(c *gin.Context) {
		room, err := deps.RoomService.GetRoom(c.Param("roomCode"))
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, room)
	})

	router.GET("/api/rooms/:roomCode/summary", func(c *gin.Context) {
		summary, err := deps.RoomService.GetMatchSummary(c.Param("roomCode"))
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, summary)
	})

	router.GET("/api/rooms/:roomCode/rounds/:roundIndex/log", func(c *gin.Context) {
		roundIndex, err := strconv.Atoi(c.Param("roundIndex"))
		if err != nil || roundIndex <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid round"})
			return
		}
		log, err := deps.RoomService.GetRoundLog(c.Param("roomCode"), roundIndex)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, log)
	})

	router.POST("/api/rooms/:roomCode/start", func(c *gin.Context) {
		token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}

		if _, err := deps.RoomService.StartMatchByToken(c.Param("roomCode"), token); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		room, err := deps.RoomService.GetRoom(c.Param("roomCode"))
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, room)
	})

	router.POST("/api/rooms/:roomCode/leave", func(c *gin.Context) {
		token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}

		room, err := deps.RoomService.LeaveRoomByToken(c.Param("roomCode"), token)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, room)
	})

	router.POST("/api/rooms/:roomCode/dismiss", func(c *gin.Context) {
		token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}

		if err := deps.RoomService.DismissRoomByToken(c.Param("roomCode"), token); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.Status(http.StatusNoContent)
	})

	router.POST("/api/rooms/:roomCode/rounds/next", func(c *gin.Context) {
		token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}

		if _, err := deps.RoomService.StartNextRoundByToken(c.Param("roomCode"), token); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		room, err := deps.RoomService.GetRoom(c.Param("roomCode"))
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, room)
	})
}
