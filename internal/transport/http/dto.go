package http

import "maja/internal/domain"

import "github.com/gin-gonic/gin"

// Dependencies 聚合 HTTP 层需要的服务依赖。
type Dependencies struct {
	// RoomService 表示 HTTP 层依赖的房间业务服务。
	RoomService roomService
	// AuthService 表示 HTTP 层依赖的用户认证与等级服务。
	AuthService authService
	// SocialService 表示好友系统、私聊与实时邀房服务。
	SocialService socialService
	// RoomSocketHandler 表示房间 WebSocket 连接入口处理函数。
	RoomSocketHandler gin.HandlerFunc
	// UserSocketHandler 表示用户级全局推送 WebSocket 连接入口处理函数。
	UserSocketHandler gin.HandlerFunc
	// WSStats 表示可选的 WebSocket 连接统计提供方。
	WSStats wsStatsProvider
}

// createRoomRequest 表示建房接口的请求体。
type createRoomRequest struct {
	// Nickname 表示发起建房玩家的展示昵称。
	Nickname string `json:"nickname"`
	// TotalRounds 表示新房间整场预设的总局数。
	TotalRounds int `json:"totalRounds"`
	// Avatar 表示玩家选择的抽象头像标识（留空时由服务端随机分配）。
	Avatar string `json:"avatar,omitempty"`
	// RuleSet 表示玩法规则集（classic 或 hongzhong，留空默认 classic）。
	RuleSet string `json:"ruleSet,omitempty"`
	// RuleConfig 表示房主建房时的自定义规则微调参数。
	RuleConfig *domain.RoomRuleConfig `json:"ruleConfig,omitempty"`
	// Password 表示可选的房间加入密码（留空为公开房）。
	Password string `json:"password,omitempty"`
	// BotCount 表示单人模式填充的人机数量（0 / 1 / 3）。
	BotCount int `json:"botCount,omitempty"`
	// BotDifficulty 表示单人模式人机难度（easy / normal / hard）。
	BotDifficulty string `json:"botDifficulty,omitempty"`
}

// joinRoomRequest 表示入房接口的请求体。
type joinRoomRequest struct {
	// RoomCode 表示目标房间的房间编码。
	RoomCode string `json:"roomCode"`
	// Nickname 表示入房玩家的展示昵称。
	Nickname string `json:"nickname"`
	// Avatar 表示入房玩家选择的抽象头像标识（留空时由服务端随机分配）。
	Avatar string `json:"avatar,omitempty"`
	// Password 表示加入密码房时提交的密码。
	Password string `json:"password,omitempty"`
}

// selectSeatRequest 表示候场阶段切换座位的请求体。
type selectSeatRequest struct {
	SeatIndex int `json:"seatIndex"`
}

// selectAvatarRequest 表示候场阶段切换头像的请求体。
type selectAvatarRequest struct {
	Avatar string `json:"avatar"`
}

// transferOwnerRequest 表示房主转让请求体。
type transferOwnerRequest struct {
	TargetSeatIndex int `json:"targetSeatIndex"`
}

// proposeContinueRequest 表示整场结束后房主发起续局的请求体。
type proposeContinueRequest struct {
	AddedRounds int `json:"addedRounds"`
}

// respondContinueRequest 表示局内玩家确认或拒绝续局的请求体。
type respondContinueRequest struct {
	VoteID   string `json:"voteId"`
	Decision string `json:"decision"`
}
