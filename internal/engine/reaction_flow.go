package engine

import (
	"fmt"
	"maja/internal/domain"
	"maja/internal/rules"
)

// ApplyDiscard 处理当前行动位的出牌，并在需要时创建响应窗口。
func (e *Engine) ApplyDiscard(round *domain.RoundState, seatIndex int, tile domain.Tile) error {
	if round.Phase != domain.RoundPhaseActing {
		return fmt.Errorf("invalid phase")
	}
	if round.CurrentTurnSeatIndex != seatIndex {
		return fmt.Errorf("not your turn")
	}

	concealed := round.Hands[seatIndex].ConcealedTiles
	remaining := make([]domain.Tile, 0, len(concealed))
	removed := false
	for _, candidate := range concealed {
		if !removed && candidate == tile {
			removed = true
			continue
		}
		remaining = append(remaining, candidate)
	}
	if !removed {
		return fmt.Errorf("illegal action")
	}
	round.Hands[seatIndex].ConcealedTiles = remaining
	round.Hands[seatIndex].DiscardedTiles = append(round.Hands[seatIndex].DiscardedTiles, tile)
	round.ActingPromptPassed = false

	if round.GangContextActive && round.GangContextSeat == seatIndex {
		round.GangContextDiscarded = true
	} else {
		clearGangContext(round)
	}

	// 记录当前最新弃牌，供后续响应和界面同步使用。
	round.LatestDiscard = tile
	if !round.IsHongzhong() {
		recordFollowDealerDiscard(round, seatIndex, tile)
	}

	window := &domain.ReactionWindow{
		WindowID:               "rw-1",
		SourceSeatIndex:        seatIndex,
		Tile:                   tile,
		CandidateActionsBySeat: map[int][]domain.ActionType{},
		ResponsesBySeat:        map[int]domain.ActionType{},
	}

	for _, otherSeat := range otherActiveSeats(round, seatIndex) {
		if !round.IsHongzhong() && CanHu(round.Hands[otherSeat], tile, false) {
			window.CandidateActionsBySeat[otherSeat] = append(window.CandidateActionsBySeat[otherSeat], domain.ActionHu)
		}
		if round.IsHongzhong() && tile == HongzhongTile {
			continue
		}
		if rules.CanPong(round.Hands[otherSeat], tile) {
			window.CandidateActionsBySeat[otherSeat] = append(window.CandidateActionsBySeat[otherSeat], domain.ActionPong)
		}
		if rules.CanMingKong(round.Hands[otherSeat], tile) {
			window.CandidateActionsBySeat[otherSeat] = append(window.CandidateActionsBySeat[otherSeat], domain.ActionMingKong)
		}
	}

	if len(window.CandidateActionsBySeat) == 0 {
		if round.FollowDealerActive && round.FollowDealerPendingAward {
			applyFollowDealerScore(round)
			stopFollowDealerTracking(round)
		}
		nextSeat, ok := nextActiveSeat(round, seatIndex)
		if !ok {
			return fmt.Errorf("illegal action")
		}
		round.CurrentTurnSeatIndex = nextSeat
		drawNextTurnTile(round)
		if rules.IsLiuju(round) {
			settleLiuju(round)
			clearGangContext(round)
			return nil
		}
		round.Phase = domain.RoundPhaseActing
		clearGangContext(round)
		return nil
	}

	round.ReactionWindow = window
	round.Phase = domain.RoundPhaseResponding
	return nil
}

