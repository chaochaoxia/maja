package http

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// registerLeaderboardRoutes 注册大厅熟人趣味排行榜接口。
func registerLeaderboardRoutes(router *gin.Engine, deps *Dependencies) {
	router.GET("/api/leaderboard", func(c *gin.Context) {
		if deps == nil || deps.AuthService == nil {
			c.JSON(http.StatusOK, gin.H{"boards": []any{}})
			return
		}
		limit := 20
		if raw := c.Query("limit"); raw != "" {
			if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
				limit = parsed
			}
		}
		viewerID := ""
		if user := resolveAuthenticatedUser(c, deps); user != nil {
			viewerID = user.UserID
		}
		c.JSON(http.StatusOK, deps.AuthService.GetLeaderboard(viewerID, limit))
	})
}
