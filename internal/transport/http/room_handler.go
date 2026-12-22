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
	CreateRoomWithAvatar(nickname string, totalRounds int, avatar string) (*domain.Room, string, string, error)
	CreateRoomWithOptions(nickname string, totalRounds int, avatar string, ruleSet domain.RuleSet) (*domain.Room, string, string, error)
	CreateRoomForUser(user *domain.User, nickname string, totalRounds int, avatar string, ruleSet domain.RuleSet) (*domain.Room, string, string, error)
	CreateSoloMatch(nickname string, totalRounds int) (*domain.Room, string, string, error)
	CreateSoloMatchWithAvatar(nickname string, totalRounds int, avatar string) (*domain.Room, string, string, error)
	CreateSoloMatchWithOptions(nickname string, totalRounds int, avatar string, ruleSet domain.RuleSet) (*domain.Room, string, string, error)
	CreateSoloMatchForUser(user *domain.User, nickname string, totalRounds int, avatar string, ruleSet domain.RuleSet) (*domain.Room, string, string, error)
	JoinRoom(roomCode string, nickname string) (*domain.Room, string, string, error)
	JoinRoomWithAvatar(roomCode string, nickname string, avatar string) (*domain.Room, string, string, error)
	JoinRoomForUser(user *domain.User, roomCode string, nickname string, avatar string) (*domain.Room, string, string, error)
	SelectSeatByToken(roomCode string, token string, targetSeatIndex int) (*domain.Room, error)
	SelectAvatarByToken(roomCode string, token string, avatar string) (*domain.Room, error)
	GetRoom(roomCode string) (*domain.Room, error)
	GetMatchSummary(roomCode string) (domain.MatchSummary, error)
	GetRoundLog(roomCode string, roundIndex int) (service.RoundLog, error)
	StartMatchByToken(roomCode string, token string) (*domain.RoundState, error)
	StartNextRoundByToken(roomCode string, token string) (*domain.RoundState, error)
	LeaveRoomByToken(roomCode string, token string) (*domain.Room, error)
	DismissRoomByToken(roomCode string, token string) error
	TransferOwnerByToken(roomCode string, token string, targetSeatIndex int) (*domain.Room, error)
	FinishMatchEarlyByToken(roomCode string, token string) (domain.MatchSummary, error)
	ProposeContinueByToken(roomCode string, token string, addedRounds int) (*domain.ContinueVote, error)
	RespondContinueByToken(roomCode string, token string, voteID string, decision string) (*domain.ContinueVote, error)
	LeaveFinishedRoomByToken(roomCode string, token string) error
}

// registerRoomRoutes 注册房间相关接口。
func registerRoomRoutes(router *gin.Engine, deps *Dependencies) {
	router.POST("/api/rooms", func(c *gin.Context) {
		var req createRoomRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		authUser := resolveAuthenticatedUser(c, deps)
		room, playerID, token, err := deps.RoomService.CreateRoomForUser(authUser, req.Nickname, req.TotalRounds, req.Avatar, domain.RuleSet(req.RuleSet))
		if err != nil {
			status := http.StatusInternalServerError
			if err.Error() == "invalid avatar" || err.Error() == "avatar too large" || err.Error() == "invalid ruleSet" {
				status = http.StatusBadRequest
			}
			c.JSON(status, gin.H{"error": err.Error()})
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

		authUser := resolveAuthenticatedUser(c, deps)
		room, playerID, token, err := deps.RoomService.CreateSoloMatchForUser(authUser, req.Nickname, req.TotalRounds, req.Avatar, domain.RuleSet(req.RuleSet))
		if err != nil {
			status := http.StatusInternalServerError
			if err.Error() == "invalid avatar" || err.Error() == "avatar too large" || err.Error() == "invalid ruleSet" {
				status = http.StatusBadRequest
			}
			c.JSON(status, gin.H{"error": err.Error()})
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

		authUser := resolveAuthenticatedUser(c, deps)
		room, playerID, token, err := deps.RoomService.JoinRoomForUser(authUser, req.RoomCode, req.Nickname, req.Avatar)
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

	router.POST("/api/rooms/:roomCode/seat", func(c *gin.Context) {
		token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		var req selectSeatRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		room, err := deps.RoomService.SelectSeatByToken(c.Param("roomCode"), token, req.SeatIndex)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, room)
	})

	router.POST("/api/rooms/:roomCode/avatar", func(c *gin.Context) {
		token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		var req selectAvatarRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		room, err := deps.RoomService.SelectAvatarByToken(c.Param("roomCode"), token, req.Avatar)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, room)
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

	router.POST("/api/rooms/:roomCode/transfer-owner", func(c *gin.Context) {
		token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		var req transferOwnerRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		room, err := deps.RoomService.TransferOwnerByToken(c.Param("roomCode"), token, req.TargetSeatIndex)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, room)
	})

	router.POST("/api/rooms/:roomCode/finish", func(c *gin.Context) {
		token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		summary, err := deps.RoomService.FinishMatchEarlyByToken(c.Param("roomCode"), token)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, summary)
	})

	router.POST("/api/rooms/:roomCode/continue/propose", func(c *gin.Context) {
		token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		var req proposeContinueRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		vote, err := deps.RoomService.ProposeContinueByToken(c.Param("roomCode"), token, req.AddedRounds)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, vote)
	})

	router.POST("/api/rooms/:roomCode/continue/respond", func(c *gin.Context) {
		token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		var req respondContinueRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		vote, err := deps.RoomService.RespondContinueByToken(c.Param("roomCode"), token, req.VoteID, req.Decision)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, vote)
	})

	router.POST("/api/rooms/:roomCode/continue/leave", func(c *gin.Context) {
		token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		if err := deps.RoomService.LeaveFinishedRoomByToken(c.Param("roomCode"), token); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.Status(http.StatusNoContent)
	})
}
