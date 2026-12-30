package http

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"maja/internal/domain"
	"maja/internal/service"
)

type authService interface {
	Register(input service.RegisterInput) (domain.User, string, error)
	Login(username string, password string) (domain.User, string, error)
	Logout(token string) error
	Authenticate(token string) (domain.User, bool)
	UpdateProfile(token string, nickname string, avatar string) (domain.User, error)
	ChangePassword(token string, oldPassword string, newPassword string, confirmPassword string) error
	GetLeaderboard(viewerUserID string, limit int) service.LeaderboardResponse
	CheckUsernameAvailability(username string) (bool, string)
}

type registerRequest struct {
	Username        string `json:"username"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirmPassword"`
	Nickname        string `json:"nickname"`
	Avatar          string `json:"avatar,omitempty"`
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type updateProfileRequest struct {
	Nickname string `json:"nickname,omitempty"`
	Avatar   string `json:"avatar,omitempty"`
}

type changePasswordRequest struct {
	OldPassword     string `json:"oldPassword"`
	NewPassword     string `json:"newPassword"`
	ConfirmPassword string `json:"confirmPassword"`
}

func extractAuthToken(c *gin.Context) string {
	if header := strings.TrimSpace(c.GetHeader("X-Auth-Token")); header != "" {
		return header
	}
	authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
	if strings.HasPrefix(authHeader, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	}
	return ""
}

func resolveAuthenticatedUser(c *gin.Context, deps *Dependencies) *domain.User {
	if deps == nil || deps.AuthService == nil {
		return nil
	}
	token := extractAuthToken(c)
	if token == "" {
		return nil
	}
	user, ok := deps.AuthService.Authenticate(token)
	if !ok {
		return nil
	}
	return &user
}

func mapAuthErrorMessage(err error) (int, string) {
	if err == nil {
		return http.StatusOK, ""
	}
	switch err.Error() {
	case "invalid username":
		return http.StatusBadRequest, "账号需为 3-20 位字母、数字或下划线"
	case "invalid nickname":
		return http.StatusBadRequest, "昵称需为 1-16 个字符"
	case "invalid password":
		return http.StatusBadRequest, "密码长度需为 6-64 位"
	case "passwords do not match":
		return http.StatusBadRequest, "两次输入的密码不一致"
	case "username already exists":
		return http.StatusConflict, "该账号已被注册"
	case "invalid avatar":
		return http.StatusBadRequest, "头像格式不支持，请上传 JPG/PNG/WebP 图片或选择内置头像"
	case "avatar too large":
		return http.StatusBadRequest, "头像图片过大，请控制在 200KB 以内"
	case "invalid credentials":
		return http.StatusUnauthorized, "账号或密码错误"
	case "account is banned":
		return http.StatusForbidden, "该账号已被封禁，请联系管理员"
	case "wrong old password":
		return http.StatusBadRequest, "原密码不正确"
	case "unauthorized":
		return http.StatusUnauthorized, "登录状态已失效，请重新登录"
	default:
		return http.StatusInternalServerError, err.Error()
	}
}

func registerAuthRoutes(router *gin.Engine, deps *Dependencies) {
	router.GET("/api/levels", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"tiers": domain.LevelTiers})
	})

	if deps == nil || deps.AuthService == nil {
		return
	}

	router.GET("/api/auth/check-username", func(c *gin.Context) {
		available, message := deps.AuthService.CheckUsernameAvailability(c.Query("username"))
		c.JSON(http.StatusOK, gin.H{
			"available": available,
			"message":   message,
		})
	})

	router.POST("/api/auth/register", func(c *gin.Context) {
		var req registerRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		user, token, err := deps.AuthService.Register(service.RegisterInput{
			Username:        req.Username,
			Password:        req.Password,
			ConfirmPassword: req.ConfirmPassword,
			Nickname:        req.Nickname,
			Avatar:          req.Avatar,
		})
		if err != nil {
			status, msg := mapAuthErrorMessage(err)
			c.JSON(status, gin.H{"error": msg})
			return
		}
		c.JSON(http.StatusCreated, gin.H{
			"user":      user,
			"authToken": token,
		})
	})

	router.POST("/api/auth/login", func(c *gin.Context) {
		var req loginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		user, token, err := deps.AuthService.Login(req.Username, req.Password)
		if err != nil {
			status, msg := mapAuthErrorMessage(err)
			c.JSON(status, gin.H{"error": msg})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"user":      user,
			"authToken": token,
		})
	})

	router.POST("/api/auth/logout", func(c *gin.Context) {
		token := extractAuthToken(c)
		if token != "" {
			_ = deps.AuthService.Logout(token)
		}
		c.Status(http.StatusNoContent)
	})

	router.GET("/api/auth/me", func(c *gin.Context) {
		user := resolveAuthenticatedUser(c, deps)
		if user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "登录状态已失效，请重新登录"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"user": user})
	})

	router.PUT("/api/account/profile", func(c *gin.Context) {
		token := extractAuthToken(c)
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
			return
		}
		var req updateProfileRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		user, err := deps.AuthService.UpdateProfile(token, req.Nickname, req.Avatar)
		if err != nil {
			status, msg := mapAuthErrorMessage(err)
			c.JSON(status, gin.H{"error": msg})
			return
		}
		c.JSON(http.StatusOK, gin.H{"user": user})
	})

	router.PUT("/api/account/password", func(c *gin.Context) {
		token := extractAuthToken(c)
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
			return
		}
		var req changePasswordRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := deps.AuthService.ChangePassword(token, req.OldPassword, req.NewPassword, req.ConfirmPassword); err != nil {
			status, msg := mapAuthErrorMessage(err)
			c.JSON(status, gin.H{"error": msg})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
}
