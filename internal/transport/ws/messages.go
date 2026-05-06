package ws

import "maja/internal/domain"

const (
	EventRoomSnapshot   = "room.snapshot"
	EventMatchStarted   = "room.match_started"
	EventMatchSummary   = "match.summary"
	EventTableSnapshot  = "table.snapshot"
	EventActionRejected = "action.rejected"
	EventPlayerAction   = "player.action"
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

// TableSnapshot 表示牌桌当前最小可广播快照。
type TableSnapshot struct {
	// RoomCode 表示该快照所属的房间编码。
	RoomCode string `json:"roomCode"`
	// RoundIndex 表示当前快照对应的小局序号。
	RoundIndex int `json:"roundIndex"`
	// TotalRounds 表示整场预设的总局数。
	TotalRounds int `json:"totalRounds"`
	// RemainingTiles 表示当前牌墙剩余可摸牌数量。
	RemainingTiles int `json:"remainingTiles"`
	// Phase 表示当前小局所处阶段。
	Phase domain.RoundPhase `json:"phase"`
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
