package ws

import "maja/internal/domain"

const (
	EventRoomSnapshot   = "room.snapshot"
	EventMatchStarted   = "room.match_started"
	EventMatchSummary   = "match.summary"
	EventTableSnapshot  = "table.snapshot"
	EventActionRejected = "action.rejected"
	EventPlayerAction   = "player.action"
	EventPlayerTrustee  = "player.trustee"
	EventPlayerChat     = "player.chat"
	EventTableChat      = "table.chat"
	EventPlayerProp     = "player.prop"
	EventTableProp      = "table.prop"
	EventTableEffect    = "table.effect"
	EventRoomDismissed  = "room.dismissed"
	EventContinueVote   = "room.continue_vote"
)

// TimeoutAction 表示当前阶段超时后服务端会自动执行的动作类型。
type TimeoutAction string

const (
	// TimeoutActionNone 表示当前牌桌快照不包含生效中的超时动作。
	TimeoutActionNone TimeoutAction = ""
	// TimeoutActionAutoPass 表示响应阶段超时后会自动补 pass。
	TimeoutActionAutoPass TimeoutAction = "auto_pass"
	// TimeoutActionAutoDiscard 表示出牌阶段超时后会自动弃牌。
	TimeoutActionAutoDiscard TimeoutAction = "auto_discard"
)

// Event 表示服务端与客户端之间的统一消息外壳。
type Event struct {
	// Type 表示当前消息的事件类型。
	Type string `json:"type"`
	// Data 表示当前事件携带的具体负载数据。
	Data any `json:"data"`
}

// PlayerAction 表示客户端主动提交的玩家动作。
type PlayerAction struct {
	// Action 表示客户端要提交的动作类型。
	Action string `json:"action"`
	// Tile 表示该动作携带的目标牌张编码。
	Tile string `json:"tile,omitempty"`
	// ReactionWindowID 表示该动作对应的响应窗口标识。
	ReactionWindowID string `json:"reactionWindowId,omitempty"`
}

// TableAction 表示牌桌当前对客户端开放的一个可执行动作。
type TableAction struct {
	// Type 表示动作类型编码。
	Type string `json:"type"`
	// Label 表示前端可直接展示的动作文案。
	Label string `json:"label"`
	// Tile 表示该动作绑定的目标牌张编码。
	Tile string `json:"tile,omitempty"`
	// ReactionWindowID 表示该动作绑定的响应窗口标识。
	ReactionWindowID string `json:"reactionWindowId,omitempty"`
}

// TablePlayerSnapshot 表示牌桌上单个玩家的展示快照。
type TablePlayerSnapshot struct {
	// SeatIndex 表示该玩家所在的物理座位索引。
	SeatIndex int `json:"seatIndex"`
	// Nickname 表示该玩家的展示昵称。
	Nickname string `json:"nickname"`
	// Avatar 表示该玩家选择的抽象头像标识或自定义 Base64 头像。
	Avatar string `json:"avatar,omitempty"`
	// Level 表示已登录玩家的等级（游客为 0）。
	Level int `json:"level,omitempty"`
	// Title 表示已登录玩家的等级称号（游客为空）。
	Title string `json:"title,omitempty"`
	// Badges 表示已登录玩家精选成就徽章（供牌桌资料卡展示）。
	Badges []domain.SeatBadge `json:"badges,omitempty"`
	// BadgeCount 表示已登录玩家已点亮徽章总数。
	BadgeCount int `json:"badgeCount,omitempty"`
	// Owner 表示该玩家是否为当前房间房主。
	Owner bool `json:"owner,omitempty"`
	// Score 表示该玩家当前整场累计总分。
	Score int `json:"score"`
	// Online 表示该玩家当前是否在线。
	Online bool `json:"online"`
	// Trustee 表示该玩家当前是否处于智能托管状态。
	Trustee bool `json:"trustee,omitempty"`
	// Melds 表示该玩家当前已经公开的副露真实牌面。
	Melds [][]string `json:"melds"`
	// IsCurrentTurn 表示当前是否轮到该玩家行动。
	IsCurrentTurn bool `json:"isCurrentTurn,omitempty"`
}

// TableDiscardSnapshot 表示牌桌中央四个方向的弃牌展示。
type TableDiscardSnapshot struct {
	// Top 表示上方玩家的弃牌序列。
	Top []string `json:"top"`
	// Left 表示左侧玩家的弃牌序列。
	Left []string `json:"left"`
	// Right 表示右侧玩家的弃牌序列。
	Right []string `json:"right"`
	// Bottom 表示当前玩家自己的弃牌序列。
	Bottom []string `json:"bottom"`
}

// TableScoreDelta 表示单个玩家在本局结算中的分数变化。
type TableScoreDelta struct {
	// Nickname 表示玩家昵称。
	Nickname string `json:"nickname"`
	// Delta 表示该玩家本局分数变化。
	Delta int `json:"delta"`
}

// TableTotalScore 表示单个玩家当前整场累计总分。
type TableTotalScore struct {
	// Nickname 表示玩家昵称。
	Nickname string `json:"nickname"`
	// Score 表示当前整场累计总分。
	Score int `json:"score"`
}

