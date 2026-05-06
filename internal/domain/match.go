package domain

// MatchState 表示整场对局的累计状态。
type MatchState struct {
	// RoomCode 表示该整场对局所属的房间编码。
	RoomCode string
	// TotalRounds 表示整场预定要进行的总局数。
	TotalRounds int
	// CurrentRoundIndex 表示当前进行到的局序号。
	CurrentRoundIndex int
	// DealerSeatIndex 表示当前局的庄家座位索引。
	DealerSeatIndex int
	// Scores 表示四个座位当前累计分数。
	Scores [4]int
	// WinRounds 表示四个座位累计获胜的局数。
	WinRounds [4]int
	// HuCount 表示四个座位累计胡牌次数。
	HuCount [4]int
	// DiscardLossCount 表示四个座位累计放炮次数。
	DiscardLossCount [4]int
	// Finished 表示整场对局是否已经结束。
	Finished bool
}
