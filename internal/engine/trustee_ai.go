package engine

import (
	"math/rand/v2"

	"maja/internal/domain"
	"maja/internal/rules"
)

// ChooseBotActingAction 根据单人模式人机难度为出牌阶段选择动作。
// - easy（摸鱼菜狗）：能自摸胡就胡；约半数回合随机打出一张非红中牌，较少主动杠，节奏轻松；
// - normal（老油条）：直接复用完整智能托管策略；
// - hard（雀神塞狗）：完整智能听牌 + 加强危险张避让与大听口优先。
func ChooseBotActingAction(round *domain.RoundState, seatIndex int, difficulty domain.BotDifficulty) TrusteeDecision {
	switch domain.NormalizeBotDifficulty(difficulty) {
	case domain.BotDifficultyEasy:
		return chooseEasyBotActingAction(round, seatIndex)
	case domain.BotDifficultyHard:
		return chooseHardBotActingAction(round, seatIndex)
	default:
		return ChooseTrusteeActingAction(round, seatIndex)
	}
}

// ChooseBotReaction 根据单人模式人机难度为响应窗口选择动作。
func ChooseBotReaction(round *domain.RoundState, seatIndex int, candidates []domain.ActionType, difficulty domain.BotDifficulty) domain.ActionType {
	switch domain.NormalizeBotDifficulty(difficulty) {
	case domain.BotDifficultyEasy:
		has := func(target domain.ActionType) bool {
			for _, c := range candidates {
				if c == target {
					return true
				}
			}
			return false
		}
		// 简单模式：能胡大概率胡，偶尔放水；很少主动碰杠
		if has(domain.ActionHu) && rand.IntN(100) < 85 {
			return domain.ActionHu
		}
		if has(domain.ActionPong) && rand.IntN(100) < 25 {
			return domain.ActionPong
		}
		return domain.ActionPass
	default:
		return ChooseTrusteeReaction(round, seatIndex, candidates)
	}
}

func chooseEasyBotActingAction(round *domain.RoundState, seatIndex int) TrusteeDecision {
	if round == nil || seatIndex < 0 || seatIndex >= len(round.Hands) {
		return TrusteeDecision{}
	}
	hand := round.Hands[seatIndex]
	if len(hand.ConcealedTiles) == 0 {
		return TrusteeDecision{}
	}
	if canTrusteeSelfDrawHu(round, hand) {
		return TrusteeDecision{Action: domain.ActionHu}
	}
	// 50% 概率走智能选牌，50% 概率随手丢一张非红中牌（制造放炮爽感）
	if rand.IntN(100) < 50 {
		return ChooseTrusteeActingAction(round, seatIndex)
	}
	isHongzhong := round.IsHongzhong()
	pool := make([]domain.Tile, 0, len(hand.ConcealedTiles))
	for _, tile := range hand.ConcealedTiles {
		if isHongzhong && tile == HongzhongTile {
			continue
		}
		pool = append(pool, tile)
	}
	if len(pool) == 0 {
		pool = hand.ConcealedTiles
	}
	return TrusteeDecision{
		Action: domain.ActionDiscard,
		Tile:   pool[rand.IntN(len(pool))],
	}
}

