package http

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"maja/internal/domain"
	"maja/internal/service"
)

type wsStatsProvider interface {
	ConnectionStats() (int, int)
}

type adminRoomService interface {
	GetAdminOverview(wsConnections int, wsActiveRooms int, startedAt time.Time) service.AdminOverview
	AdminListRooms(statusFilter string, query string) []service.AdminRoomItem
	AdminDismissRoom(roomCode string) error
	AdminFinishMatchEarly(roomCode string) (domain.MatchSummary, error)
	AdminTransferOwner(roomCode string, targetSeatIndex int) (*domain.Room, error)
	AdminClearRoomPassword(roomCode string) (*domain.Room, error)
	AdminSweepExpiredRooms() int
	AdminListReplays(query string) []service.AdminReplayRoundInfo
	BuildRoundReplay(roomCode string, roundIndex int) (service.AdminRoundReplay, error)
}

type adminAuthService interface {
	ListUsersForAdmin(query string) ([]domain.User, int)
	AdminUpdateUser(userID string, input service.AdminUpdateUserInput) (domain.User, error)
	AdminResetPassword(userID string, newPassword string) error
	AdminKickUser(userID string) (int, error)
}

var serverStartedAt = time.Now()

func requireAdminMiddleware(deps *Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := resolveAuthenticatedUser(c, deps)
		if user == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "请先登录管理员账号"})
			return
		}
		if domain.NormalizeUserRole(user.Role) != domain.UserRoleAdmin {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "需要管理员权限"})
			return
		}
		c.Set("adminUser", *user)
		c.Next()
	}
}

