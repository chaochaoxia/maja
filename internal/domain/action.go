package domain

// ActionType 表示玩家在牌局中可提交的动作类型。
type ActionType string

const (
	// ActionDraw 表示摸牌动作。
	ActionDraw ActionType = "draw"
	// ActionDiscard 表示出牌动作。
	ActionDiscard ActionType = "discard"
	// ActionPong 表示碰牌动作。
	ActionPong ActionType = "pong"
	// ActionMingKong 表示明杠动作。
	ActionMingKong ActionType = "ming_kong"
	// ActionAnKong 表示暗杠动作。
	ActionAnKong ActionType = "an_kong"
	// ActionBuKong 表示补杠动作。
	ActionBuKong ActionType = "bu_kong"
	// ActionHu 表示胡牌动作。
	ActionHu ActionType = "hu"
	// ActionPass 表示放弃当前响应窗口中的可选动作。
	ActionPass ActionType = "pass"
)

// Action 表示一次带上下文的玩家动作。
type Action struct {
	// Type 表示这次提交的动作类型。
	Type ActionType
	// SeatIndex 表示发起该动作的座位索引。
	SeatIndex int
	// Tile 表示该动作关联的牌张。
	Tile Tile
	// TargetSeatIndex 表示该动作直接指向的目标座位索引。
	TargetSeatIndex int
	// Priority 表示该动作在冲突结算中的优先级。
	Priority int
}
