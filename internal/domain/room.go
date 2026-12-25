package domain

import "time"

type RoomStatus string

const (
	RoomStatusWaiting  RoomStatus = "waiting"
	RoomStatusPlaying  RoomStatus = "playing"
	RoomStatusFinished RoomStatus = "finished"
	RoomStatusClosed   RoomStatus = "closed"
)

// RuleSet 表示房间的麻将玩法模式。
type RuleSet string

const (
	// RuleSetClassic 表示默认 136 张私人麻将玩法。
	RuleSetClassic RuleSet = "classic"
	// RuleSetHongzhong 表示 112 张红中百变牌（仅自摸、扎8码）玩法。
	RuleSetHongzhong RuleSet = "hongzhong"
)

// NormalizeRuleSet 将空玩法值规整为默认经典玩法。
func NormalizeRuleSet(ruleSet RuleSet) RuleSet {
	if ruleSet == "" {
		return RuleSetClassic
	}
	return ruleSet
}

// IsValidRuleSet 校验玩法编码是否受支持（空值表示默认经典玩法）。
func IsValidRuleSet(ruleSet RuleSet) bool {
	switch ruleSet {
	case "", RuleSetClassic, RuleSetHongzhong:
		return true
	default:
		return false
	}
}

// RoomRuleConfig 表示房主建房时可选的规则微调参数（零值表示沿用玩法默认规则）。
type RoomRuleConfig struct {
	// ActingTimeoutSeconds 表示出牌限时（秒），支持 15 / 30 / 60，默认 30。
	ActingTimeoutSeconds int `json:"actingTimeoutSeconds,omitempty"`
	// MaxMultiplier 表示经典东风玩法的最大封顶倍数（0 表示不封顶，支持 0 / 8 / 16）。
	MaxMultiplier int `json:"maxMultiplier,omitempty"`
	// DisableFollowDealer 表示经典东风玩法是否关闭「首轮跟张」扣分（默认 false 即开启）。
	DisableFollowDealer bool `json:"disableFollowDealer,omitempty"`
	// ClassicBirdCount 表示经典东风玩法是否改为扎鸟抓多码（0 表示沿用翻 1 码，支持 0 / 4 / 6 / 8）。
	ClassicBirdCount int `json:"classicBirdCount,omitempty"`
	// HongzhongBirdCount 表示红中百变玩法的扎鸟码数（支持 4 / 6 / 8，默认 8）。
	HongzhongBirdCount int `json:"hongzhongBirdCount,omitempty"`
	// DisableNoWildcardDouble 表示红中百变玩法是否关闭「无红中翻倍」（默认 false 即开启）。
	DisableNoWildcardDouble bool `json:"disableNoWildcardDouble,omitempty"`
}

// NormalizeRuleConfig 校验并规整建房自定义规则微调参数，非法或空值回落到默认值。
func NormalizeRuleConfig(cfg RoomRuleConfig) RoomRuleConfig {
	out := cfg
	switch out.ActingTimeoutSeconds {
	case 15, 30, 60:
	default:
		out.ActingTimeoutSeconds = 0
	}
	switch out.MaxMultiplier {
	case 0, 8, 16:
	default:
		out.MaxMultiplier = 0
	}
	switch out.ClassicBirdCount {
	case 0, 4, 6, 8:
	default:
		out.ClassicBirdCount = 0
	}
	switch out.HongzhongBirdCount {
	case 4, 6, 8:
	default:
		out.HongzhongBirdCount = 0
	}
	return out
}

var ValidAvatarIDs = []string{
	"avatar-1",
	"avatar-2",
	"avatar-3",
	"avatar-4",
	"avatar-5",
	"avatar-6",
	"avatar-7",
	"avatar-8",
}

func IsValidAvatarID(avatar string) bool {
	for _, id := range ValidAvatarIDs {
		if id == avatar {
			return true
		}
	}
	return false
}

// BotDifficulty 表示单人模式人机对手的 AI 难度档位。
type BotDifficulty string

const (
	BotDifficultyEasy   BotDifficulty = "easy"
	BotDifficultyNormal BotDifficulty = "normal"
	BotDifficultyHard   BotDifficulty = "hard"
)

// NormalizeBotDifficulty 将未指定或非法的人机难度规范化为默认普通档位。
func NormalizeBotDifficulty(d BotDifficulty) BotDifficulty {
	switch d {
	case BotDifficultyEasy, BotDifficultyHard:
		return d
	default:
		return BotDifficultyNormal
	}
}

