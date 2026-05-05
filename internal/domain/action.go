package domain

type ActionType string

const (
    ActionDraw     ActionType = "draw"
    ActionDiscard  ActionType = "discard"
    ActionPong     ActionType = "pong"
    ActionMingKong ActionType = "ming_kong"
    ActionAnKong   ActionType = "an_kong"
    ActionBuKong   ActionType = "bu_kong"
    ActionHu       ActionType = "hu"
    ActionPass     ActionType = "pass"
)

type Action struct {
    Type            ActionType
    SeatIndex       int
    Tile            Tile
    TargetSeatIndex int
    Priority        int
}
