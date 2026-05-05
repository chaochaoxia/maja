package domain

type RoundPhase string

const (
    RoundPhaseDealing    RoundPhase = "dealing"
    RoundPhaseActing     RoundPhase = "acting"
    RoundPhaseResponding RoundPhase = "responding"
    RoundPhaseSettling   RoundPhase = "settling"
    RoundPhaseFinished   RoundPhase = "finished"
)

// RoundState 表示一小局的内存态运行状态。
type RoundState struct {
    RoundIndex           int
    DealerSeatIndex      int
    CurrentTurnSeatIndex int
    Phase                RoundPhase
    RemainingTileCount   int
    Wall                 []Tile
    Hands                [4]HandState
    LatestDraw           Tile
    LatestDiscard        Tile
    ReactionWindow       *ReactionWindow
    Result               *RoundResult
    Finished             bool
}

// NewRound 创建一局新的牌局状态，并默认停留在发牌阶段。
func NewRound(roundIndex int, dealerSeatIndex int) *RoundState {
    return &RoundState{
        RoundIndex:           roundIndex,
        DealerSeatIndex:      dealerSeatIndex,
        CurrentTurnSeatIndex: dealerSeatIndex,
        Phase:                RoundPhaseDealing,
    }
}