// Seat 表示房间中的一个座位状态。
type Seat struct {
	// SeatIndex 表示该座位在房间内的固定位置索引。
	SeatIndex int `json:"seatIndex"`
	// PlayerID 表示当前占用该座位的玩家标识。
	PlayerID string `json:"playerId"`
	// UserID 表示已登录玩家对应的账号 ID（游客为空）。
	UserID string `json:"userId,omitempty"`
	// Nickname 表示当前座位玩家的展示昵称。
	Nickname string `json:"nickname"`
	// Avatar 表示当前座位玩家选择的内置头像标识或自定义 Base64 头像。
	Avatar string `json:"avatar,omitempty"`
	// Level 表示已登录玩家的等级（LV.1–LV.10，游客为 0）。
	Level int `json:"level,omitempty"`
	// Title 表示已登录玩家的等级称号（游客为空）。
	Title string `json:"title,omitempty"`
	// Badges 表示已登录玩家最高阶的精选成就徽章（供牌桌资料卡展示）。
	Badges []SeatBadge `json:"badges,omitempty"`
	// BadgeCount 表示已登录玩家已点亮的成就徽章总数。
	BadgeCount int `json:"badgeCount,omitempty"`
	// Online 表示当前座位玩家是否在线。
	Online bool `json:"online"`
	// IsBot 表示当前座位是否为单人模式填充的 AI 机器人。
	IsBot bool `json:"isBot,omitempty"`
	// Trustee 表示当前座位玩家是否开启了智能托管。
	Trustee bool `json:"trustee,omitempty"`
	// Owner 表示当前座位玩家是否为房主。
	Owner bool `json:"owner"`
}

// Room 表示房间的对外可见基础信息。
type Room struct {
	// ID 表示房间在存储层中的唯一标识。
	ID string `json:"id"`
	// RoomCode 表示房间在服务内部使用的房间编码。
	RoomCode string `json:"roomCode"`
	// JoinCode 表示玩家加入房间时使用的 6 位房号。
	JoinCode string `json:"joinCode,omitempty"`
	// Solo 表示这间房按单人满座计分（纯内存运行，不落库不计榜）。
	Solo bool `json:"solo,omitempty"`
	// Paused 表示单人房当前处于暂停状态（暂停人机行动与出牌倒计时）。
	Paused bool `json:"paused,omitempty"`
	// BotDifficulty 表示单人模式人机对手的难度档位。
	BotDifficulty BotDifficulty `json:"botDifficulty,omitempty"`
	// RuleSet 表示这间房采用的玩法类型（classic 或 hongzhong）。
	RuleSet RuleSet `json:"ruleSet,omitempty"`
	// RuleConfig 表示房主建房时的自定义规则微调参数。
	RuleConfig RoomRuleConfig `json:"ruleConfig,omitempty"`
	// OwnerPlayerID 表示当前房主的玩家标识。
	OwnerPlayerID string `json:"ownerPlayerId"`
	// TotalRounds 表示整场预定要进行的总局数。
	TotalRounds int `json:"totalRounds"`
	// CurrentRound 表示当前进行到的小局序号。
	CurrentRound int `json:"currentRound"`
	// Status 表示房间当前所处的生命周期状态。
	Status RoomStatus `json:"status"`
	// HasPassword 表示该房间是否设置了加入密码（不暴露明文或哈希）。
	HasPassword bool `json:"hasPassword,omitempty"`
	// PasswordHash 表示房间加入密码的 bcrypt 哈希（不序列化到前端）。
	PasswordHash string `json:"-"`
	// CreatedAt 表示房间创建时间，用于超时解散。
	CreatedAt time.Time `json:"-"`
	// LastActiveAt 表示房间最近一次有玩家操作的时间，用于单人房空闲自动回收。
	LastActiveAt time.Time `json:"-"`
	// OwnerOfflineAt 表示单人房真人房主离线的时间，用于断线超时回收。
	OwnerOfflineAt time.Time `json:"-"`
	// Seats 表示房间内四个固定座位的占用情况。
	Seats [4]Seat `json:"seats"`
}

// ContinueVoteStatus 表示整场结束后续局投票的状态。
type ContinueVoteStatus string

const (
	ContinueVotePending  ContinueVoteStatus = "pending"
	ContinueVoteApproved ContinueVoteStatus = "approved"
	ContinueVoteRejected ContinueVoteStatus = "rejected"
	ContinueVoteExpired  ContinueVoteStatus = "expired"
)

// ContinueVote 表示整场结束后房主发起的续局全员确认状态。
type ContinueVote struct {
	// VoteID 表示本次续局提案的唯一标识。
	VoteID string `json:"voteId"`
	// RoomCode 表示所属房间编码。
	RoomCode string `json:"roomCode"`
	// ProposerSeat 表示发起续局的房主座位索引。
	ProposerSeat int `json:"proposerSeat"`
	// ProposerName 表示发起续局的房主昵称。
	ProposerName string `json:"proposerName"`
	// AddedRounds 表示本次拟续打的小局数（4 / 8 / 16）。
	AddedRounds int `json:"addedRounds"`
	// Status 表示当前投票状态（pending / approved / rejected / expired）。
	Status ContinueVoteStatus `json:"status"`
	// RequiredSeats 表示需要确认续局的全部已入座玩家座位索引。
	RequiredSeats []int `json:"requiredSeats"`
	// Decisions 表示各座位已提交的表态（"agree" 或 "reject"）。
	Decisions map[int]string `json:"decisions"`
	// RejectedByName 表示拒绝或离场导致续局取消的玩家昵称。
	RejectedByName string `json:"rejectedByName,omitempty"`
	// ExpiresAt 表示本次投票自动失效的截止时间（RFC3339）。
	ExpiresAt string `json:"expiresAt,omitempty"`
}
