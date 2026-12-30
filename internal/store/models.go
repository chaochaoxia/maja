package store

import (
	"time"

	"gorm.io/gorm"
)

// RoomModel 表示房间基础信息的持久化模型。
type RoomModel struct {
	// ID 表示房间记录的主键标识。
	ID uint `gorm:"primaryKey;comment:主键"`
	// RoomCode 表示房间在服务内部使用的房间编码。
	RoomCode string `gorm:"type:varchar(32);uniqueIndex;comment:内部房间编码"`
	// JoinCode 表示玩家加入房间时使用的 6 位房号。
	JoinCode *string `gorm:"type:varchar(6);uniqueIndex;comment:6位加入房号"`
	// OwnerPlayerID 表示当前房主的玩家标识。
	OwnerPlayerID string `gorm:"type:varchar(64);comment:房主玩家标识"`
	// TotalRounds 表示整场预设的总局数。
	TotalRounds int `gorm:"comment:预定总局数"`
	// CurrentRound 表示当前已推进到的小局序号。
	CurrentRound int `gorm:"comment:当前小局序号"`
	// Status 表示房间当前持久化的生命周期状态。
	Status string `gorm:"type:varchar(32);comment:房间状态：waiting、playing、finished、closed"`
	// Solo 表示这间房按单人满座计分。
	Solo bool `gorm:"comment:是否按单人满座计分"`
	// RuleSet 表示这间房采用的玩法类型（classic、hongzhong）。
	RuleSet string `gorm:"type:varchar(32);comment:玩法类型：classic、hongzhong"`
	// RuleConfigJSON 表示建房自定义规则微调快照。
	RuleConfigJSON []byte `gorm:"comment:自定义规则微调快照"`
	// PasswordHash 表示房间加入密码的 bcrypt 哈希（空字符串表示公开房）。
	PasswordHash string `gorm:"type:varchar(128);comment:房间密码哈希（空表示公开房）"`
	// SeatsJSON 表示房间座位快照的序列化内容。
	SeatsJSON []byte `gorm:"comment:座位快照"`
	// CreatedAt 表示该房间记录的创建时间。
	CreatedAt time.Time `gorm:"comment:创建时间"`
	// UpdatedAt 表示该房间记录的最近更新时间。
	UpdatedAt time.Time `gorm:"comment:更新时间"`
	// DeletedAt 表示该房间记录的软删除时间。
	DeletedAt gorm.DeletedAt `gorm:"index;comment:软删除时间"`
}

// RoomRuntimeModel 表示进行中房间运行态快照的持久化模型。
type RoomRuntimeModel struct {
	// ID 表示运行态记录的主键标识。
	ID uint `gorm:"primaryKey;comment:主键"`
	// RoomCode 表示该运行态所属的房间编码。
	RoomCode string `gorm:"type:varchar(32);uniqueIndex;comment:内部房间编码"`
	// RoundJSON 表示当前活跃小局状态的序列化内容。
	RoundJSON []byte `gorm:"comment:当前小局完整状态"`
	// TimeoutDeadlineAt 表示当前超时动作的绝对截止时间。
	TimeoutDeadlineAt *time.Time `gorm:"comment:超时截止时间"`
	// TimeoutSeconds 表示当前超时窗口的固定时长秒数。
	TimeoutSeconds int `gorm:"comment:超时秒数"`
	// TimeoutAction 表示当前超时到点后将自动执行的动作。
	TimeoutAction string `gorm:"type:varchar(32);comment:超时后自动执行的动作"`
	// TimeoutVersion 表示当前超时计划的版本号。
	TimeoutVersion int64 `gorm:"comment:超时计划版本号"`
	// CreatedAt 表示该运行态记录的创建时间。
	CreatedAt time.Time `gorm:"comment:创建时间"`
	// UpdatedAt 表示该运行态记录的最近更新时间。
	UpdatedAt time.Time `gorm:"comment:更新时间"`
	// DeletedAt 表示该运行态记录的软删除时间。
	DeletedAt gorm.DeletedAt `gorm:"index;comment:软删除时间"`
}

// SessionModel 表示玩家会话映射的持久化模型。
type SessionModel struct {
	// ID 表示会话记录的主键标识。
	ID uint `gorm:"primaryKey;comment:主键"`
	// Token 表示客户端持有的重连凭证。
	Token string `gorm:"type:varchar(128);uniqueIndex;comment:重连凭证"`
	// PlayerID 表示该 token 对应的玩家标识。
	PlayerID string `gorm:"type:varchar(64);index;comment:玩家标识"`
	// CreatedAt 表示该会话记录的创建时间。
	CreatedAt time.Time `gorm:"comment:创建时间"`
	// UpdatedAt 表示该会话记录的最近更新时间。
	UpdatedAt time.Time `gorm:"comment:更新时间"`
}