// ApplyAnKong 处理当前行动位的暗杠动作，并累计对应杠分。
func (e *Engine) ApplyAnKong(round *domain.RoundState, seatIndex int, tile domain.Tile) error {
	if round.Phase != domain.RoundPhaseActing {
		return fmt.Errorf("invalid phase")
	}
	if round.CurrentTurnSeatIndex != seatIndex {
		return fmt.Errorf("not your turn")
	}
	if round.IsHongzhong() && tile == HongzhongTile {
		return fmt.Errorf("illegal action")
	}
	if !rules.CanAnKong(round.Hands[seatIndex], tile) {
		return fmt.Errorf("illegal action")
	}

	remaining := make([]domain.Tile, 0, len(round.Hands[seatIndex].ConcealedTiles))
	removed := 0
	for _, candidate := range round.Hands[seatIndex].ConcealedTiles {
		if candidate == tile && removed < 4 {
			removed++
			continue
		}
		remaining = append(remaining, candidate)
	}
	if removed != 4 {
		return fmt.Errorf("illegal action")
	}

	round.Hands[seatIndex].ConcealedTiles = remaining
	round.Hands[seatIndex].Melds = append(round.Hands[seatIndex].Melds, []domain.Tile{tile, tile, tile, tile})
	round.ActingPromptPassed = false
	awardKongScore(round, seatIndex, 2)
	drawSupplementTile(round, seatIndex)
	markGangContext(round, seatIndex)
	return nil
}

// ApplyBuKong 处理当前行动位的补杠动作，并累计对应杠分。
func (e *Engine) ApplyBuKong(round *domain.RoundState, seatIndex int, tile domain.Tile) error {
	if round.Phase != domain.RoundPhaseActing {
		return fmt.Errorf("invalid phase")
	}
	if round.CurrentTurnSeatIndex != seatIndex {
		return fmt.Errorf("not your turn")
	}
	if round.IsHongzhong() && tile == HongzhongTile {
		return fmt.Errorf("illegal action")
	}
	if !rules.CanBuKong(round.Hands[seatIndex], round.Hands[seatIndex].Melds, tile) {
		return fmt.Errorf("illegal action")
	}

	remaining := make([]domain.Tile, 0, len(round.Hands[seatIndex].ConcealedTiles))
	removed := false
	for _, candidate := range round.Hands[seatIndex].ConcealedTiles {
		if !removed && candidate == tile {
			removed = true
			continue
		}
		remaining = append(remaining, candidate)
	}
	if !removed {
		return fmt.Errorf("illegal action")
	}

	melds := make([][]domain.Tile, 0, len(round.Hands[seatIndex].Melds))
	upgraded := false
	for _, meld := range round.Hands[seatIndex].Melds {
		if !upgraded && len(meld) == 3 && meld[0] == tile && meld[1] == tile && meld[2] == tile {
			melds = append(melds, []domain.Tile{tile, tile, tile, tile})
			upgraded = true
			continue
		}
		melds = append(melds, meld)
	}
	if !upgraded {
		return fmt.Errorf("illegal action")
	}

	round.Hands[seatIndex].ConcealedTiles = remaining
	round.Hands[seatIndex].Melds = melds
	round.ActingPromptPassed = false
	awardKongScore(round, seatIndex, 1)

	if !round.IsHongzhong() {
		candidates := map[int][]domain.ActionType{}
		for _, otherSeat := range otherActiveSeats(round, seatIndex) {
			if canQiangBuGangHu(round.Hands[otherSeat], tile) {
				candidates[otherSeat] = append(candidates[otherSeat], domain.ActionHu)
			}
		}
		if len(candidates) > 0 {
			round.ReactionWindow = &domain.ReactionWindow{
				WindowID:               "rw-bu-kong",
				SourceSeatIndex:        seatIndex,
				Tile:                   tile,
				CandidateActionsBySeat: candidates,
				ResponsesBySeat:        map[int]domain.ActionType{},
			}
			round.Phase = domain.RoundPhaseResponding
			return nil
		}
	}

	drawSupplementTile(round, seatIndex)
	markGangContext(round, seatIndex)
	return nil
}

