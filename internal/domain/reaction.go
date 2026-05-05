package domain

type ReactionWindow struct {
    WindowID               string
    SourceSeatIndex        int
    Tile                   Tile
    CandidateActionsBySeat map[int][]ActionType
    ResponsesBySeat        map[int]ActionType
    Resolved               bool
}