func registerAdminRoutes(router *gin.Engine, deps *Dependencies) {
	if deps == nil || deps.AuthService == nil || deps.RoomService == nil {
		return
	}
	adminRooms, okRooms := deps.RoomService.(adminRoomService)
	adminAuth, okAuth := deps.AuthService.(adminAuthService)
	if !okRooms || !okAuth {
		return
	}

	group := router.Group("/api/admin")
	group.Use(requireAdminMiddleware(deps))

	group.GET("/overview", func(c *gin.Context) {
		wsConns, wsRooms := 0, 0
		if deps.WSStats != nil {
			wsConns, wsRooms = deps.WSStats.ConnectionStats()
		}
		overview := adminRooms.GetAdminOverview(wsConns, wsRooms, serverStartedAt)
		c.JSON(http.StatusOK, gin.H{"overview": overview})
	})

	group.GET("/rooms", func(c *gin.Context) {
		status := strings.TrimSpace(c.Query("status"))
		q := strings.TrimSpace(c.Query("q"))
		page, _ := strconv.Atoi(c.Query("page"))
		pageSize, _ := strconv.Atoi(c.Query("pageSize"))
		all := adminRooms.AdminListRooms(status, q)
		if page > 0 || pageSize > 0 {
			paged := service.PaginateAdminRooms(all, page, pageSize)
			c.JSON(http.StatusOK, paged)
			return
		}
		c.JSON(http.StatusOK, gin.H{"rooms": all, "total": len(all), "page": 1, "pageSize": len(all)})
	})

	group.POST("/rooms/sweep", func(c *gin.Context) {
		cleaned := adminRooms.AdminSweepExpiredRooms()
		c.JSON(http.StatusOK, gin.H{"cleaned": cleaned})
	})

	group.POST("/rooms/:roomCode/dismiss", func(c *gin.Context) {
		if err := adminRooms.AdminDismissRoom(c.Param("roomCode")); err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	group.POST("/rooms/:roomCode/finish", func(c *gin.Context) {
		summary, err := adminRooms.AdminFinishMatchEarly(c.Param("roomCode"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"summary": summary})
	})

	group.POST("/rooms/:roomCode/transfer-owner", func(c *gin.Context) {
		var req struct {
			TargetSeatIndex int `json:"targetSeatIndex"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		room, err := adminRooms.AdminTransferOwner(c.Param("roomCode"), req.TargetSeatIndex)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"room": room})
	})

	group.POST("/rooms/:roomCode/clear-password", func(c *gin.Context) {
		room, err := adminRooms.AdminClearRoomPassword(c.Param("roomCode"))
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"room": room})
	})

	group.GET("/users", func(c *gin.Context) {
		q := strings.TrimSpace(c.Query("q"))
		users, todayNew := adminAuth.ListUsersForAdmin(q)
		c.JSON(http.StatusOK, gin.H{"users": users, "todayNew": todayNew})
	})

	group.PATCH("/users/:userID", func(c *gin.Context) {
		var req struct {
			Nickname    *string `json:"nickname"`
			ResetAvatar bool    `json:"resetAvatar"`
			Exp         *int    `json:"exp"`
			Role        *string `json:"role"`
			Banned      *bool   `json:"banned"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		targetID := c.Param("userID")
		if currentAdmin, ok := c.Get("adminUser"); ok {
			if self, okSelf := currentAdmin.(domain.User); okSelf && self.UserID == targetID {
				if req.Banned != nil && *req.Banned {
					c.JSON(http.StatusBadRequest, gin.H{"error": "不能封禁当前登录的管理员账号"})
					return
				}
				if req.Role != nil && strings.ToLower(strings.TrimSpace(*req.Role)) != domain.UserRoleAdmin {
					c.JSON(http.StatusBadRequest, gin.H{"error": "不能取消当前登录账号的管理员权限"})
					return
				}
			}
		}
		updated, err := adminAuth.AdminUpdateUser(targetID, service.AdminUpdateUserInput{
			Nickname:    req.Nickname,
			ResetAvatar: req.ResetAvatar,
			Exp:         req.Exp,
			Role:        req.Role,
			Banned:      req.Banned,
		})
		if err != nil {
			status, msg := mapAuthErrorMessage(err)
			if err.Error() == "user not found" {
				status, msg = http.StatusNotFound, "用户不存在"
			} else if err.Error() == "invalid exp" {
				status, msg = http.StatusBadRequest, "经验值不能为负数"
			} else if err.Error() == "invalid role" {
				status, msg = http.StatusBadRequest, "无效的角色类型"
			}
			c.JSON(status, gin.H{"error": msg})
			return
		}
		c.JSON(http.StatusOK, gin.H{"user": updated})
	})

	group.POST("/users/:userID/reset-password", func(c *gin.Context) {
		var req struct {
			NewPassword string `json:"newPassword"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := adminAuth.AdminResetPassword(c.Param("userID"), req.NewPassword); err != nil {
			status, msg := mapAuthErrorMessage(err)
			if err.Error() == "user not found" {
				status, msg = http.StatusNotFound, "用户不存在"
			}
			c.JSON(status, gin.H{"error": msg})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	group.POST("/users/:userID/kick", func(c *gin.Context) {
		removed, err := adminAuth.AdminKickUser(c.Param("userID"))
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"revokedSessions": removed})
	})

	group.GET("/replays", func(c *gin.Context) {
		q := strings.TrimSpace(c.Query("q"))
		page, _ := strconv.Atoi(c.Query("page"))
		pageSize, _ := strconv.Atoi(c.Query("pageSize"))
		all := adminRooms.AdminListReplays(q)
		if page > 0 || pageSize > 0 {
			paged := service.PaginateAdminReplays(all, page, pageSize)
			c.JSON(http.StatusOK, paged)
			return
		}
		c.JSON(http.StatusOK, gin.H{"replays": all, "total": len(all), "page": 1, "pageSize": len(all)})
	})

	group.GET("/replays/:roomCode/:roundIndex", func(c *gin.Context) {
		roundIndex, err := strconv.Atoi(c.Param("roundIndex"))
		if err != nil || roundIndex <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效的小局序号"})
			return
		}
		replay, err := adminRooms.BuildRoundReplay(c.Param("roomCode"), roundIndex)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "未找到该小局录像记录"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"replay": replay})
	})
}