// ApplySelfDrawHu 处理当前行动位的自摸胡牌结算。
func (e *Engine) ApplySelfDrawHu(round *domain.RoundState, seatIndex int) error {
	if round.Phase != domain.RoundPhaseActing {
		return fmt.Errorf("invalid phase")
	}
	if round.CurrentTurnSeatIndex != seatIndex {
		return fmt.Errorf("not your turn")
	}
	if round.ActingPromptPassed {
		return fmt.Errorf("illegal action")
	}
	winningTile := round.LatestDraw
	if winningTile == "" {
		winningTile = round.Hands[seatIndex].LatestDraw
	}
	if winningTile == "" && len(round.Hands[seatIndex].ConcealedTiles) > 0 {
		winningTile = round.Hands[seatIndex].ConcealedTiles[len(round.Hands[seatIndex].ConcealedTiles)-1]
	}
	if !CanHuWithRuleSet(round.EffectiveRuleSet(), round.Hands[seatIndex], winningTile, true) {
		return fmt.Errorf("illegal action")
	}

	var result *domain.RoundResult
	if round.IsHongzhong() {
		result = buildHongzhongHuResult(round, seatIndex, winningTile)
	} else {
		multiplier := 1
		multiplierReason := "normal"
		if isGangShangHua(round, seatIndex) {
			multiplier = 2
			multiplierReason = "gang_shang_hua"
		}
		multiplier, multiplierReason = resolveAppliedMultiplier(round, []int{seatIndex}, winningTile, true, multiplier, multiplierReason)

		var bonusTiles, bonusHitTiles []domain.Tile
		var bonusSource string
		if round.RuleConfig.ClassicBirdCount > 0 {
			bonusTiles, bonusHitTiles, bonusSource = drawClassicBirdTiles(round, round.RuleConfig.ClassicBirdCount)
		}

		result = buildHuResult(huSettlementInput{
			winners:          []int{seatIndex},
			sourceSeat:       seatIndex,
			activeSeats:      round.GetActiveSeatIndices(),
			winType:          "self_draw_hu",
			paymentType:      "zimo",
			winningTile:      winningTile,
			bonusTile:        winningTile,
			bonusFromWall:    true,
			bonusTiles:       bonusTiles,
			bonusHitTiles:    bonusHitTiles,
			bonusSource:      bonusSource,
			multiplier:       multiplier,
			multiplierReason: multiplierReason,
		})
	}
	result.GangScoreDeltas = cloneDeltas(round.PendingGangScoreDeltas)
	result.FollowDealerScoreDeltas = cloneDeltas(round.PendingFollowDealerScoreDeltas)
	result.ScoreDeltas = mergeDeltas(result.HuScoreDeltas, result.GangScoreDeltas, result.FollowDealerScoreDeltas)
	round.Result = result
	round.Phase = domain.RoundPhaseSettling
	clearGangContext(round)
	return nil
}

// ApplyReaction 记录响应窗口中的玩家选择；真正的优先级裁决与收束由 ResolveReactionWindow 统一处理。
func (e *Engine) ApplyReaction(round *domain.RoundState, seatIndex int, windowID string, action domain.ActionType) error {
	if round.Phase != domain.RoundPhaseResponding {
		return fmt.Errorf("invalid phase")
	}
	if round.ReactionWindow == nil || round.ReactionWindow.WindowID != windowID {
		return fmt.Errorf("stale action")
	}

	round.ReactionWindow.ResponsesBySeat[seatIndex] = action
	return nil
}

func applyClaimedMeld(round *domain.RoundState, seatIndex int, action domain.ActionType) error {
	claimedTile := round.ReactionWindow.Tile
	requiredCount := 0
	switch action {
	case domain.ActionPong:
		requiredCount = 2
	case domain.ActionMingKong:
		requiredCount = 3
	default:
		return nil
	}

	concealed := round.Hands[seatIndex].ConcealedTiles
	remaining := make([]domain.Tile, 0, len(concealed))
	removed := 0
	for _, tile := range concealed {
		if tile == claimedTile && removed < requiredCount {
			removed++
			continue
		}
		remaining = append(remaining, tile)
	}
	if removed != requiredCount {
		return fmt.Errorf("illegal action")
	}

	sourceSeat := round.ReactionWindow.SourceSeatIndex
	discarded := round.Hands[sourceSeat].DiscardedTiles
	if len(discarded) == 0 || discarded[len(discarded)-1] != claimedTile {
		return fmt.Errorf("illegal action")
	}
	round.Hands[sourceSeat].DiscardedTiles = discarded[:len(discarded)-1]

	meld := make([]domain.Tile, 0, requiredCount+1)
	for i := 0; i < requiredCount+1; i++ {
		meld = append(meld, claimedTile)
	}

	round.Hands[seatIndex].ConcealedTiles = remaining
	round.Hands[seatIndex].Melds = append(round.Hands[seatIndex].Melds, meld)
	if action == domain.ActionMingKong {
		addDelta(round.PendingGangScoreDeltas, seatIndex, 3)
		addDelta(round.PendingGangScoreDeltas, sourceSeat, -3)
	}
	return nil
}

