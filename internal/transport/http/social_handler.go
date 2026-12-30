package http

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"maja/internal/domain"
)

type socialService interface {
	SearchUser(viewerID string, query string) (*domain.FriendProfile, error)
	SendFriendRequest(fromUserID string, targetUserID string) (bool, error)
	RespondFriendRequest(userID string, fromUserID string, accept bool) error
	RemoveFriend(userID string, friendID string) error
	ListFriends(userID string) ([]domain.FriendProfile, []domain.FriendRequestItem)
	GetRelation(viewerID string, targetID string) string
	SendDirectMessage(senderID string, receiverID string, msgType string, content string, audioURL string, audioDurationMs int) (domain.DirectMessage, error)
	ListDirectMessages(userID string, friendID string, limit int) ([]domain.DirectMessage, error)
	SendRoomInvite(senderID string, receiverID string, roomCode string) (domain.DirectMessage, domain.RoomInvitePayload, error)
}

func registerSocialRoutes(router *gin.Engine, deps *Dependencies) {
	if deps == nil || deps.SocialService == nil {
		return
	}

	router.GET("/api/friends", func(c *gin.Context) {
		user := resolveAuthenticatedUser(c, deps)
		if user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "仅登录账号可使用好友系统"})
			return
		}
		friends, requests := deps.SocialService.ListFriends(user.UserID)
		c.JSON(http.StatusOK, gin.H{
			"friends":  friends,
			"requests": requests,
		})
	})

	router.GET("/api/friends/search", func(c *gin.Context) {
		user := resolveAuthenticatedUser(c, deps)
		if user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "仅登录账号可搜索好友"})
			return
		}
		profile, err := deps.SocialService.SearchUser(user.UserID, c.Query("q"))
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"user": profile})
	})

	router.GET("/api/friends/relation/:userId", func(c *gin.Context) {
		user := resolveAuthenticatedUser(c, deps)
		if user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		targetID := strings.TrimSpace(c.Param("userId"))
		rel := deps.SocialService.GetRelation(user.UserID, targetID)
		c.JSON(http.StatusOK, gin.H{"relation": rel})
	})

	router.POST("/api/friends/requests", func(c *gin.Context) {
		user := resolveAuthenticatedUser(c, deps)
		if user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "仅登录账号可添加好友"})
			return
		}
		var req struct {
			TargetUserID string `json:"targetUserId"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		autoAccepted, err := deps.SocialService.SendFriendRequest(user.UserID, strings.TrimSpace(req.TargetUserID))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"autoAccepted": autoAccepted})
	})

	router.POST("/api/friends/requests/respond", func(c *gin.Context) {
		user := resolveAuthenticatedUser(c, deps)
		if user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "仅登录账号可处理好友申请"})
			return
		}
		var req struct {
			FromUserID string `json:"fromUserId"`
			Accept     bool   `json:"accept"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := deps.SocialService.RespondFriendRequest(user.UserID, strings.TrimSpace(req.FromUserID), req.Accept); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"accepted": req.Accept})
	})

	router.DELETE("/api/friends/:userId", func(c *gin.Context) {
		user := resolveAuthenticatedUser(c, deps)
		if user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		if err := deps.SocialService.RemoveFriend(user.UserID, strings.TrimSpace(c.Param("userId"))); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.Status(http.StatusNoContent)
	})

	router.GET("/api/dm/:friendUserId", func(c *gin.Context) {
		user := resolveAuthenticatedUser(c, deps)
		if user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "仅登录账号可查看私聊"})
			return
		}
		limit := 60
		if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
			if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
				limit = parsed
			}
		}
		messages, err := deps.SocialService.ListDirectMessages(user.UserID, strings.TrimSpace(c.Param("friendUserId")), limit)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"messages": messages})
	})

	router.POST("/api/dm/:friendUserId", func(c *gin.Context) {
		user := resolveAuthenticatedUser(c, deps)
		if user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "仅登录账号可发送私聊"})
			return
		}
		var req struct {
			MsgType         string `json:"msgType"`
			Content         string `json:"content"`
			AudioURL        string `json:"audioUrl"`
			AudioDurationMs int    `json:"audioDurationMs"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		msg, err := deps.SocialService.SendDirectMessage(
			user.UserID,
			strings.TrimSpace(c.Param("friendUserId")),
			strings.TrimSpace(req.MsgType),
			req.Content,
			req.AudioURL,
			req.AudioDurationMs,
		)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"message": msg})
	})

	router.POST("/api/rooms/:roomCode/invite", func(c *gin.Context) {
		user := resolveAuthenticatedUser(c, deps)
		if user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "仅登录账号可邀请好友"})
			return
		}
		var req struct {
			TargetUserID string `json:"targetUserId"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		msg, invite, err := deps.SocialService.SendRoomInvite(
			user.UserID,
			strings.TrimSpace(req.TargetUserID),
			c.Param("roomCode"),
		)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"message": msg,
			"invite":  invite,
		})
	})
}
