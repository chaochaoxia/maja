package domain

type RoundResult struct {
    WinnerSeats []int
    WinType     string
    SourceSeat  int
    ScoreDeltas map[int]int
    IsLiuju     bool
}

type MatchSummary struct {
    Rankings []PlayerRanking
}

type PlayerRanking struct {
    Rank             int
    Nickname         string
    Score            int
    HuCount          int
    DiscardLossCount int
    WinRounds        int
}