// RoundResultModel 表示单局结果的持久化模型。
type RoundResultModel struct {
	// ID 表示单局结果记录的主键标识。
	ID uint `gorm:"primaryKey;comment:主键"`
	// RoomCode 表示该结果所属的房间编码。
	RoomCode string `gorm:"type:varchar(32);index;comment:内部房间编码"`
	// RoundIndex 表示该结果对应的小局序号。
	RoundIndex int `gorm:"comment:小局序号"`
	// ResultJSON 表示序列化后的单局结算结果内容。
	ResultJSON []byte `gorm:"comment:结算结果"`
	// CreatedAt 表示该单局结果记录的创建时间。
	CreatedAt time.Time `gorm:"comment:创建时间"`
}

// MatchSummaryModel 表示整场总结的持久化模型。
type MatchSummaryModel struct {
	// ID 表示整场总结记录的主键标识。
	ID uint `gorm:"primaryKey;comment:主键"`
	// RoomCode 表示该总结所属的房间编码。
	RoomCode string `gorm:"type:varchar(32);index;comment:内部房间编码"`
	// SummaryJSON 表示序列化后的整场总结内容。
	SummaryJSON []byte `gorm:"comment:整场汇总"`
	// CreatedAt 表示该整场总结记录的创建时间。
	CreatedAt time.Time `gorm:"comment:创建时间"`
}

// RoundOpeningModel 表示一小局发牌结束后的开局快照。
type RoundOpeningModel struct {
	// ID 表示开局快照的主键标识。
	ID uint `gorm:"primaryKey;comment:主键"`
	// RoomCode 表示该快照所属的房间编码。
	RoomCode string `gorm:"type:varchar(32);uniqueIndex:idx_round_opening,priority:1;comment:内部房间编码"`
	// RoundIndex 表示该快照对应的小局序号。
	RoundIndex int `gorm:"uniqueIndex:idx_round_opening,priority:2;comment:小局序号"`
	// SnapshotJSON 表示发牌结束后的完整小局状态。
	SnapshotJSON []byte `gorm:"comment:发牌结束后的完整牌局"`
	// SeatsJSON 表示开局时各座位的玩家标识和昵称。
	SeatsJSON []byte `gorm:"comment:开局时的座位和昵称"`
	// CreatedAt 表示该快照的写入时间。
	CreatedAt time.Time `gorm:"comment:创建时间"`
}

// RoundActionLogModel 表示一小局中的一条操作日志。
type RoundActionLogModel struct {
	// ID 表示操作日志的主键标识。
	ID uint `gorm:"primaryKey;comment:主键"`
	// RoomCode 表示该日志所属的房间编码。
	RoomCode string `gorm:"type:varchar(32);uniqueIndex:idx_round_action,priority:1;index:idx_round_action_lookup,priority:1;comment:内部房间编码"`
	// RoundIndex 表示该日志对应的小局序号。
	RoundIndex int `gorm:"uniqueIndex:idx_round_action,priority:2;index:idx_round_action_lookup,priority:2;comment:小局序号"`
	// Seq 表示该日志在本小局中的顺序号。
	Seq int `gorm:"uniqueIndex:idx_round_action,priority:3;comment:本小局内的顺序号"`
	// SeatIndex 表示发起动作的座位。系统事件没有座位时为 -1。
	SeatIndex int `gorm:"comment:座位序号，系统事件为-1"`
	// PlayerID 表示发起动作的玩家标识。
	PlayerID string `gorm:"type:varchar(64);comment:玩家标识"`
	// Nickname 表示动作发生时该玩家的昵称。
	Nickname string `gorm:"type:varchar(64);comment:当时的昵称"`
	// Source 表示动作来源：player、timeout 或 system。
	Source string `gorm:"type:varchar(16);comment:来源：player玩家、timeout超时、system系统"`
	// Action 表示动作类型。
	Action string `gorm:"type:varchar(32);comment:动作类型"`
	// Tile 表示动作涉及的牌。
	Tile string `gorm:"type:varchar(8);comment:相关的牌"`
	// ReactionWindowID 表示响应动作对应的窗口标识。
	ReactionWindowID string `gorm:"type:varchar(64);comment:响应窗口标识"`
	// Accepted 表示该动作是否被接受。
	Accepted bool `gorm:"comment:是否接受"`
	// RejectReason 表示动作被拒绝时的原因。
	RejectReason string `gorm:"type:varchar(255);comment:拒绝原因"`
	// Detail 表示结算等系统事件的补充说明。
	Detail string `gorm:"type:varchar(64);comment:补充说明"`
	// CreatedAt 表示该日志的写入时间。
	CreatedAt time.Time `gorm:"comment:创建时间"`
}

