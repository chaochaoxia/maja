package domain

// ReactionWindow 表示一张弃牌或补杠声明之后的统一响应窗口。
type ReactionWindow struct {
    WindowID               string
    SourceSeatIndex        int
    Tile                   Tile
    CandidateActionsBySeat map[int][]ActionType
    ResponsesBySeat        map[int]ActionType
    Resolved               bool
}
