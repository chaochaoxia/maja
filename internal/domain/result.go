package domain

// RoundResult 表示一小局结束后的结算结果。
type RoundResult struct {
	// WinnerSeats 表示本局获胜座位索引列表。
	WinnerSeats []int
	// WinType 表示本局胡牌或结束的结果类型。
	WinType string
	// SourceSeat 表示触发本次结果的来源座位索引。
	SourceSeat int
	// ScoreDeltas 表示本局对各座位造成的最终总分变化。
	ScoreDeltas map[int]int
	// IsLiuju 表示本局是否以流局结束。
	IsLiuju bool
	// PaymentType 表示本次胡牌采用的支付关系类型。
	PaymentType string
	// BonusTile 表示本局实际采用的码牌。
	BonusTile Tile
	// BonusTiles 表示红中玩法抓到的全部码牌列表（8张）。
	BonusTiles []Tile
	// BonusHitTiles 表示抓到的码牌中命中中码规则（1/5/9/红中）的牌列表。
	BonusHitTiles []Tile
	// BonusTileSource 表示本局码牌的来源类型。
	BonusTileSource string
	// BaseScore 表示底分加码分后的单份基础分。
	BaseScore int
	// AppliedMultiplier 表示本局最终采用的最高倍数。
	AppliedMultiplier int
	// AppliedMultiplierReason 表示本局最终生效倍数的原因。
	AppliedMultiplierReason string
	// HuScoreDeltas 表示胡牌部分对各座位造成的分数变化。
	HuScoreDeltas map[int]int
	// GangScoreDeltas 表示杠分部分对各座位造成的分数变化。
	GangScoreDeltas map[int]int
	// FollowDealerScoreDeltas 表示跟张部分对各座位造成的分数变化。
	FollowDealerScoreDeltas map[int]int
	// ExpRewards 表示本局结算后向已登录玩家发放的经验与升级记录。
	ExpRewards []ExpReward `json:"expRewards,omitempty"`
}

// MatchSummary 表示整场结束后的汇总结果。
type MatchSummary struct {
	// Rankings 表示整场对局最终的玩家排名列表。
	Rankings []PlayerRanking `json:"rankings"`
	// EndedEarly 表示本场是否由房主在小局结算后提前解散结束。
	EndedEarly bool `json:"endedEarly,omitempty"`
	// CompletedRounds 表示本场实际已完成的小局数量。
	CompletedRounds int `json:"completedRounds,omitempty"`
	// TotalRounds 表示本场原定的总局数。
	TotalRounds int `json:"totalRounds,omitempty"`
}

// PlayerRanking 表示整场排名中的单个玩家条目。
type PlayerRanking struct {
	// Rank 表示该玩家在整场中的最终名次。
	Rank int `json:"rank"`
	// Nickname 表示该玩家的展示昵称。
	Nickname string `json:"nickname"`
	// Score 表示该玩家整场累计总分。
	Score int `json:"score"`
	// HuCount 表示该玩家整场累计胡牌次数。
	HuCount int `json:"huCount"`
	// DiscardLossCount 表示该玩家整场累计放炮次数。
	DiscardLossCount int `json:"discardLossCount"`
	// WinRounds 表示该玩家整场累计获胜局数。
	WinRounds int `json:"winRounds"`
	// ZimoCount 表示该玩家整场累计自摸次数。
	ZimoCount int `json:"zimoCount"`
	// BigHuCount 表示该玩家整场累计大胡次数。
	BigHuCount int `json:"bigHuCount"`
	// QiangGangWinCount 表示该玩家整场累计抢补杠胡牌次数。
	QiangGangWinCount int `json:"qiangGangWinCount"`
	// HuScore 表示该玩家整场累计胡牌分。
	HuScore int `json:"huScore"`
	// GangScore 表示该玩家整场累计杠分。
	GangScore int `json:"gangScore"`
	// FollowDealerScore 表示该玩家整场累计跟张分。
	FollowDealerScore int `json:"followDealerScore"`
}
