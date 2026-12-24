package engine

import "maja/internal/domain"

const (
	// HongzhongTile 表示红中百变牌的编码。
	HongzhongTile domain.Tile = "中"
	// AnyWaitTile 表示听任意牌时的特殊标记。
	AnyWaitTile domain.Tile = "任意"
	// hongzhongBonusCount 表示红中玩法固定抓取的扎鸟码牌数量。
	hongzhongBonusCount = 8
	// impossibleWildCost 表示某拆分路径不可行时的哨兵开销。
	impossibleWildCost = 99
)

// hongzhongStandardTiles 返回红中玩法全部 28 种合法牌张（27 序数牌 + 红中）。
func hongzhongStandardTiles() []domain.Tile {
	tiles := make([]domain.Tile, 0, 28)
	for _, suit := range []byte{'W', 'B', 'T'} {
		for number := byte('1'); number <= '9'; number++ {
			tiles = append(tiles, domain.Tile(string([]byte{number, suit})))
		}
	}
	tiles = append(tiles, HongzhongTile)
	return tiles
}

// isHongzhongBirdHit 判断一张码牌是否命中扎鸟中码规则（1/5/9 或 红中）。
func isHongzhongBirdHit(tile domain.Tile) bool {
	if tile == HongzhongTile {
		return true
	}
	code := string(tile)
	if len(code) != 2 {
		return false
	}
	switch code[1] {
	case 'W', 'T', 'B':
		return code[0] == '1' || code[0] == '5' || code[0] == '9'
	default:
		return false
	}
}

// canHuHongzhong 判断红中百变牌玩法下的胡牌条件（支持四红中直胡、带赖子七小对、带赖子标准胡）。
func canHuHongzhong(hand domain.HandState, winningTile domain.Tile, selfDraw bool) bool {
	concealedTiles := collectWinningConcealedTiles(hand, winningTile, selfDraw)
	sets := len(hand.Melds)
	if sets > 4 || len(concealedTiles) != (4-sets)*3+2 {
		return false
	}

	wildCount := countTile(concealedTiles, HongzhongTile)
	// 规则：轮到出牌者手握 4 张红中直接胡牌。
	if wildCount == 4 {
		return true
	}

	if sets == 0 && len(concealedTiles) == 14 && isQiXiaoDuiHongzhong(concealedTiles, wildCount) {
		return true
	}

	return isStandardHuHongzhong(concealedTiles, wildCount)
}

// isQiXiaoDuiHongzhong 判断带红中赖子的七小对（支持四张同牌视作两对）。
func isQiXiaoDuiHongzhong(concealedTiles []domain.Tile, wildCount int) bool {
	counts := make(map[domain.Tile]int, len(concealedTiles))
	for _, tile := range concealedTiles {
		if tile == HongzhongTile {
			continue
		}
		if suitedTileSuit(tile) == 0 {
			return false
		}
		counts[tile]++
	}
	oddCount := 0
	for _, count := range counts {
		if count%2 == 1 {
			oddCount++
		}
	}
	return oddCount <= wildCount && (wildCount-oddCount)%2 == 0
}

// isStandardHuHongzhong 使用按花色拆分的最小赖子数算法判断 3n+2 胡牌。
func isStandardHuHongzhong(concealedTiles []domain.Tile, wildCount int) bool {
	var suits [3][10]int
	for _, tile := range concealedTiles {
		if tile == HongzhongTile {
			continue
		}
		suitIndex := suitedIndex(tile)
		if suitIndex < 0 {
			return false
		}
		number := int(tile[0] - '0')
		suits[suitIndex][number]++
	}

	var meldCosts [3]int
	for s := 0; s < 3; s++ {
		meldCosts[s] = minWildsForMelds(suits[s], wildCount)
	}

	// 情况 1：两张红中直接作将，三门各自全拆面子。
	if wildCount >= 2 {
		total := meldCosts[0] + meldCosts[1] + meldCosts[2]
		if total <= wildCount-2 {
			return true
		}
	}

	// 情况 2：枚举将牌落在万/筒/条其中一门，其余两门全拆面子。
	for pairSuit := 0; pairSuit < 3; pairSuit++ {
		otherCost := 0
		for s := 0; s < 3; s++ {
			if s != pairSuit {
				otherCost += meldCosts[s]
			}
		}
		if otherCost > wildCount {
			continue
		}
		budget := wildCount - otherCost
		if minWildsForPairAndMelds(suits[pairSuit], budget) <= budget {
			return true
		}
	}

	return false
}