func chooseHardBotActingAction(round *domain.RoundState, seatIndex int) TrusteeDecision {
	if round == nil || seatIndex < 0 || seatIndex >= len(round.Hands) {
		return TrusteeDecision{}
	}
	hand := round.Hands[seatIndex]
	if len(hand.ConcealedTiles) == 0 {
		return TrusteeDecision{}
	}
	// 困难模式在已听牌或一步进听时优先高倍宽听口；残局（余牌 <= 28）进一步提高熟张安全权重，尽量不点炮
	base := ChooseTrusteeActingAction(round, seatIndex)
	if base.Action != domain.ActionDiscard {
		return base
	}
	discardWaits := ListDiscardWaits(round, seatIndex)
	if len(discardWaits) > 0 || len(round.Wall) > 28 {
		return base
	}
	// 残局未进听：优先打桌面上已经出过的熟张（避免生张点炮）
	isHongzhong := round.IsHongzhong()
	discarded := map[domain.Tile]int{}
	for _, h := range round.Hands {
		for _, t := range h.DiscardedTiles {
			discarded[t]++
		}
	}
	bestSafe := domain.Tile("")
	bestCount := 0
	for _, t := range hand.ConcealedTiles {
		if isHongzhong && t == HongzhongTile {
			continue
		}
		if c := discarded[t]; c > bestCount {
			bestCount = c
			bestSafe = t
		}
	}
	if bestSafe != "" && bestCount >= 2 {
		return TrusteeDecision{Action: domain.ActionDiscard, Tile: bestSafe}
	}
	return base
}

// TrusteeDecision 表示智能托管在出牌阶段选出的动作与目标牌。
type TrusteeDecision struct {
	Action domain.ActionType
	Tile   domain.Tile
}

// ChooseTrusteeActingAction 为处于出牌阶段的托管座位计算最优动作：
// 1. 能自摸胡立刻胡牌；
// 2. 能暗杠/补杠（非红中赖子）且未破坏听牌时自动杠牌；
// 3. 若有一步进听的舍牌，选择听口剩余张数×番型收益最高的牌；
// 4. 尚未进听时按牌型孤立度与牌桌熟张安全度选出最无用孤张打出（绝不主动丢红中赖子）。
func ChooseTrusteeActingAction(round *domain.RoundState, seatIndex int) TrusteeDecision {
	if round == nil || seatIndex < 0 || seatIndex >= len(round.Hands) {
		return TrusteeDecision{}
	}
	hand := round.Hands[seatIndex]
	if len(hand.ConcealedTiles) == 0 {
		return TrusteeDecision{}
	}
	isHongzhong := round.IsHongzhong()

	// 1. 能自摸胡直接胡
	if canTrusteeSelfDrawHu(round, hand) {
		return TrusteeDecision{Action: domain.ActionHu}
	}

	// 2. 评估暗杠/补杠（仅在未处于已听牌状态，且非红中赖子时主动杠，避免杠坏好听口）
	discardWaits := ListDiscardWaits(round, seatIndex)
	if len(discardWaits) == 0 {
		seen := map[domain.Tile]bool{}
		for _, tile := range hand.ConcealedTiles {
			if seen[tile] {
				continue
			}
			seen[tile] = true
			if isHongzhong && tile == HongzhongTile {
				continue
			}
			if rules.CanAnKong(hand, tile) {
				return TrusteeDecision{Action: domain.ActionAnKong, Tile: tile}
			}
			if rules.CanBuKong(hand, hand.Melds, tile) {
				return TrusteeDecision{Action: domain.ActionBuKong, Tile: tile}
			}
		}
	}

	// 3. 若有一步进听的舍牌，优先选「有效剩余听牌张数 + 倍数」最高的舍牌（避开红中赖子）
	if len(discardWaits) > 0 {
		var bestTile domain.Tile
		bestScore := -1
		for tile, waits := range discardWaits {
			if isHongzhong && tile == HongzhongTile {
				continue
			}
			if len(waits) == 0 {
				continue
			}
			totalRem := 0
			maxMult := 1
			for _, w := range waits {
				rem := w.Remaining
				if rem <= 0 {
					rem = 1
				}
				totalRem += rem
				if w.Multiplier > maxMult {
					maxMult = w.Multiplier
				}
			}
			score := totalRem*100 + len(waits)*15 + maxMult*10
			if tile == hand.LatestDraw {
				score += 2
			}
			if score > bestScore {
				bestScore = score
				bestTile = tile
			}
		}
		if bestTile != "" {
			return TrusteeDecision{Action: domain.ActionDiscard, Tile: bestTile}
		}
	}

	// 4. 尚未进听：按孤张评分 + 熟张安全度选出最该打出的牌
	discardTile := chooseSmartDiscard(round, seatIndex)
	return TrusteeDecision{Action: domain.ActionDiscard, Tile: discardTile}
}

