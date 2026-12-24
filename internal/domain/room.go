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
	// Online 表示当前座位玩家是否在线。
	Online bool `json:"online"`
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
	// Solo 表示这间房按单人满座计分。
	Solo bool `json:"solo,omitempty"`
	// RuleSet 表示这间房采用的玩法类型（classic 或 hongzhong）。
	RuleSet RuleSet `json:"ruleSet,omitempty"`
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
