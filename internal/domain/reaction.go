package domain

// ReactionWindow 表示一张弃牌或补杠声明之后的统一响应窗口。
type ReactionWindow struct {
	// WindowID 表示当前响应窗口的唯一标识。
	WindowID string
	// SourceSeatIndex 表示触发本次响应窗口的源座位索引。
	SourceSeatIndex int
	// Tile 表示本次响应围绕的目标牌张。
	Tile Tile
	// CandidateActionsBySeat 表示每个座位当前可提交的响应动作列表。
	CandidateActionsBySeat map[int][]ActionType
	// ResponsesBySeat 表示每个座位已经提交的最终响应动作。
	ResponsesBySeat map[int]ActionType
	// Resolved 表示当前响应窗口是否已经完成结算。
	Resolved bool
}