// ResolveReactionWindow 在收齐或主动结算时处理响应窗口，统一裁决碰/明杠/胡牌与无人响应场景。
func (e *Engine) ResolveReactionWindow(round *domain.RoundState) error {
	if round == nil || round.ReactionWindow == nil {
		return fmt.Errorf("stale action")
	}

	winningAction, winningSeats := resolveWinningReaction(round)
	switch winningAction {
	case domain.ActionHu:
		return resolveHuReaction(round, winningSeats)
	case domain.ActionMingKong, domain.ActionPong:
		winnerSeat := rules.ResolveClockwiseTie(round.ReactionWindow.SourceSeatIndex, winningSeats, round.GetActiveSeatIndices())
		if winnerSeat == -1 {
			return fmt.Errorf("illegal action")
		}
		stopFollowDealerTracking(round)
		if err := applyClaimedMeld(round, winnerSeat, winningAction); err != nil {
			return err
		}
		round.CurrentTurnSeatIndex = winnerSeat
		round.Phase = domain.RoundPhaseActing
		round.ActingPromptPassed = false
		round.ReactionWindow.Resolved = true
		if winningAction == domain.ActionMingKong {
			drawSupplementTile(round, winnerSeat)
			markGangContext(round, winnerSeat)
		}
		return nil
	}

	if !allReactionCandidatesResponded(round.ReactionWindow) {
		return nil
	}

	for _, action := range round.ReactionWindow.ResponsesBySeat {
		if action != domain.ActionPass {
			return nil
		}
	}

	if round.FollowDealerActive && round.FollowDealerPendingAward {
		applyFollowDealerScore(round)
		stopFollowDealerTracking(round)
	}

	if isQiangBuGangWindow(round.ReactionWindow) {
		drawSupplementTile(round, round.ReactionWindow.SourceSeatIndex)
		markGangContext(round, round.ReactionWindow.SourceSeatIndex)
		round.CurrentTurnSeatIndex = round.ReactionWindow.SourceSeatIndex
		if rules.IsLiuju(round) {
			settleLiuju(round)
			round.ReactionWindow.Resolved = true
			return nil
		}
		round.Phase = domain.RoundPhaseActing
		round.ActingPromptPassed = false
		round.ReactionWindow.Resolved = true
		return nil
	}

	nextSeat, ok := nextActiveSeat(round, round.ReactionWindow.SourceSeatIndex)
	if !ok {
		return fmt.Errorf("illegal action")
	}
	round.CurrentTurnSeatIndex = nextSeat
	drawNextTurnTile(round)
	if rules.IsLiuju(round) {
		settleLiuju(round)
		round.ReactionWindow.Resolved = true
		clearGangContext(round)
		return nil
	}
	round.Phase = domain.RoundPhaseActing
	round.ActingPromptPassed = false
	round.ReactionWindow.Resolved = true
	clearGangContext(round)
	return nil
}

// paymentTypeForWinners 返回基于赢家人数推导出的支付关系类型。
func paymentTypeForWinners(winnerCount int) string {
	if winnerCount > 1 {
		return "multi_hu"
	}
	return "dianpao"
}

// allReactionCandidatesResponded 返回当前响应窗口的全部候选座位是否都已提交响应。
func allReactionCandidatesResponded(window *domain.ReactionWindow) bool {
	if window == nil {
		return false
	}
	return len(window.ResponsesBySeat) == len(window.CandidateActionsBySeat)
}

