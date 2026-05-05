package domain

type RoundPhase string

const (
    RoundPhaseDealing    RoundPhase = "dealing"
    RoundPhaseActing     RoundPhase = "acting"
    RoundPhaseResponding RoundPhase = "responding"
    RoundPhaseSettling   RoundPhase = "settling"
    RoundPhaseFinished   RoundPhase = "finished"
)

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

func NewRound(roundIndex int, dealerSeatIndex int) *RoundState {
    return &RoundState{
        RoundIndex:           roundIndex,
        DealerSeatIndex:      dealerSeatIndex,
        CurrentTurnSeatIndex: dealerSeatIndex,
        Phase:                RoundPhaseDealing,
    }
}