// TableSettlementHand 表示结算时一家的横排牌序。
type TableSettlementHand struct {
	// SeatLabel 表示相对当前玩家的座位，本家、下家、对家或上家。
	SeatLabel string `json:"seatLabel"`
	// Nickname 表示该座位玩家的昵称。
	Nickname string `json:"nickname"`
	// Delta 表示该玩家本局分数变化。
	Delta int `json:"delta"`
	// Melds 表示已经亮出的碰杠。
	Melds [][]string `json:"melds"`
	// Concealed 表示仍留在手里的牌，胡牌张已从中抽出。
	Concealed []string `json:"concealed"`
	// WinningTile 表示该家胡到的那张牌。
	WinningTile string `json:"winningTile,omitempty"`
	// Winner 表示该家是否为本局胡牌的一家。
	Winner bool `json:"winner,omitempty"`
}

// TableRoundResult 表示牌桌上可直接展示的本局结算弹窗数据。
type TableRoundResult struct {
	// Title 表示结算弹窗标题。
	Title string `json:"title"`
	// WinnerLine 表示本局赢家与胡牌方式文案。
	WinnerLine string `json:"winnerLine"`
	// BonusTile 表示本局翻码展示牌。
	BonusTile string `json:"bonusTile,omitempty"`
	// BonusTiles 表示红中玩法抓到的全部 8 张码牌。
	BonusTiles []string `json:"bonusTiles,omitempty"`
	// BonusHitTiles 表示抓到的码牌中命中中码规则的牌。
	BonusHitTiles []string `json:"bonusHitTiles,omitempty"`
	// BonusTileSource 表示码牌来源（wall、fresh_deck 等）。
	BonusTileSource string `json:"bonusTileSource,omitempty"`
	// PatternLabel 表示本局采用的主牌型文案。
	PatternLabel string `json:"patternLabel,omitempty"`
	// MultiplierLabel 表示本局采用的最终倍数文案。
	MultiplierLabel string `json:"multiplierLabel,omitempty"`
	// Deltas 表示本局各玩家分数变化。
	Deltas []TableScoreDelta `json:"deltas"`
	// GangScores 表示本局各玩家的杠分。
	GangScores []TableScoreDelta `json:"gangScores,omitempty"`
	// HuScores 表示本局各玩家的胡牌分。
	HuScores []TableScoreDelta `json:"huScores,omitempty"`
	// RoundScores 表示本局胡分与杠分相加后的得分。
	RoundScores []TableScoreDelta `json:"roundScores,omitempty"`
	// TotalScores 表示结算后各玩家当前整场累计总分。
	TotalScores []TableTotalScore `json:"totalScores"`
	// Hands 表示按本家、下家、对家、上家排列的四家牌序。
	Hands []TableSettlementHand `json:"hands,omitempty"`
	// ExpRewards 表示本局登录玩家获得的经验与升级结果。
	ExpRewards []domain.ExpReward `json:"expRewards,omitempty"`
}

// TableWait 表示听牌提示中的一张可胡牌。
type TableWait struct {
	// Tile 表示可胡的牌。
	Tile string `json:"tile"`
	// Multiplier 表示胡这张牌时的牌型倍数。
	Multiplier int `json:"multiplier"`
	// Reason 表示对应的牌型文案。
	Reason string `json:"reason,omitempty"`
	// Remaining 表示这种牌还没亮出来的张数。
	Remaining int `json:"remaining"`
}

