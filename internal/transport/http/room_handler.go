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
	CreateRoomForUserWithPassword(user *domain.User, nickname string, totalRounds int, avatar string, ruleSet domain.RuleSet, password string) (*domain.Room, string, string, error)
	CreateRoomForUserWithConfig(user *domain.User, nickname string, totalRounds int, avatar string, ruleSet domain.RuleSet, ruleConfig domain.RoomRuleConfig, password string) (*domain.Room, string, string, error)
	CreateSoloMatch(nickname string, totalRounds int) (*domain.Room, string, string, error)
	CreateSoloMatchWithAvatar(nickname string, totalRounds int, avatar string) (*domain.Room, string, string, error)
	CreateSoloMatchWithOptions(nickname string, totalRounds int, avatar string, ruleSet domain.RuleSet) (*domain.Room, string, string, error)
	CreateSoloMatchForUser(user *domain.User, nickname string, totalRounds int, avatar string, ruleSet domain.RuleSet) (*domain.Room, string, string, error)
	CreateSoloMatchForUserWithConfig(user *domain.User, nickname string, totalRounds int, avatar string, ruleSet domain.RuleSet, ruleConfig domain.RoomRuleConfig) (*domain.Room, string, string, error)
	CreateSoloMatchForUserWithBotOptions(user *domain.User, nickname string, totalRounds int, avatar string, ruleSet domain.RuleSet, ruleConfig domain.RoomRuleConfig, botCount int, botDifficulty domain.BotDifficulty) (*domain.Room, string, string, error)
	JoinRoom(roomCode string, nickname string) (*domain.Room, string, string, error)
	JoinRoomWithAvatar(roomCode string, nickname string, avatar string) (*domain.Room, string, string, error)
	JoinRoomForUser(user *domain.User, roomCode string, nickname string, avatar string) (*domain.Room, string, string, error)
	JoinRoomForUserWithPassword(user *domain.User, roomCode string, nickname string, avatar string, password string) (*domain.Room, string, string, error)
	SelectSeatByToken(roomCode string, token string, targetSeatIndex int) (*domain.Room, error)
	SelectAvatarByToken(roomCode string, token string, avatar string) (*domain.Room, error)
	GetRoom(roomCode string) (*domain.Room, error)
	ListOnlineRooms(query string, ruleSetFilter domain.RuleSet) []service.OnlineRoomItem
	FindActiveRoom(userID string, fallbackRoomCode string, fallbackPlayerToken string) (*service.ActiveRoomInfo, bool)
	ListUserMatchHistory(userID string, limit int) service.UserMatchHistoryResponse
	GetMatchSummary(roomCode string) (domain.MatchSummary, error)
	GetRoundLog(roomCode string, roundIndex int) (service.RoundLog, error)
	StartMatchByToken(roomCode string, token string) (*domain.RoundState, error)
	StartNextRoundByToken(roomCode string, token string) (*domain.RoundState, error)
	LeaveRoomByToken(roomCode string, token string) (*domain.Room, error)
	DismissRoomByToken(roomCode string, token string) error
	TransferOwnerByToken(roomCode string, token string, targetSeatIndex int) (*domain.Room, error)
	FinishMatchEarlyByToken(roomCode string, token string) (domain.MatchSummary, error)
	SetSoloRoomPausedByToken(roomCode string, token string, paused bool) error
	AddBotToSeatByToken(roomCode string, token string, seatIndex int, difficulty domain.BotDifficulty) (*domain.Room, error)
	RemoveBotFromSeatByToken(roomCode string, token string, seatIndex int) (*domain.Room, error)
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
		var ruleCfg domain.RoomRuleConfig
		if req.RuleConfig != nil {
			ruleCfg = *req.RuleConfig
		}
		room, playerID, token, err := deps.RoomService.CreateRoomForUserWithConfig(authUser, req.Nickname, req.TotalRounds, req.Avatar, domain.RuleSet(req.RuleSet), ruleCfg, req.Password)
		if err != nil {
			status := http.StatusInternalServerError
			msg := err.Error()
			switch msg {
			case "invalid avatar", "avatar too large", "invalid ruleSet":
				status = http.StatusBadRequest
			case "invalid room password":
				status = http.StatusBadRequest
				msg = "房间密码最多 20 位"
			}
			c.JSON(status, gin.H{"error": msg})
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
		var ruleCfg domain.RoomRuleConfig
		if req.RuleConfig != nil {
			ruleCfg = *req.RuleConfig
		}
		room, playerID, token, err := deps.RoomService.CreateSoloMatchForUserWithBotOptions(
			authUser,
			req.Nickname,
			req.TotalRounds,
			req.Avatar,
			domain.RuleSet(req.RuleSet),
			ruleCfg,
			req.BotCount,
			domain.BotDifficulty(req.BotDifficulty),
		)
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
		room, playerID, token, err := deps.RoomService.JoinRoomForUserWithPassword(authUser, req.RoomCode, req.Nickname, req.Avatar, req.Password)
		if err != nil {
			switch err.Error() {
			case "room password required":
				c.JSON(http.StatusForbidden, gin.H{"error": "该房间已设密码，请输入房间密码", "code": "PASSWORD_REQUIRED"})
			case "invalid room password":
				c.JSON(http.StatusForbidden, gin.H{"error": "房间密码错误，请重新输入", "code": "INVALID_PASSWORD"})
			default:
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"room":        room,
			"playerId":    playerID,
			"playerToken": token,
		})
	})

	router.GET("/api/account/history", func(c *gin.Context) {
		authUser := resolveAuthenticatedUser(c, deps)
		if authUser == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录后查看历史战绩"})
			return
		}
		limit := 30
		if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
			if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
				limit = parsed
			}
		}
		c.JSON(http.StatusOK, deps.RoomService.ListUserMatchHistory(authUser.UserID, limit))
	})

	router.GET("/api/rooms/online", func(c *gin.Context) {
		query := strings.TrimSpace(c.Query("q"))
		ruleSet := domain.RuleSet(strings.TrimSpace(c.Query("ruleSet")))
		if ruleSet != "" && !domain.IsValidRuleSet(ruleSet) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ruleSet"})
			return
		}
		rooms := deps.RoomService.ListOnlineRooms(query, ruleSet)
		c.JSON(http.StatusOK, gin.H{"rooms": rooms})
	})

	router.GET("/api/rooms/active", func(c *gin.Context) {
		authUser := resolveAuthenticatedUser(c, deps)
		userID := ""
		if authUser != nil {
			userID = authUser.UserID
		}
		roomCode := strings.TrimSpace(c.Query("roomCode"))
		playerToken := strings.TrimSpace(c.GetHeader("X-Player-Token"))
		if playerToken == "" {
			playerToken = strings.TrimSpace(c.Query("playerToken"))
		}
		info, ok := deps.RoomService.FindActiveRoom(userID, roomCode, playerToken)
		if !ok {
			c.JSON(http.StatusOK, gin.H{"activeRoom": nil})
			return
		}
		c.JSON(http.StatusOK, gin.H{"activeRoom": info})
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

	router.POST("/api/rooms/:roomCode/pause", func(c *gin.Context) {
		token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		var req struct {
			Paused bool `json:"paused"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := deps.RoomService.SetSoloRoomPausedByToken(c.Param("roomCode"), token, req.Paused); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"paused": req.Paused})
	})

	router.POST("/api/rooms/:roomCode/bots", func(c *gin.Context) {
		token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		var req struct {
			SeatIndex  int    `json:"seatIndex"`
			Difficulty string `json:"difficulty"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		room, err := deps.RoomService.AddBotToSeatByToken(
			c.Param("roomCode"),
			token,
			req.SeatIndex,
			domain.BotDifficulty(req.Difficulty),
		)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, room)
	})

	router.DELETE("/api/rooms/:roomCode/bots/:seatIndex", func(c *gin.Context) {
		token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		seatIndex, err := strconv.Atoi(c.Param("seatIndex"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid seatIndex"})
			return
		}
		room, err := deps.RoomService.RemoveBotFromSeatByToken(c.Param("roomCode"), token, seatIndex)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, room)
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