// resolveWinningReaction 返回当前响应窗口已出现的最高优先级动作以及对应座位列表。
func resolveWinningReaction(round *domain.RoundState) (domain.ActionType, []int) {
	if round == nil || round.ReactionWindow == nil {
		return domain.ActionPass, nil
	}

	winningAction := domain.ActionPass
	winningSeats := make([]int, 0)
	for seat, action := range round.ReactionWindow.ResponsesBySeat {
		comparison := rules.ComparePriority(string(action), string(winningAction))
		if comparison > 0 {
			winningAction = action
			winningSeats = []int{seat}
			continue
		}
		if comparison == 0 && action != domain.ActionPass {
			winningSeats = append(winningSeats, seat)
		}
	}
	return winningAction, winningSeats
}

// resolveHuReaction 处理当前响应窗口中的胡牌结算收束。
func resolveHuReaction(round *domain.RoundState, winners []int) error {
	stopFollowDealerTracking(round)
	sourceSeat := round.ReactionWindow.SourceSeatIndex
	discarded := round.Hands[sourceSeat].DiscardedTiles
	if len(discarded) > 0 && discarded[len(discarded)-1] == round.ReactionWindow.Tile {
		round.Hands[sourceSeat].DiscardedTiles = discarded[:len(discarded)-1]
	}

	paymentType := paymentTypeForWinners(len(winners))
	multiplier := 1
	multiplierReason := "normal"
	if isQiangBuGangWindow(round.ReactionWindow) {
		paymentType = "qiang_bugang"
		rollbackBuKongMeld(round, sourceSeat, round.ReactionWindow.Tile)
		revertBuKongScore(round, sourceSeat)
	} else if isGangHouDianPao(round, sourceSeat) {
		multiplier = 2
		multiplierReason = "gang_hou_dian_pao"
	}
	multiplier, multiplierReason = resolveAppliedMultiplier(round, winners, round.ReactionWindow.Tile, false, multiplier, multiplierReason)

	var bonusTiles, bonusHitTiles []domain.Tile
	var bonusSource string
	if round.RuleConfig.ClassicBirdCount > 0 {
		bonusTiles, bonusHitTiles, bonusSource = drawClassicBirdTiles(round, round.RuleConfig.ClassicBirdCount)
	}

	result := buildHuResult(huSettlementInput{
		winners:          winners,
		sourceSeat:       round.ReactionWindow.SourceSeatIndex,
		winType:          "discard_hu",
		paymentType:      paymentType,
		winningTile:      round.ReactionWindow.Tile,
		bonusTile:        round.ReactionWindow.Tile,
		bonusFromWall:    true,
		bonusTiles:       bonusTiles,
		bonusHitTiles:    bonusHitTiles,
		bonusSource:      bonusSource,
		multiplier:       multiplier,
		multiplierReason: multiplierReason,
		activeSeats:      round.GetActiveSeatIndices(),
	})
	result.GangScoreDeltas = cloneDeltas(round.PendingGangScoreDeltas)
	result.FollowDealerScoreDeltas = cloneDeltas(round.PendingFollowDealerScoreDeltas)
	result.ScoreDeltas = mergeDeltas(result.HuScoreDeltas, result.GangScoreDeltas, result.FollowDealerScoreDeltas)
	round.Result = result
	round.Phase = domain.RoundPhaseSettling
	round.ReactionWindow.Resolved = true
	round.ReactionWindow = nil
	clearGangContext(round)
	return nil
}

// mergeDeltas 合并多份分数变化映射。
func mergeDeltas(parts ...map[int]int) map[int]int {
	merged := map[int]int{}
	for _, part := range parts {
		for seat, delta := range part {
			merged[seat] += delta
		}
	}
	return merged
}

