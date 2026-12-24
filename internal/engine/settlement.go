package engine

import "maja/internal/domain"

const fullTableSeatCount = 4

// huSettlementInput 表示生成单局胡牌结算结果所需的最小输入。
type huSettlementInput struct {
	// winners 表示本次胡牌的获胜座位索引列表。
	winners []int
	// sourceSeat 表示本次胡牌的支付来源座位索引。
	sourceSeat int
	// activeSeats 表示当前这一小局实际参与结算的活跃座位列表。
	activeSeats []int
	// winType 表示本次胡牌的结果类型。
	winType string
	// paymentType 表示本次胡牌采用的支付关系类型。
	paymentType string
	// winningTile 表示本次胡牌使用的目标牌张。
	winningTile domain.Tile
	// bonusTile 表示本次翻到的码牌。
	bonusTile domain.Tile
	// bonusFromWall 表示本次码牌是否来自牌墙翻码。
	bonusFromWall bool
	// bonusTiles 表示经典玩法开启扎鸟模式时抓到的全部码牌。
	bonusTiles []domain.Tile
	// bonusHitTiles 表示扎鸟码牌中命中 1/5/9/红中 规则的牌。
	bonusHitTiles []domain.Tile
	// bonusSource 表示扎鸟码牌的来源（wall 或 fresh_deck）。
	bonusSource string
	// multiplier 表示本次胡牌最终采用的倍数。
	multiplier int
	// multiplierReason 表示本次倍数生效的原因。
	multiplierReason string
}

// settleSelfDraw 生成自摸胡的基础分数变化。
func settleSelfDraw(winnerSeat int, activeSeats []int) *domain.RoundResult {
	deltas := map[int]int{}
	if len(activeSeats) == 0 {
		activeSeats = []int{0, 1, 2, 3}
	}
	for _, seat := range activeSeats {
		if seat == winnerSeat {
			deltas[seat] = len(activeSeats) - 1
			continue
		}
		deltas[seat] = -1
	}
	return &domain.RoundResult{
		WinnerSeats: []int{winnerSeat},
		WinType:     "self_draw_hu",
		ScoreDeltas: deltas,
	}
}

// bonusScore 返回单张码牌对应的码分，不含底分。
func bonusScore(tile domain.Tile) int {
	tileCode := string(tile)
	if tileCode == "" {
		return 0
	}

	switch tileCode {
	case "东", "南", "西", "北", "中", "发", "白":
		return 5
	}

	switch tileCode[0] {
	case '1':
		return 10
	case '2', '3', '4', '5':
		return 5
	case '6', '7', '8', '9':
		return int(tileCode[0] - '0')
	default:
		return 0
	}
}

