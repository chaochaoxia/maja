package domain

type MatchState struct {
    RoomCode          string
    TotalRounds       int
    CurrentRoundIndex int
    DealerSeatIndex   int
    Scores            [4]int
    WinRounds         [4]int
    HuCount           [4]int
    DiscardLossCount  [4]int
    Finished          bool
}