// recordFollowDealerDiscard 在首轮中记录庄家第一张后的跟张状态。
func recordFollowDealerDiscard(round *domain.RoundState, seatIndex int, tile domain.Tile) {
	if round == nil || round.RuleConfig.DisableFollowDealer {
		return
	}
	if len(round.Hands[seatIndex].DiscardedTiles) != 1 {
		return
	}
	if seatIndex == round.DealerSeatIndex {
		nextSeat, ok := nextActiveSeat(round, seatIndex)
		if !ok {
			return
		}
		round.FollowDealerActive = true
		round.FollowDealerPendingAward = false
		round.FollowDealerTile = tile
		round.FollowDealerDealerSeat = seatIndex
		round.FollowDealerNextSeat = nextSeat
		round.FollowDealerMatchedCount = 0
		return
	}
	if !round.FollowDealerActive || seatIndex != round.FollowDealerNextSeat {
		return
	}
	if tile != round.FollowDealerTile {
		stopFollowDealerTracking(round)
		return
	}

	round.FollowDealerMatchedCount++
	nextSeat, ok := nextActiveSeat(round, seatIndex)
	if ok {
		round.FollowDealerNextSeat = nextSeat
	}
	if round.FollowDealerMatchedCount == round.ActiveSeatCount()-1 {
		round.FollowDealerPendingAward = true
	}
}

// applyFollowDealerScore 在全部闲家完成跟张后结算对应分数。
func applyFollowDealerScore(round *domain.RoundState) {
	dealerSeat := round.FollowDealerDealerSeat
	for _, seat := range otherActiveSeats(round, dealerSeat) {
		addDelta(round.PendingFollowDealerScoreDeltas, seat, 1)
		addDelta(round.PendingFollowDealerScoreDeltas, dealerSeat, -1)
	}
}

// stopFollowDealerTracking 停止当前小局的跟张判定跟踪状态。
func stopFollowDealerTracking(round *domain.RoundState) {
	round.FollowDealerActive = false
	round.FollowDealerPendingAward = false
	round.FollowDealerTile = ""
	round.FollowDealerDealerSeat = 0
	round.FollowDealerNextSeat = 0
	round.FollowDealerMatchedCount = 0
}

// addDelta 为指定座位累计分数变化。
func addDelta(deltas map[int]int, seat int, delta int) {
	deltas[seat] += delta
}

// awardKongScore 按每家应付的杠分累计。单人时按满座 4 家记在这一家身上。
func awardKongScore(round *domain.RoundState, seatIndex int, pointsPerPayer int) {
	payers := otherActiveSeats(round, seatIndex)
	if len(payers) == 0 {
		addDelta(round.PendingGangScoreDeltas, seatIndex, pointsPerPayer*(fullTableSeatCount-1))
		return
	}
	for _, otherSeat := range payers {
		addDelta(round.PendingGangScoreDeltas, otherSeat, -pointsPerPayer)
		addDelta(round.PendingGangScoreDeltas, seatIndex, pointsPerPayer)
	}
}

// otherActiveSeats 返回除指定座位外的其他活跃座位列表。
func otherActiveSeats(round *domain.RoundState, seatIndex int) []int {
	if round == nil {
		return nil
	}
	activeSeats := round.GetActiveSeatIndices()
	otherSeats := make([]int, 0, len(activeSeats))
	for _, seat := range activeSeats {
		if seat == seatIndex {
			continue
		}
		otherSeats = append(otherSeats, seat)
	}
	return otherSeats
}

// nextActiveSeat 返回当前活跃座位环中的下一位座位。
func nextActiveSeat(round *domain.RoundState, seatIndex int) (int, bool) {
	if round == nil {
		return 0, false
	}
	activeSeats := round.GetActiveSeatIndices()
	for index, seat := range activeSeats {
		if seat != seatIndex {
			continue
		}
		if len(activeSeats) == 1 {
			return seatIndex, true
		}
		return activeSeats[(index+1)%len(activeSeats)], true
	}
	return 0, false
}

// drawSupplementTile 为杠后当前行动位补摸一张牌，并同步最近摸牌状态。
func drawSupplementTile(round *domain.RoundState, seatIndex int) {
	if len(round.Wall) == 0 || round.RemainingTileCount == 0 {
		return
	}

	tile := round.Wall[len(round.Wall)-1]
	round.Wall = round.Wall[:len(round.Wall)-1]
	round.RemainingTileCount--
	round.Hands[seatIndex].ConcealedTiles = append(round.Hands[seatIndex].ConcealedTiles, tile)
	round.Hands[seatIndex].LatestDraw = tile
	round.LatestDraw = tile
}