func suitedIndex(tile domain.Tile) int {
	code := string(tile)
	if len(code) != 2 || code[0] < '1' || code[0] > '9' {
		return -1
	}
	switch code[1] {
	case 'W':
		return 0
	case 'B':
		return 1
	case 'T':
		return 2
	default:
		return -1
	}
}

// minWildsForPairAndMelds 返回将单门花色拆成「1 对将 + 若干面子」最少需要的赖子数。
func minWildsForPairAndMelds(counts [10]int, maxWilds int) int {
	best := impossibleWildCost
	for rank := 1; rank <= 9; rank++ {
		if counts[rank] == 0 {
			continue
		}
		if counts[rank] >= 2 {
			next := counts
			next[rank] -= 2
			cost := minWildsForMelds(next, minInt(maxWilds, best-1))
			if cost < best {
				best = cost
				if best == 0 {
					return 0
				}
			}
		}
		if counts[rank] >= 1 && maxWilds >= 1 && 1 < best {
			next := counts
			next[rank]--
			sub := minWildsForMelds(next, minInt(maxWilds-1, best-2))
			if sub+1 < best {
				best = sub + 1
			}
		}
	}
	return best
}

// minWildsForMelds 返回将单门花色全拆为顺子/刻子最少需要的赖子数（超出 maxWilds 时剪枝）。
func minWildsForMelds(counts [10]int, maxWilds int) int {
	if maxWilds < 0 {
		return impossibleWildCost
	}
	first := 0
	for rank := 1; rank <= 9; rank++ {
		if counts[rank] > 0 {
			first = rank
			break
		}
	}
	if first == 0 {
		return 0
	}

	best := maxWilds + 1

	// 分支 1：以 first 构成刻子（消耗 0、1 或 2 张赖子）。
	if counts[first] >= 3 {
		next := counts
		next[first] -= 3
		cost := minWildsForMelds(next, best-1)
		if cost < best {
			best = cost
		}
	}
	if counts[first] >= 2 && best > 1 {
		next := counts
		next[first] -= 2
		cost := 1 + minWildsForMelds(next, best-2)
		if cost < best {
			best = cost
		}
	}
	if counts[first] >= 1 && best > 2 {
		next := counts
		next[first]--
		cost := 2 + minWildsForMelds(next, best-3)
		if cost < best {
			best = cost
		}
	}

	// 分支 2：以 first 参与构成顺子（由于 first 为最小非零点数，仅需覆盖 3 种实牌组合）。
	// 2a: [first, first+1, first+2]（0 赖子）
	if first <= 7 && counts[first+1] > 0 && counts[first+2] > 0 {
		next := counts
		next[first]--
		next[first+1]--
		next[first+2]--
		cost := minWildsForMelds(next, best-1)
		if cost < best {
			best = cost
		}
	}
	// 2b: [first, first+1, 赖] 或 [7(赖), 8, 9]（1 赖子，适用于 first <= 8）
	if first <= 8 && counts[first+1] > 0 && best > 1 {
		next := counts
		next[first]--
		next[first+1]--
		cost := 1 + minWildsForMelds(next, best-2)
		if cost < best {
			best = cost
		}
	}
	// 2c: [first, 赖, first+2]（1 赖子，适用于 first <= 7）
	if first <= 7 && counts[first+2] > 0 && best > 1 {
		next := counts
		next[first]--
		next[first+2]--
		cost := 1 + minWildsForMelds(next, best-2)
		if cost < best {
			best = cost
		}
	}

	if best > maxWilds {
		return impossibleWildCost
	}
	return best
}

func minInt(a int, b int) int {
	if a < b {
		return a
	}
	return b
}

// drawHongzhongBonusTiles 为红中玩法抽取指定数量（默认 8 张）扎鸟码牌；牌墙不足时重开一副 112 张新牌随机抽取。
func drawHongzhongBonusTiles(round *domain.RoundState) ([]domain.Tile, string) {
	birdCount := hongzhongBonusCount
	if round != nil {
		birdCount = round.EffectiveHongzhongBirdCount()
	}
	if round != nil && len(round.Wall) >= birdCount {
		start := len(round.Wall) - birdCount
		drawn := make([]domain.Tile, 0, birdCount)
		for i := len(round.Wall) - 1; i >= start; i-- {
			drawn = append(drawn, round.Wall[i])
		}
		round.Wall = round.Wall[:start]
		round.RemainingTileCount = len(round.Wall)
		return drawn, "wall"
	}

	fresh := append([]domain.Tile(nil), hongzhongWall...)
	wallRand.Shuffle(len(fresh), func(i int, j int) {
		fresh[i], fresh[j] = fresh[j], fresh[i]
	})
	return append([]domain.Tile(nil), fresh[:birdCount]...), "fresh_deck"
}