// isClassicBirdHit 判断经典东风玩法扎鸟码牌是否中码（1/5/9 或 东）。
func isClassicBirdHit(tile domain.Tile) bool {
	if tile == "东" {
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

// drawClassicBirdTiles 为经典玩法开启扎鸟微调时从牌墙尾部抓取指定数量码牌（不足则重洗 136 张新牌抽取）。
func drawClassicBirdTiles(round *domain.RoundState, birdCount int) ([]domain.Tile, []domain.Tile, string) {
	if birdCount <= 0 {
		return nil, nil, ""
	}
	var drawn []domain.Tile
	source := "wall"
	if round != nil && len(round.Wall) >= birdCount {
		start := len(round.Wall) - birdCount
		drawn = make([]domain.Tile, 0, birdCount)
		for i := len(round.Wall) - 1; i >= start; i-- {
			drawn = append(drawn, round.Wall[i])
		}
		round.Wall = round.Wall[:start]
		round.RemainingTileCount = len(round.Wall)
	} else {
		fresh := append([]domain.Tile(nil), baseWall...)
		wallRand.Shuffle(len(fresh), func(i int, j int) {
			fresh[i], fresh[j] = fresh[j], fresh[i]
		})
		drawn = append([]domain.Tile(nil), fresh[:birdCount]...)
		source = "fresh_deck"
	}
	hits := make([]domain.Tile, 0, len(drawn))
	for _, tile := range drawn {
		if isClassicBirdHit(tile) {
			hits = append(hits, tile)
		}
	}
	return drawn, hits, source
}

// buildHuResult 根据统一输入生成完整的胡牌结算结果。
func buildHuResult(input huSettlementInput) *domain.RoundResult {
	appliedMultiplier := input.multiplier
	if appliedMultiplier < 1 {
		appliedMultiplier = 1
	}

	bonusTile := input.bonusTile
	bonusTileSource := "wall"
	var bonusTiles []domain.Tile
	var bonusHitTiles []domain.Tile
	var baseScore int
	if len(input.bonusTiles) > 0 {
		bonusTiles = append([]domain.Tile(nil), input.bonusTiles...)
		bonusHitTiles = append([]domain.Tile(nil), input.bonusHitTiles...)
		bonusTile = bonusTiles[0]
		bonusTileSource = input.bonusSource
		if bonusTileSource == "" {
			bonusTileSource = "wall"
		}
		baseScore = 1 + len(bonusHitTiles)
	} else {
		if bonusTile == "" || !input.bonusFromWall {
			bonusTile = input.winningTile
			bonusTileSource = "winning_tile"
		}
		baseScore = 1 + bonusScore(bonusTile)
	}
	huUnit := baseScore * appliedMultiplier
	huDeltas := map[int]int{}

	activeSeats := input.activeSeats
	if len(activeSeats) == 0 {
		activeSeats = []int{0, 1, 2, 3}
	}

	switch input.paymentType {
	case "zimo":
		payers := len(activeSeats) - len(input.winners)
		if len(activeSeats) == 1 {
			payers = fullTableSeatCount - 1
		} else {
			for _, seat := range activeSeats {
				if containsSeat(input.winners, seat) {
					continue
				}
				huDeltas[seat] -= huUnit
			}
		}
		for _, winner := range input.winners {
			huDeltas[winner] += huUnit * payers
		}
	case "qiang_bugang":
		shareCount := len(activeSeats) - 1
		for _, winner := range input.winners {
			huDeltas[winner] += huUnit * shareCount
			huDeltas[input.sourceSeat] -= huUnit * shareCount
		}
	default:
		for _, winner := range input.winners {
			huDeltas[winner] += huUnit
			huDeltas[input.sourceSeat] -= huUnit
		}
	}

	scoreDeltas := cloneDeltas(huDeltas)
	return &domain.RoundResult{
		WinnerSeats:             append([]int(nil), input.winners...),
		WinType:                 input.winType,
		SourceSeat:              input.sourceSeat,
		ScoreDeltas:             scoreDeltas,
		PaymentType:             input.paymentType,
		BonusTile:               bonusTile,
		BonusTiles:              bonusTiles,
		BonusHitTiles:           bonusHitTiles,
		BonusTileSource:         bonusTileSource,
		BaseScore:               baseScore,
		AppliedMultiplier:       appliedMultiplier,
		AppliedMultiplierReason: input.multiplierReason,
		HuScoreDeltas:           huDeltas,
		GangScoreDeltas:         map[int]int{},
		FollowDealerScoreDeltas: map[int]int{},
	}
}

// resolveAppliedMultiplier 返回结合牌型与场景后的最终最高倍数。
func resolveAppliedMultiplier(round *domain.RoundState, winners []int, winningTile domain.Tile, selfDraw bool, currentMultiplier int, currentReason string) (int, string) {
	multiplier := currentMultiplier
	reason := currentReason
	for _, winner := range winners {
		candidateMultiplier, candidateReason := resolveHuMultiplier(round, winner, winningTile, selfDraw)
		multiplier, reason = chooseHigherMultiplier(multiplier, reason, candidateMultiplier, candidateReason)
	}
	if round != nil && round.RuleConfig.MaxMultiplier > 0 && multiplier > round.RuleConfig.MaxMultiplier {
		multiplier = round.RuleConfig.MaxMultiplier
	}
	return multiplier, reason
}

// resolveHuMultiplier 在已经胡牌之后，用手牌和碰杠牌判断大牌倍数。
func resolveHuMultiplier(round *domain.RoundState, seatIndex int, winningTile domain.Tile, selfDraw bool) (int, string) {
	if round == nil || seatIndex < 0 || seatIndex >= len(round.Hands) {
		return 1, "normal"
	}
	return resolveHuMultiplierForHand(round, seatIndex, round.Hands[seatIndex], winningTile, selfDraw)
}

// chooseHigherMultiplier 在两个倍数来源之间保留更高的一项。
func chooseHigherMultiplier(currentMultiplier int, currentReason string, candidateMultiplier int, candidateReason string) (int, string) {
	if currentMultiplier < 1 {
		currentMultiplier = 1
		if currentReason == "" {
			currentReason = "normal"
		}
	}
	if candidateMultiplier > currentMultiplier {
		return candidateMultiplier, candidateReason
	}
	return currentMultiplier, currentReason
}

// CanHu 只根据手里剩下的牌判断能不能胡。碰和杠各算已经完成的一组，不看具体是哪张牌。
func CanHu(hand domain.HandState, winningTile domain.Tile, selfDraw bool) bool {
	return CanHuWithRuleSet(domain.RuleSetClassic, hand, winningTile, selfDraw)
}

// CanHuWithRuleSet 按指定玩法规则集判断当前手牌是否满足胡牌条件。
func CanHuWithRuleSet(ruleSet domain.RuleSet, hand domain.HandState, winningTile domain.Tile, selfDraw bool) bool {
	if domain.NormalizeRuleSet(ruleSet) == domain.RuleSetHongzhong {
		return canHuHongzhong(hand, winningTile, selfDraw)
	}
	concealedTiles := collectWinningConcealedTiles(hand, winningTile, selfDraw)
	if len(hand.Melds) == 0 {
		allTiles := collectWinningTiles(hand, winningTile, selfDraw)
		if isShiSanYao(hand, allTiles) || isQiXiaoDui(hand, allTiles) {
			return true
		}
	}
	return isStandardHu(hand, concealedTiles)
}

// Wait 表示听牌时的一张可胡牌及其牌型倍数。
type Wait struct {
	Tile       domain.Tile
	Multiplier int
	Reason     string
	// Remaining 表示这种牌还没亮出来的张数，包含牌墙和别人盖着的手牌。
	Remaining int
}

// ListWaits 返回当前手牌在打出后听的牌。手里张数要正好是听牌张数。
func ListWaits(round *domain.RoundState, seatIndex int) []Wait {
	if round == nil || seatIndex < 0 || seatIndex >= len(round.Hands) {
		return nil
	}
	return listWaitsForHand(round, seatIndex, round.Hands[seatIndex])
}

// ListDiscardWaits 返回出牌阶段中，打出每张合法手牌后能够听牌的映射（适配单人游玩与多人出牌前听牌提示）。
func ListDiscardWaits(round *domain.RoundState, seatIndex int) map[domain.Tile][]Wait {
	if round == nil || seatIndex < 0 || seatIndex >= len(round.Hands) {
		return nil
	}
	if round.Phase != domain.RoundPhaseActing || round.CurrentTurnSeatIndex != seatIndex {
		return nil
	}
	hand := round.Hands[seatIndex]
	sets := len(hand.Melds)
	if sets > 4 || len(hand.ConcealedTiles) != (4-sets)*3+2 {
		return nil
	}

	seen := make(map[domain.Tile]struct{}, len(hand.ConcealedTiles))
	result := map[domain.Tile][]Wait{}
	for idx, tile := range hand.ConcealedTiles {
		if _, ok := seen[tile]; ok {
			continue
		}
		seen[tile] = struct{}{}

		nextConcealed := make([]domain.Tile, 0, len(hand.ConcealedTiles)-1)
		nextConcealed = append(nextConcealed, hand.ConcealedTiles[:idx]...)
		nextConcealed = append(nextConcealed, hand.ConcealedTiles[idx+1:]...)
		simHand := hand
		simHand.ConcealedTiles = nextConcealed
		waits := listWaitsForHand(round, seatIndex, simHand)
		if len(waits) > 0 {
			result[tile] = waits
		}
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

func listWaitsForHand(round *domain.RoundState, seatIndex int, hand domain.HandState) []Wait {
	if round.IsHongzhong() {
		return listWaitsHongzhongForHand(round, seatIndex, hand)
	}
	if !isTenpaiShape(hand) {
		return nil
	}
	waits := make([]Wait, 0)
	for _, tile := range standardTiles() {
		if !CanHu(hand, tile, false) {
			continue
		}
		multiplier, reason := resolveHuMultiplierForHand(round, seatIndex, hand, tile, false)
		if multiplier < 1 {
			multiplier = 1
		}
		waits = append(waits, Wait{
			Tile:       tile,
			Multiplier: multiplier,
			Reason:     reason,
			Remaining:  remainingTileCount(round, seatIndex, tile),
		})
	}
	if len(waits) == 0 {
		return nil
	}
	return waits
}

func resolveHuMultiplierForHand(round *domain.RoundState, seatIndex int, hand domain.HandState, winningTile domain.Tile, selfDraw bool) (int, string) {
	allTiles := collectWinningTiles(hand, winningTile, selfDraw)
	concealedTiles := collectWinningConcealedTiles(hand, winningTile, selfDraw)
	multiplier := 1
	reason := "normal"

	if isTianHu(round, seatIndex, winningTile, selfDraw) {
		multiplier, reason = chooseHigherMultiplier(multiplier, reason, 10, "tian_hu")
	}
	if isDiHu(round, seatIndex, winningTile, selfDraw) {
		multiplier, reason = chooseHigherMultiplier(multiplier, reason, 10, "di_hu")
	}
	if isShiSanYao(hand, allTiles) {
		multiplier, reason = chooseHigherMultiplier(multiplier, reason, 13, "shisanyao")
	}
	if isSiXi(allTiles) {
		multiplier, reason = chooseHigherMultiplier(multiplier, reason, 2, "si_xi")
	}
	if isSanYuan(allTiles) {
		multiplier, reason = chooseHigherMultiplier(multiplier, reason, 2, "san_yuan")
	}
	if quads, ok := qiXiaoDuiQuadCount(hand, allTiles); ok {
		multiplier, reason = chooseHigherMultiplier(multiplier, reason, 2, qiXiaoDuiReason(quads))
	}
	if isHunYiSe(allTiles) {
		multiplier, reason = chooseHigherMultiplier(multiplier, reason, 2, "hun_yi_se")
	}
	if isPengPengHu(hand, concealedTiles) {
		multiplier, reason = chooseHigherMultiplier(multiplier, reason, 2, "pengpenghu")
	}
	return multiplier, reason
}

func remainingTileCount(round *domain.RoundState, seatIndex int, tile domain.Tile) int {
	seen := 0
	for index, hand := range round.Hands {
		if index == seatIndex {
			seen += countTile(hand.ConcealedTiles, tile)
		}
		for _, meld := range hand.Melds {
			seen += countTile(meld, tile)
		}
		seen += countTile(hand.DiscardedTiles, tile)
	}
	left := 4 - seen
	if left < 0 {
		return 0
	}
	return left
}

func countTile(tiles []domain.Tile, tile domain.Tile) int {
	count := 0
	for _, item := range tiles {
		if item == tile {
			count++
		}
	}
	return count
}

func isTenpaiShape(hand domain.HandState) bool {
	sets := len(hand.Melds)
	if sets > 4 {
		return false
	}
	return len(hand.ConcealedTiles) == (4-sets)*3+1
}

func standardTiles() []domain.Tile {
	tiles := make([]domain.Tile, 0, 27)
	for _, suit := range []byte{'W', 'B', 'T'} {
		for number := byte('1'); number <= '9'; number++ {
			tiles = append(tiles, domain.Tile(string([]byte{number, suit})))
		}
	}
	tiles = append(tiles, "东", "南", "西", "北", "中", "发", "白")
	return tiles
}

// collectWinningTiles 返回用于整体牌型判定的完整牌张列表。
func collectWinningTiles(hand domain.HandState, winningTile domain.Tile, selfDraw bool) []domain.Tile {
	tiles := make([]domain.Tile, 0, len(hand.ConcealedTiles)+len(hand.Melds)*3+1)
	tiles = append(tiles, hand.ConcealedTiles...)
	if !selfDraw && winningTile != "" {
		tiles = append(tiles, winningTile)
	}
	for _, meld := range hand.Melds {
		tiles = append(tiles, meld...)
	}
	return tiles
}

// collectWinningConcealedTiles 返回用于暗手部分判定的完整牌张列表。
func collectWinningConcealedTiles(hand domain.HandState, winningTile domain.Tile, selfDraw bool) []domain.Tile {
	tiles := append([]domain.Tile(nil), hand.ConcealedTiles...)
	if !selfDraw && winningTile != "" {
		tiles = append(tiles, winningTile)
	}
	return tiles
}

// isTianHu 返回当前赢家是否满足天胡条件。
func isTianHu(round *domain.RoundState, seatIndex int, winningTile domain.Tile, selfDraw bool) bool {
	if !selfDraw || seatIndex != round.DealerSeatIndex || hasAnyDiscard(round) {
		return false
	}
	hand := round.Hands[seatIndex]
	return len(hand.Melds) == 0 && len(hand.ConcealedTiles) == 14 && hand.LatestDraw == winningTile
}

// isDiHu 返回当前赢家是否满足地胡条件。
func isDiHu(round *domain.RoundState, seatIndex int, winningTile domain.Tile, selfDraw bool) bool {
	if !selfDraw || seatIndex == round.DealerSeatIndex || hasAnyDiscard(round) {
		return false
	}
	hand := round.Hands[seatIndex]
	return len(hand.Melds) == 0 && len(hand.ConcealedTiles) == 14 && hand.LatestDraw == winningTile
}

// hasAnyDiscard 返回当前牌局是否已经出现过弃牌。
func hasAnyDiscard(round *domain.RoundState) bool {
	for _, hand := range round.Hands {
		if len(hand.DiscardedTiles) > 0 {
			return true
		}
	}
	return false
}

// isShiSanYao 返回当前牌张是否满足十三幺。
func isShiSanYao(hand domain.HandState, tiles []domain.Tile) bool {
	if len(hand.Melds) > 0 || len(tiles) != 14 {
		return false
	}
	required := map[domain.Tile]bool{
		"1W": true,
		"9W": true,
		"1T": true,
		"9T": true,
		"1B": true,
		"9B": true,
		"东":  true,
		"南":  true,
		"西":  true,
		"北":  true,
		"中":  true,
		"发":  true,
		"白":  true,
	}
	counts := countTiles(tiles)
	pairCount := 0
	for tile, count := range counts {
		if !required[tile] {
			return false
		}
		switch count {
		case 1:
		case 2:
			pairCount++
		default:
			return false
		}
	}
	return len(counts) == len(required) && pairCount == 1
}

// isSiXi 返回当前牌张是否满足四喜牌型。
func isSiXi(tiles []domain.Tile) bool {
	counts := countTiles(tiles)
	return counts["东"] >= 3 && counts["南"] >= 3 && counts["西"] >= 3 && counts["北"] >= 3
}

// isSanYuan 返回当前牌张是否满足三元牌型。
func isSanYuan(tiles []domain.Tile) bool {
	counts := countTiles(tiles)
	return counts["中"] >= 3 && counts["发"] >= 3 && counts["白"] >= 3
}

// qiXiaoDuiQuadCount 判断当前牌张是否满足七小对（含豪华七小对/龙七对、双龙七对、三龙七对），并返回其中四张同牌的组数。
func qiXiaoDuiQuadCount(hand domain.HandState, tiles []domain.Tile) (int, bool) {
	if len(hand.Melds) > 0 || len(tiles) != 14 {
		return 0, false
	}
	counts := countTiles(tiles)
	quads := 0
	for _, count := range counts {
		switch count {
		case 2:
		case 4:
			quads++
		default:
			return 0, false
		}
	}
	return quads, true
}

func qiXiaoDuiReason(quads int) string {
	switch {
	case quads >= 3:
		return "san_long_qi_dui"
	case quads == 2:
		return "shuang_long_qi_dui"
	case quads == 1:
		return "hao_hua_qi_dui"
	default:
		return "qi_xiao_dui"
	}
}

// isQiXiaoDui 返回当前牌张是否满足七小对（支持四张同牌视作两对，即龙七对/双龙七对/三龙七对）。
func isQiXiaoDui(hand domain.HandState, tiles []domain.Tile) bool {
	_, ok := qiXiaoDuiQuadCount(hand, tiles)
	return ok
}

// isHunYiSe 返回当前牌张是否满足混一色。
func isHunYiSe(tiles []domain.Tile) bool {
	hasHonor := false
	suit := byte(0)
	for _, tile := range tiles {
		if isHonorTile(tile) {
			hasHonor = true
			continue
		}
		tileSuit := suitedTileSuit(tile)
		if tileSuit == 0 {
			return false
		}
		if suit == 0 {
			suit = tileSuit
			continue
		}
		if suit != tileSuit {
			return false
		}
	}
	return hasHonor && suit != 0
}

// isPengPengHu 返回当前牌张是否满足碰碰胡。
func isPengPengHu(hand domain.HandState, concealedTiles []domain.Tile) bool {
	for _, meld := range hand.Melds {
		if len(meld) != 3 && len(meld) != 4 {
			return false
		}
		for i := 1; i < len(meld); i++ {
			if meld[i] != meld[0] {
				return false
			}
		}
	}

	counts := countTiles(concealedTiles)
	pairCount := 0
	for _, count := range counts {
		remainder := count % 3
		if remainder == 0 {
			continue
		}
		if remainder == 2 {
			pairCount++
			continue
		}
		return false
	}
	return pairCount == 1
}

func isStandardHu(hand domain.HandState, concealedTiles []domain.Tile) bool {
	sets := len(hand.Melds)
	if sets > 4 || len(concealedTiles) != (4-sets)*3+2 {
		return false
	}
	counts := countTiles(concealedTiles)
	for tile, count := range counts {
		if count < 2 {
			continue
		}
		remaining := cloneTileCounts(counts)
		remaining[tile] -= 2
		if remaining[tile] == 0 {
			delete(remaining, tile)
		}
		if canFormMelds(remaining) {
			return true
		}
	}
	return false
}

func canFormMelds(counts map[domain.Tile]int) bool {
	if len(counts) == 0 {
		return true
	}
	firstTile := smallestTile(counts)
	if firstTile == "" {
		return true
	}
	if counts[firstTile] >= 3 {
		next := cloneTileCounts(counts)
		next[firstTile] -= 3
		if next[firstTile] == 0 {
			delete(next, firstTile)
		}
		if canFormMelds(next) {
			return true
		}
	}
	if isHonorTile(firstTile) {
		return false
	}
	tileCode := string(firstTile)
	number := int(tileCode[0] - '0')
	suit := tileCode[1]
	if number > 7 {
		return false
	}
	secondTile := domain.Tile(string(rune('0'+number+1)) + string(suit))
	thirdTile := domain.Tile(string(rune('0'+number+2)) + string(suit))
	if counts[secondTile] == 0 || counts[thirdTile] == 0 {
		return false
	}
	next := cloneTileCounts(counts)
	next[firstTile]--
	next[secondTile]--
	next[thirdTile]--
	if next[firstTile] == 0 {
		delete(next, firstTile)
	}
	if next[secondTile] == 0 {
		delete(next, secondTile)
	}
	if next[thirdTile] == 0 {
		delete(next, thirdTile)
	}
	return canFormMelds(next)
}

func smallestTile(counts map[domain.Tile]int) domain.Tile {
	var smallest domain.Tile
	for tile := range counts {
		if smallest == "" || tileSortKey(tile) < tileSortKey(smallest) {
			smallest = tile
		}
	}
	return smallest
}

func tileSortKey(tile domain.Tile) int {
	if isHonorTile(tile) {
		switch tile {
		case "东":
			return 100
		case "南":
			return 101
		case "西":
			return 102
		case "北":
			return 103
		case "中":
			return 104
		case "发":
			return 105
		case "白":
			return 106
		default:
			return 999
		}
	}
	return int(tile[1])*10 + int(tile[0]-'0')
}

func cloneTileCounts(src map[domain.Tile]int) map[domain.Tile]int {
	copied := make(map[domain.Tile]int, len(src))
	for tile, count := range src {
		copied[tile] = count
	}
	return copied
}

// countTiles 返回各牌张在列表中的出现次数。
func countTiles(tiles []domain.Tile) map[domain.Tile]int {
	counts := make(map[domain.Tile]int, len(tiles))
	for _, tile := range tiles {
		counts[tile]++
	}
	return counts
}

// isHonorTile 返回当前牌张是否为字牌。
func isHonorTile(tile domain.Tile) bool {
	switch tile {
	case "东", "南", "西", "北", "中", "发", "白":
		return true
	default:
		return false
	}
}

// suitedTileSuit 返回数牌所属花色编码。
func suitedTileSuit(tile domain.Tile) byte {
	tileCode := string(tile)
	if len(tileCode) < 2 || tileCode[0] < '1' || tileCode[0] > '9' {
		return 0
	}
	return tileCode[1]
}

// containsSeat 返回目标座位是否位于给定座位列表中。
func containsSeat(seats []int, target int) bool {
	for _, seat := range seats {
		if seat == target {
			return true
		}
	}
	return false
}

// cloneDeltas 返回一份分数变化映射的拷贝。
func cloneDeltas(src map[int]int) map[int]int {
	copied := make(map[int]int, len(src))
	for seat, delta := range src {
		copied[seat] = delta
	}
	return copied
}