// drawNextTurnTile 为下一位行动玩家执行常规摸牌，并同步最近摸牌状态。
func drawNextTurnTile(round *domain.RoundState) {
	drawSupplementTile(round, round.CurrentTurnSeatIndex)
}

// settleLiuju 生成流局结果并切入结算阶段。
func settleLiuju(round *domain.RoundState) {
	round.Result = &domain.RoundResult{
		ScoreDeltas:             map[int]int{},
		IsLiuju:                 true,
		HuScoreDeltas:           map[int]int{},
		GangScoreDeltas:         cloneDeltas(round.PendingGangScoreDeltas),
		FollowDealerScoreDeltas: cloneDeltas(round.PendingFollowDealerScoreDeltas),
	}
	round.Result.ScoreDeltas = mergeDeltas(round.Result.ScoreDeltas, round.Result.GangScoreDeltas, round.Result.FollowDealerScoreDeltas)
	round.Phase = domain.RoundPhaseSettling
}

// canQiangBuGangHu 返回当前座位是否具备最小抢补杠胡牌候选条件。
func canQiangBuGangHu(hand domain.HandState, tile domain.Tile) bool {
	return CanHu(hand, tile, false)
}

// isQiangBuGangWindow 返回当前响应窗口是否由补杠触发。
func isQiangBuGangWindow(window *domain.ReactionWindow) bool {
	return window != nil && window.WindowID == "rw-bu-kong"
}

// isGangShangHua 返回当前是否命中杠上开花倍数条件。
func isGangShangHua(round *domain.RoundState, seatIndex int) bool {
	return round.GangContextActive && round.GangContextSeat == seatIndex && !round.GangContextDiscarded
}

// isGangHouDianPao 返回当前是否命中杠后放炮倍数条件。
func isGangHouDianPao(round *domain.RoundState, sourceSeat int) bool {
	return round.GangContextActive && round.GangContextSeat == sourceSeat && round.GangContextDiscarded
}

// markGangContext 标记当前座位进入杠后牌权上下文。
func markGangContext(round *domain.RoundState, seatIndex int) {
	round.GangContextActive = true
	round.GangContextSeat = seatIndex
	round.GangContextDiscarded = false
}

// clearGangContext 清理当前小局中的杠后牌权上下文。
func clearGangContext(round *domain.RoundState) {
	round.GangContextActive = false
	round.GangContextSeat = 0
	round.GangContextDiscarded = false
}

// revertBuKongScore 取消被抢的这一组补杠分数，保留本局更早的杠分。
func revertBuKongScore(round *domain.RoundState, seatIndex int) {
	for _, otherSeat := range otherActiveSeats(round, seatIndex) {
		addDelta(round.PendingGangScoreDeltas, otherSeat, 1)
		addDelta(round.PendingGangScoreDeltas, seatIndex, -1)
	}
	for seat, delta := range round.PendingGangScoreDeltas {
		if delta == 0 {
			delete(round.PendingGangScoreDeltas, seat)
		}
	}
}

// rollbackBuKongMeld 将补杠临时升级的四张副露回退成碰组。
func rollbackBuKongMeld(round *domain.RoundState, seatIndex int, tile domain.Tile) {
	melds := make([][]domain.Tile, 0, len(round.Hands[seatIndex].Melds))
	reverted := false
	for _, meld := range round.Hands[seatIndex].Melds {
		if !reverted && len(meld) == 4 && meld[0] == tile && meld[1] == tile && meld[2] == tile && meld[3] == tile {
			melds = append(melds, []domain.Tile{tile, tile, tile})
			reverted = true
			continue
		}
		melds = append(melds, meld)
	}
	if reverted {
		round.Hands[seatIndex].Melds = melds
	}
}