// TableSnapshot 表示按当前连接玩家视角生成的完整牌桌快照。
type TableSnapshot struct {
	// RoomCode 表示该快照所属的房间编码。
	RoomCode string `json:"roomCode"`
	// JoinCode 表示玩家看到和输入的 6 位房号。
	JoinCode string `json:"joinCode,omitempty"`
	// RuleSet 表示当前房间的玩法模式（classic 或 hongzhong）。
	RuleSet domain.RuleSet `json:"ruleSet,omitempty"`
	// WildcardTile 表示当前玩法的百变牌文案（红中模式为 "中"）。
	WildcardTile string `json:"wildcardTile,omitempty"`
	// RoundIndex 表示当前快照对应的小局序号。
	RoundIndex int `json:"roundIndex"`
	// TotalRounds 表示整场预设的总局数。
	TotalRounds int `json:"totalRounds"`
	// RemainingTiles 表示当前牌墙剩余可摸牌数量。
	RemainingTiles int `json:"remainingTiles"`
	// Phase 表示当前小局所处阶段。
	Phase domain.RoundPhase `json:"phase"`
	// PhaseText 表示前端可直接展示的当前阶段文案。
	PhaseText string `json:"phaseText"`
	// CurrentEvent 表示前端可直接展示的当前事件文案。
	CurrentEvent string `json:"currentEvent"`
	// Opponents 表示当前玩家视角下的对手列表。
	Opponents []TablePlayerSnapshot `json:"opponents"`
	// SelfPlayer 表示当前玩家自己的桌边信息。
	SelfPlayer TablePlayerSnapshot `json:"selfPlayer"`
	// SelfMelds 表示当前玩家自己的副露真实牌面。
	SelfMelds [][]string `json:"selfMelds"`
	// HandTiles 表示当前玩家自己的手牌文案序列。
	HandTiles []string `json:"handTiles"`
	// LatestDraw 表示当前玩家最近一次摸到的牌文案。
	LatestDraw string `json:"latestDraw,omitempty"`
	// SelfActions 表示当前玩家此刻可执行的动作列表。
	SelfActions []TableAction `json:"selfActions"`
	// Waits 表示当前玩家听牌时可胡的牌及倍数。
	Waits []TableWait `json:"waits,omitempty"`
	// DiscardWaits 表示出牌阶段打出对应手牌后可进入听牌的映射（键为展示牌面如 "5万"）。
	DiscardWaits map[string][]TableWait `json:"discardWaits,omitempty"`
	// CenterDiscards 表示中央牌桌四个方向的弃牌展示。
	CenterDiscards TableDiscardSnapshot `json:"centerDiscards"`
	// Countdown 表示当前阶段剩余倒计时秒数。
	Countdown int `json:"countdown"`
	// DeadlineAt 表示当前阶段自动动作的绝对截止时间。
	DeadlineAt string `json:"deadlineAt,omitempty"`
	// TimeoutSeconds 表示当前阶段固定的超时时长秒数。
	TimeoutSeconds int `json:"timeoutSeconds,omitempty"`
	// TimeoutAction 表示超时后服务端会自动执行的动作类型。
	TimeoutAction TimeoutAction `json:"timeoutAction,omitempty"`
	// RoundResult 表示当前小局已进入结算阶段时的弹窗数据。
	RoundResult *TableRoundResult `json:"roundResult,omitempty"`
}

// MatchSummarySnapshot 表示整场结束后的汇总广播负载。
type MatchSummarySnapshot struct {
	// RoomCode 表示该汇总所属的房间编码。
	RoomCode string `json:"roomCode"`
	// Summary 表示整场结束后的排行榜与统计汇总。
	Summary domain.MatchSummary `json:"summary"`
}

// ActionRejected 表示服务端对无效动作的结构化拒绝信息。
type ActionRejected struct {
	// Reason 表示面向客户端的拒绝原因编码。
	Reason string `json:"reason"`
	// Message 表示面向客户端展示的拒绝提示语。
	Message string `json:"message"`
}

// PlayerChat 表示客户端主动发送的牌桌快捷语录或自定义聊天文字。
type PlayerChat struct {
	// Text 表示玩家发送的文本内容。
	Text string `json:"text"`
	// Quick 表示该消息是否来自快捷语录。
	Quick bool `json:"quick,omitempty"`
	// AudioURL 表示玩家发送的短语音相对路径（仅登录账号可用）。
	AudioURL string `json:"audioUrl,omitempty"`
	// AudioDurationMs 表示短语音时长（毫秒）。
	AudioDurationMs int `json:"audioDurationMs,omitempty"`
}

// PlayerTrusteeRequest 表示客户端切换智能托管状态的请求。
type PlayerTrusteeRequest struct {
	// Enabled 表示是否开启智能托管。
	Enabled bool `json:"enabled"`
}

// PlayerPropRequest 表示客户端向指定对手扔出的互动道具请求。
type PlayerPropRequest struct {
	// TargetSeat 表示目标对手的物理座位索引。
	TargetSeat int `json:"targetSeat"`
	// Prop 表示道具标识（flower / cheers / clock / slipper）。
	Prop string `json:"prop"`
}

// TablePropEvent 表示服务端广播给全桌的互动道具飞行事件。
type TablePropEvent struct {
	ID         string `json:"id"`
	RoomCode   string `json:"roomCode"`
	FromSeat   int    `json:"fromSeat"`
	FromName   string `json:"fromName"`
	TargetSeat int    `json:"targetSeat"`
	TargetName string `json:"targetName"`
	Prop       string `json:"prop"`
	SentAt     string `json:"sentAt"`
}

// TableChatMessage 表示服务端广播给房间全员的聊天消息。
type TableChatMessage struct {
	// ID 表示消息唯一标识。
	ID string `json:"id"`
	// RoomCode 表示所属房间编码。
	RoomCode string `json:"roomCode"`
	// SeatIndex 表示发送者所在物理座位索引。
	SeatIndex int `json:"seatIndex"`
	// Nickname 表示发送者昵称。
	Nickname string `json:"nickname"`
	// Text 表示已裁剪清洗后的消息内容。
	Text string `json:"text"`
	// Quick 表示是否来自快捷语录。
	Quick bool `json:"quick,omitempty"`
	// AudioURL 表示短语音播放路径（非空时客户端展示声波气泡并可播放）。
	AudioURL string `json:"audioUrl,omitempty"`
	// AudioDurationMs 表示短语音时长（毫秒）。
	AudioDurationMs int `json:"audioDurationMs,omitempty"`
	// SentAt 表示消息发送时间（RFC3339）。
	SentAt string `json:"sentAt"`
}
