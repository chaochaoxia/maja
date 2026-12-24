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
	// RuleSet 表示当前小局采用的玩法规则集。
	RuleSet RuleSet
	// RuleConfig 表示当前小局生效的自定义规则微调参数。
	RuleConfig RoomRuleConfig
	// RoundIndex 表示当前是一整场中的第几小局。
	RoundIndex int
	// DealerSeatIndex 表示当前小局庄家的座位索引。
	DealerSeatIndex int
	// CurrentTurnSeatIndex 表示当前轮到行动的座位索引。
	CurrentTurnSeatIndex int
	// ActiveSeatIndices 表示当前这一小局实际参与的活跃座位索引列表。
	ActiveSeatIndices []int
	// Phase 表示当前小局所处的阶段。
	Phase RoundPhase
	// RemainingTileCount 表示牌墙中剩余可摸牌的数量。
	RemainingTileCount int
	// Wall 表示当前小局剩余的牌墙顺序。
	Wall []Tile
	// Hands 表示四个座位当前的小局手牌状态。
	Hands [4]HandState
	// LatestDraw 表示当前小局最近一次摸到的牌。
	LatestDraw Tile
	// LatestDiscard 表示当前小局最近一次打出的牌。
	LatestDiscard Tile
	// ReactionWindow 表示当前是否存在等待结算的响应窗口。
	ReactionWindow *ReactionWindow
	// Result 表示当前小局已经生成的结算结果。
	Result *RoundResult
	// PendingGangScoreDeltas 表示当前小局已累计但尚未折叠进结算结果的杠分变化。
	PendingGangScoreDeltas map[int]int
	// PendingFollowDealerScoreDeltas 表示当前小局已累计但尚未折叠进结算结果的跟张分变化。
	PendingFollowDealerScoreDeltas map[int]int
	// FollowDealerActive 表示当前小局是否仍在跟踪首轮跟张判定。
	FollowDealerActive bool
	// FollowDealerPendingAward 表示三家已完成跟张，等待本轮响应安全结束后再结算分数。
	FollowDealerPendingAward bool
	// FollowDealerTile 表示当前首轮跟张判定所跟随的目标牌张。
	FollowDealerTile Tile
	// FollowDealerDealerSeat 表示当前跟张判定对应的庄家座位索引。
	FollowDealerDealerSeat int
	// FollowDealerNextSeat 表示下一位需要参与跟张判定的座位索引。
	FollowDealerNextSeat int
	// FollowDealerMatchedCount 表示当前已成功完成跟张判定的闲家数量。
	FollowDealerMatchedCount int
	// GangContextActive 表示当前小局是否处于杠后牌权上下文中。
	GangContextActive bool
	// GangContextSeat 表示当前杠后牌权所属的座位索引。
	GangContextSeat int
	// GangContextDiscarded 表示当前杠后补摸牌是否已经进入杠后弃牌后的响应阶段。
	GangContextDiscarded bool
	// ActingPromptPassed 表示当前出牌位玩家在本回合已点击「过」，放弃本回合的自摸胡/暗杠/补杠提示并转为正常出牌。
	ActingPromptPassed bool
	// ExpGranted 表示当前小局的登录玩家经验是否已发放（幂等防重）。
	ExpGranted bool
	// Finished 表示当前小局是否已经彻底结束。
	Finished bool
}

// NewRound 创建一局新的牌局状态，并默认停留在发牌阶段。
func NewRound(roundIndex int, dealerSeatIndex int) *RoundState {
	return &RoundState{
		RuleSet:                        RuleSetClassic,
		RoundIndex:                     roundIndex,
		DealerSeatIndex:                dealerSeatIndex,
		CurrentTurnSeatIndex:           dealerSeatIndex,
		ActiveSeatIndices:              []int{0, 1, 2, 3},
		Phase:                          RoundPhaseDealing,
		PendingGangScoreDeltas:         map[int]int{},
		PendingFollowDealerScoreDeltas: map[int]int{},
	}
}

// EffectiveRuleSet 返回当前小局实际生效的玩法规则集。
func (r *RoundState) EffectiveRuleSet() RuleSet {
	if r == nil {
		return RuleSetClassic
	}
	return NormalizeRuleSet(r.RuleSet)
}

// IsHongzhong 返回当前小局是否为红中百变牌玩法。
func (r *RoundState) IsHongzhong() bool {
	return r.EffectiveRuleSet() == RuleSetHongzhong
}

// EffectiveActingTimeoutSeconds 返回当前小局生效的出牌超时秒数（默认 30 秒）。
func (r *RoundState) EffectiveActingTimeoutSeconds() int {
	if r == nil {
		return 30
	}
	switch r.RuleConfig.ActingTimeoutSeconds {
	case 15, 30, 60:
		return r.RuleConfig.ActingTimeoutSeconds
	default:
		return 30
	}
}

// EffectiveHongzhongBirdCount 返回当前小局生效的红中扎鸟码数（默认 8 码）。
func (r *RoundState) EffectiveHongzhongBirdCount() int {
	if r == nil {
		return 8
	}
	switch r.RuleConfig.HongzhongBirdCount {
	case 4, 6, 8:
		return r.RuleConfig.HongzhongBirdCount
	default:
		return 8
	}
}

// GetActiveSeatIndices 返回当前小局生效中的活跃座位列表副本。
func (r *RoundState) GetActiveSeatIndices() []int {
	if r == nil {
		return nil
	}
	if len(r.ActiveSeatIndices) == 0 {
		return []int{0, 1, 2, 3}
	}
	return append([]int(nil), r.ActiveSeatIndices...)
}

// SetActiveSeatIndices 使用给定座位列表覆盖当前小局的活跃座位配置。
func (r *RoundState) SetActiveSeatIndices(seatIndices []int) {
	if r == nil {
		return
	}
	r.ActiveSeatIndices = append([]int(nil), seatIndices...)
}

// ActiveSeatCount 返回当前小局活跃座位数量。
func (r *RoundState) ActiveSeatCount() int {
	return len(r.GetActiveSeatIndices())
}