// buildHongzhongHuResult 生成红中百变牌模式的自摸扎鸟结算结果。
func buildHongzhongHuResult(round *domain.RoundState, seatIndex int, winningTile domain.Tile) *domain.RoundResult {
	hand := round.Hands[seatIndex]
	allTiles := collectWinningTiles(hand, winningTile, true)
	wildCount := countTile(allTiles, HongzhongTile)

	// 规则：大牌均为 1 倍，倍数仅取决于是否无红中自摸（开启无红中翻倍时 2 倍，否则 1 倍）。
	multiplier := 1
	reason := "hongzhong_zimo"
	if wildCount == 0 && !round.RuleConfig.DisableNoWildcardDouble {
		multiplier = 2
		reason = "no_hongzhong"
	} else if wildCount == 4 {
		multiplier = 1
		reason = "four_hongzhong"
	}

	bonusTiles, bonusSource := drawHongzhongBonusTiles(round)
	hitTiles := make([]domain.Tile, 0, len(bonusTiles))
	for _, tile := range bonusTiles {
		if isHongzhongBirdHit(tile) {
			hitTiles = append(hitTiles, tile)
		}
	}

	// 算分：每家基础 1 分 + 每中 1 码 +1 分，无红中自摸总胡分 ×2。
	baseScore := 1 + len(hitTiles)
	huUnit := baseScore * multiplier

	activeSeats := round.GetActiveSeatIndices()
	if len(activeSeats) == 0 {
		activeSeats = []int{0, 1, 2, 3}
	}
	huDeltas := map[int]int{}
	payers := len(activeSeats) - 1
	if len(activeSeats) == 1 {
		payers = fullTableSeatCount - 1
	} else {
		for _, seat := range activeSeats {
			if seat == seatIndex {
				continue
			}
			huDeltas[seat] -= huUnit
		}
	}
	huDeltas[seatIndex] += huUnit * payers

	firstBonus := domain.Tile("")
	if len(bonusTiles) > 0 {
		firstBonus = bonusTiles[0]
	}

	return &domain.RoundResult{
		WinnerSeats:             []int{seatIndex},
		WinType:                 "self_draw_hu",
		SourceSeat:              seatIndex,
		ScoreDeltas:             cloneDeltas(huDeltas),
		PaymentType:             "zimo",
		BonusTile:               firstBonus,
		BonusTiles:              bonusTiles,
		BonusHitTiles:           hitTiles,
		BonusTileSource:         bonusSource,
		BaseScore:               baseScore,
		AppliedMultiplier:       multiplier,
		AppliedMultiplierReason: reason,
		HuScoreDeltas:           huDeltas,
		GangScoreDeltas:         map[int]int{},
		FollowDealerScoreDeltas: map[int]int{},
	}
}

// listWaitsHongzhong 计算红中百变牌玩法的听牌列表；若 28 张全听，仅返回「任意」。
func listWaitsHongzhong(round *domain.RoundState, seatIndex int) []Wait {
	return listWaitsHongzhongForHand(round, seatIndex, round.Hands[seatIndex])
}

func listWaitsHongzhongForHand(round *domain.RoundState, seatIndex int, hand domain.HandState) []Wait {
	if !isTenpaiShape(hand) {
		return nil
	}

	pool := hongzhongStandardTiles()
	handWildCount := countTile(hand.ConcealedTiles, HongzhongTile)
	waits := make([]Wait, 0)
	totalRemaining := 0

	for _, tile := range pool {
		if !canHuHongzhong(hand, tile, false) {
			continue
		}
		multiplier := 1
		reason := "hongzhong_zimo"
		if handWildCount == 0 && tile != HongzhongTile {
			multiplier = 2
			reason = "no_hongzhong"
		} else if handWildCount == 3 && tile == HongzhongTile {
			multiplier = 1
			reason = "four_hongzhong"
		}
		rem := remainingTileCount(round, seatIndex, tile)
		totalRemaining += rem
		waits = append(waits, Wait{
			Tile:       tile,
			Multiplier: multiplier,
			Reason:     reason,
			Remaining:  rem,
		})
	}

	if len(waits) == 0 {
		return nil
	}
	if len(waits) == len(pool) {
		return []Wait{
			{
				Tile:       AnyWaitTile,
				Multiplier: 1,
				Reason:     "any_wait",
				Remaining:  totalRemaining,
			},
		}
	}
	return waits
}