// UserModel 表示注册登录用户的持久化模型。
type UserModel struct {
	// ID 表示用户记录的主键标识。
	ID uint `gorm:"primaryKey;comment:主键"`
	// UserID 表示对外使用的唯一用户标识。
	UserID string `gorm:"type:varchar(64);uniqueIndex;comment:用户唯一标识"`
	// Username 表示登录账号（唯一）。
	Username string `gorm:"type:varchar(32);uniqueIndex;comment:登录账号"`
	// FriendCode 表示 6 位唯一好友号（用于搜索与添加好友）。
	FriendCode string `gorm:"type:varchar(12);index;comment:6位唯一好友号"`
	// PasswordHash 表示 bcrypt 加密后的密码哈希。
	PasswordHash string `gorm:"type:varchar(128);comment:密码哈希"`
	// Nickname 表示玩家自定义昵称。
	Nickname string `gorm:"type:varchar(32);comment:玩家昵称"`
	// Avatar 表示内置头像 ID 或自定义 Base64 Data URL。
	Avatar string `gorm:"type:mediumtext;comment:头像（内置ID或Base64）"`
	// Role 表示账号角色（player 或 admin）。
	Role string `gorm:"type:varchar(16);default:'player';comment:账号角色：player普通玩家、admin管理员"`
	// Banned 表示账号是否已被管理员封禁。
	Banned bool `gorm:"default:false;comment:是否被封禁"`
	// Exp 表示累计经验值。
	Exp int `gorm:"comment:累计经验值"`
	// RoundsPlayed 表示累计完成的小局数。
	RoundsPlayed int `gorm:"comment:累计完成小局数"`
	// HuWins 表示累计胡牌次数。
	HuWins int `gorm:"comment:累计胡牌次数"`
	// ZimoWins 表示累计自摸胡牌次数。
	ZimoWins int `gorm:"comment:累计自摸胡牌次数"`
	// DianpaoCount 表示累计点炮次数（点炮慈善家榜单统计）。
	DianpaoCount int `gorm:"comment:累计点炮次数"`
	// HongzhongHeldTotal 表示累计持有/打出红中张数（红中批发王榜单统计）。
	HongzhongHeldTotal int `gorm:"comment:累计持有红中张数"`
	// DrawRounds 表示累计参与流局次数（流局大师榜单统计）。
	DrawRounds int `gorm:"comment:累计参与流局次数"`
	// AchievementsJSON 表示已解锁传说成就的时间戳 JSON 映射。
	AchievementsJSON []byte `gorm:"comment:已解锁传说成就JSON"`
	// CreatedAt 表示注册时间。
	CreatedAt time.Time `gorm:"comment:创建时间"`
	// UpdatedAt 表示更新时间。
	UpdatedAt time.Time `gorm:"comment:更新时间"`
}

// AuthSessionModel 表示登录用户的长期认证会话模型。
type AuthSessionModel struct {
	// ID 表示主键标识。
	ID uint `gorm:"primaryKey;comment:主键"`
	// Token 表示认证 token。
	Token string `gorm:"type:varchar(128);uniqueIndex;comment:登录凭证"`
	// UserID 表示归属用户标识。
	UserID string `gorm:"type:varchar(64);index;comment:用户唯一标识"`
	// ExpiresAt 表示过期时间。
	ExpiresAt time.Time `gorm:"comment:过期时间"`
	// CreatedAt 表示创建时间。
	CreatedAt time.Time `gorm:"comment:创建时间"`
	// UpdatedAt 表示更新时间。
	UpdatedAt time.Time `gorm:"comment:更新时间"`
}

// FriendshipModel 表示好友关系与申请记录（以 requester -> addressee 存储）。
type FriendshipModel struct {
	ID          uint      `gorm:"primaryKey;comment:主键"`
	RequesterID string    `gorm:"type:varchar(64);uniqueIndex:idx_friendship_pair,priority:1;index;comment:申请人用户ID"`
	AddresseeID string    `gorm:"type:varchar(64);uniqueIndex:idx_friendship_pair,priority:2;index;comment:接收人用户ID"`
	Status      string    `gorm:"type:varchar(16);index;comment:状态：pending待确认、accepted已是好友"`
	CreatedAt   time.Time `gorm:"comment:创建时间"`
	UpdatedAt   time.Time `gorm:"comment:更新时间"`
}

// DirectMessageModel 表示好友私聊消息记录（文字、短语音、房间邀请卡片）。
type DirectMessageModel struct {
	ID              uint       `gorm:"primaryKey;comment:主键"`
	SenderID        string     `gorm:"type:varchar(64);index:idx_dm_pair,priority:1;index;comment:发送者用户ID"`
	ReceiverID      string     `gorm:"type:varchar(64);index:idx_dm_pair,priority:2;index;comment:接收者用户ID"`
	MsgType         string     `gorm:"type:varchar(16);comment:类型：text、voice、room_invite"`
	Content         string     `gorm:"type:varchar(500);comment:文本内容"`
	AudioURL        string     `gorm:"type:varchar(255);comment:短语音路径"`
	AudioDurationMs int        `gorm:"comment:短语音时长毫秒"`
	RoomCode        string     `gorm:"type:varchar(32);comment:邀请房间编码"`
	JoinCode        string     `gorm:"type:varchar(12);comment:邀请房间6位房号"`
	RuleSet         string     `gorm:"type:varchar(32);comment:邀请房间玩法"`
	TotalRounds     int        `gorm:"comment:邀请房间总局数"`
	ReadAt          *time.Time `gorm:"comment:已读时间"`
	CreatedAt       time.Time  `gorm:"index;comment:创建时间"`
}