// ChooseTrusteeReaction 为响应窗口中的托管座位做出智能决策：
// 1. 能胡必胡；
// 2. 未听牌时可明杠则明杠；
// 3. 未听牌时若碰完能直接进听或明显减少孤张则碰，否则过。
func ChooseTrusteeReaction(round *domain.RoundState, seatIndex int, candidates []domain.ActionType) domain.ActionType {
	if round == nil || round.ReactionWindow == nil || seatIndex < 0 || seatIndex >= len(round.Hands) {
		return domain.ActionPass
	}
	has := func(target domain.ActionType) bool {
		for _, c := range candidates {
			if c == target {
				return true
			}
		}
		return false
	}

	if has(domain.ActionHu) {
		return domain.ActionHu
	}

	alreadyTenpai := len(ListWaits(round, seatIndex)) > 0
	if alreadyTenpai {
		return domain.ActionPass
	}

	if has(domain.ActionMingKong) {
		return domain.ActionMingKong
	}

	if has(domain.ActionPong) {
		targetTile := round.ReactionWindow.Tile
		// 字牌碰（中/发/白/风牌）或碰完能直接进听、或手牌保留值显著提升时选择碰
		if isHonorTile(targetTile) || shouldPongTile(round, seatIndex, targetTile) {
			return domain.ActionPong
		}
	}

	return domain.ActionPass
}

func canTrusteeSelfDrawHu(round *domain.RoundState, hand domain.HandState) bool {
	if round.IsHongzhong() {
		wildCount := 0
		for _, t := range hand.ConcealedTiles {
			if t == HongzhongTile {
				wildCount++
			}
		}
		if wildCount >= 4 {
			return true
		}
	}
	if len(hand.ConcealedTiles)%3 != 2 {
		return false
	}
	winTile := hand.LatestDraw
	if winTile == "" {
		winTile = hand.ConcealedTiles[len(hand.ConcealedTiles)-1]
	}
	return CanHuWithRuleSet(round.EffectiveRuleSet(), hand, winTile, true)
}

func shouldPongTile(round *domain.RoundState, seatIndex int, target domain.Tile) bool {
	hand := round.Hands[seatIndex]
	beforeIsolated := countIsolatedTiles(hand.ConcealedTiles, round.IsHongzhong())

	// 模拟碰牌后的暗手牌
	simConcealed := make([]domain.Tile, 0, len(hand.ConcealedTiles))
	removed := 0
	for _, t := range hand.ConcealedTiles {
		if t == target && removed < 2 {
			removed++
			continue
		}
		simConcealed = append(simConcealed, t)
	}
	if removed < 2 {
		return false
	}

	// 检查碰完后能否立刻一步进听
	simRound := *round
	simHand := hand
	simHand.ConcealedTiles = simConcealed
	simHand.Melds = append(append([][]domain.Tile(nil), hand.Melds...), []domain.Tile{target, target, target})
	simRound.Hands[seatIndex] = simHand
	if len(ListDiscardWaits(&simRound, seatIndex)) > 0 {
		return true
	}

	afterIsolated := countIsolatedTiles(simConcealed, round.IsHongzhong())
	return afterIsolated < beforeIsolated
}

