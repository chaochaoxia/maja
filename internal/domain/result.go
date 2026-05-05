package domain

// RoundResult 表示一小局结束后的结算结果。
type RoundResult struct {
    WinnerSeats []int
    WinType     string
    SourceSeat  int
    ScoreDeltas map[int]int
    IsLiuju     bool
}

// MatchSummary 表示整场结束后的汇总结果。
type MatchSummary struct {
    Rankings []PlayerRanking
}

// PlayerRanking 表示整场排名中的单个玩家条目。
type PlayerRanking struct {
    Rank             int
    Nickname         string
    Score            int
    HuCount          int
    DiscardLossCount int
    WinRounds        int
}