func chooseSmartDiscard(round *domain.RoundState, seatIndex int) domain.Tile {
	hand := round.Hands[seatIndex]
	isHongzhong := round.IsHongzhong()
	counts := map[domain.Tile]int{}
	for _, t := range hand.ConcealedTiles {
		counts[t]++
	}
	visible := countVisibleTiles(round)

	var bestTile domain.Tile
	lowestKeepScore := 1 << 30
	seen := map[domain.Tile]bool{}

	for _, tile := range hand.ConcealedTiles {
		if seen[tile] {
			continue
		}
		seen[tile] = true

		// 红中百变模式下，绝不主动打出红中赖子（除非满手全是红中）
		if isHongzhong && tile == HongzhongTile {
			if len(counts) > 1 {
				continue
			}
		}

		keep := tileKeepScore(tile, counts)
		// 牌桌已露出越多越安全（熟张略减保留分，同等孤立度优先打熟张防点炮）
		keep -= visible[tile] * 3
		// 同等价值优先摸切，减少暴露手牌结构
		if tile == hand.LatestDraw {
			keep -= 1
		}

		if bestTile == "" || keep < lowestKeepScore {
			lowestKeepScore = keep
			bestTile = tile
		}
	}

	if bestTile == "" && len(hand.ConcealedTiles) > 0 {
		return hand.ConcealedTiles[0]
	}
	return bestTile
}

// tileKeepScore 评估一张牌在当前手牌中的保留价值（分越低越应该优先打出）。
func tileKeepScore(tile domain.Tile, counts map[domain.Tile]int) int {
	c := counts[tile]
	score := 0

	// 刻子/暗杠保留权重最高，对子次之
	if c >= 3 {
		score += 120
	} else if c == 2 {
		score += 65
	}

	if isHonorTile(tile) {
		// 单张字牌无法组顺子，最优先舍弃
		if c == 1 {
			return 5
		}
		return score
	}

	suit, rank, ok := parseSuitedTile(tile)
	if !ok {
		return score + 10
	}

	hasPrev1 := rank > 1 && counts[makeSuitedTile(suit, rank-1)] > 0
	hasNext1 := rank < 9 && counts[makeSuitedTile(suit, rank+1)] > 0
	hasPrev2 := rank > 2 && counts[makeSuitedTile(suit, rank-2)] > 0
	hasNext2 := rank < 8 && counts[makeSuitedTile(suit, rank+2)] > 0

	// 完整顺子成员
	if (hasPrev1 && hasNext1) || (hasPrev1 && hasPrev2) || (hasNext1 && hasNext2) {
		score += 95
	} else if hasPrev1 || hasNext1 {
		// 两面搭子（如 4-5）比边搭（1-2 / 8-9）更有价值
		if (hasPrev1 && rank > 2 && rank < 9) || (hasNext1 && rank > 1 && rank < 8) {
			score += 58
		} else {
			score += 42
		}
	} else if hasPrev2 || hasNext2 {
		// 嵌张（如 3-5）
		score += 32
	} else {
		// 纯孤张：1/9 边张最差，2/8 次之，3-7 中张略好
		switch rank {
		case 1, 9:
			score += 12
		case 2, 8:
			score += 18
		default:
			score += 24
		}
	}
	return score
}

func countIsolatedTiles(tiles []domain.Tile, isHongzhong bool) int {
	counts := map[domain.Tile]int{}
	for _, t := range tiles {
		counts[t]++
	}
	isolated := 0
	for t, c := range counts {
		if isHongzhong && t == HongzhongTile {
			continue
		}
		if c == 1 && tileKeepScore(t, counts) <= 24 {
			isolated++
		}
	}
	return isolated
}

func countVisibleTiles(round *domain.RoundState) map[domain.Tile]int {
	visible := map[domain.Tile]int{}
	for _, hand := range round.Hands {
		for _, t := range hand.DiscardedTiles {
			visible[t]++
		}
		for _, grp := range hand.Melds {
			for _, t := range grp {
				visible[t]++
			}
		}
	}
	return visible
}

func parseSuitedTile(tile domain.Tile) (byte, int, bool) {
	s := string(tile)
	if len(s) != 2 {
		return 0, 0, false
	}
	rank := int(s[0] - '0')
	suit := s[1]
	if rank < 1 || rank > 9 || (suit != 'W' && suit != 'T' && suit != 'B') {
		return 0, 0, false
	}
	return suit, rank, true
}

func makeSuitedTile(suit byte, rank int) domain.Tile {
	return domain.Tile([]byte{byte('0' + rank), suit})
}
