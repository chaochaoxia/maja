package ws

import (
	"fmt"
	"maja/internal/domain"
	appengine "maja/internal/engine"
	"maja/internal/rules"
	"maja/internal/runtime"
	"sort"
	"strings"
)

// BuildTableSnapshot 按当前连接玩家视角生成完整牌桌快照。
func BuildTableSnapshot(room *domain.Room, round *domain.RoundState, playerID string, timeout runtime.TimeoutSnapshot) (TableSnapshot, bool) {
	if room == nil || round == nil || playerID == "" {
		return TableSnapshot{}, false
	}
	if _, ok := findSeatIndex(room, playerID); !ok {
		return TableSnapshot{}, false
	}

	scores := map[int]int{}
	return BuildTableSnapshotWithScores(room, round, playerID, scores, timeout)
}

// BuildTableSnapshotWithScores 按当前连接玩家视角和实时累计分生成完整牌桌快照。
func BuildTableSnapshotWithScores(room *domain.Room, round *domain.RoundState, playerID string, scores map[int]int, timeout runtime.TimeoutSnapshot) (TableSnapshot, bool) {
	if room == nil || round == nil || playerID == "" {
		return TableSnapshot{}, false
	}
	selfSeatIndex, ok := findSeatIndex(room, playerID)
	if !ok {
		return TableSnapshot{}, false
	}

	activeSeats := round.GetActiveSeatIndices()
	selfPlayer := buildTablePlayer(room, round, selfSeatIndex, scores)
	opponents := make([]TablePlayerSnapshot, 0, len(activeSeats)-1)
	for _, seatIndex := range activeSeats {
		if seatIndex == selfSeatIndex {
			continue
		}
		opponents = append(opponents, buildTablePlayer(room, round, seatIndex, scores))
	}
	sort.SliceStable(opponents, func(i, j int) bool {
		return relativeDistance(selfSeatIndex, opponents[i].SeatIndex) < relativeDistance(selfSeatIndex, opponents[j].SeatIndex)
	})

	ruleSet := round.EffectiveRuleSet()
	wildcardTile := ""
	if ruleSet == domain.RuleSetHongzhong {
		wildcardTile = toTileLabel(appengine.HongzhongTile)
	}

	snapshot := TableSnapshot{
		RoomCode:       room.RoomCode,
		JoinCode:       room.JoinCode,
		RuleSet:        ruleSet,
		WildcardTile:   wildcardTile,
		RoundIndex:     round.RoundIndex,
		TotalRounds:    room.TotalRounds,
		RemainingTiles: round.RemainingTileCount,
		Phase:          round.Phase,
		PhaseText:      buildPhaseText(round.Phase),
		CurrentEvent:   buildCurrentEvent(room, round),
		Opponents:      opponents,
		SelfPlayer:     selfPlayer,
		SelfMelds:      toMeldTileLabels(round.Hands[selfSeatIndex].Melds),
		HandTiles:      toTileLabels(round.Hands[selfSeatIndex].ConcealedTiles),
		LatestDraw:     toOptionalTileLabel(round.Hands[selfSeatIndex].LatestDraw),
		SelfActions:    buildSelfActions(round, selfSeatIndex),
		Waits:          buildWaits(round, selfSeatIndex),
		DiscardWaits:   buildDiscardWaits(round, selfSeatIndex),
		CenterDiscards: buildCenterDiscards(round, selfSeatIndex),
		Countdown:      timeout.TimeoutSeconds,
		DeadlineAt:     formatTimeoutDeadline(timeout.DeadlineAt),
		TimeoutSeconds: timeout.TimeoutSeconds,
		TimeoutAction:  TimeoutAction(timeout.TimeoutAction),
	}
	if round.Result != nil {
		snapshot.RoundResult = buildRoundResult(room, round, selfSeatIndex, scores)
	}
	return snapshot, true
}

func findSeatIndex(room *domain.Room, playerID string) (int, bool) {
	for _, seat := range room.Seats {
		if seat.PlayerID == playerID {
			return seat.SeatIndex, true
		}
	}
	return 0, false
}

func buildTablePlayer(room *domain.Room, round *domain.RoundState, seatIndex int, scores map[int]int) TablePlayerSnapshot {
	seat := room.Seats[seatIndex]
	return TablePlayerSnapshot{
		SeatIndex:     seatIndex,
		Nickname:      seat.Nickname,
		Avatar:        seat.Avatar,
		Level:         seat.Level,
		Title:         seat.Title,
		Badges:        seat.Badges,
		BadgeCount:    seat.BadgeCount,
		Owner:         seat.Owner,
		Score:         scores[seatIndex],
		Online:        seat.Online,
		Trustee:       seat.Trustee,
		Melds:         toMeldTileLabels(round.Hands[seatIndex].Melds),
		IsCurrentTurn: round.CurrentTurnSeatIndex == seatIndex && round.Phase == domain.RoundPhaseActing,
	}
}

func buildPhaseText(phase domain.RoundPhase) string {
	switch phase {
	case domain.RoundPhaseDealing:
		return "当前阶段：发牌中"
	case domain.RoundPhaseActing:
		return "当前阶段：出牌中"
	case domain.RoundPhaseResponding:
		return "当前阶段：响应中"
	case domain.RoundPhaseSettling:
		return "当前阶段：结算中"
	case domain.RoundPhaseFinished:
		return "当前阶段：已结束"
	default:
		return "当前阶段：进行中"
	}
}

func buildCurrentEvent(room *domain.Room, round *domain.RoundState) string {
	if round == nil {
		return "当前事件：等待开局"
	}
	if round.Result != nil {
		return fmt.Sprintf("当前事件：%s", buildWinnerLine(room, round.Result))
	}
	if round.ReactionWindow != nil && round.ReactionWindow.Tile != "" {
		sourceNickname := room.Seats[round.ReactionWindow.SourceSeatIndex].Nickname
		return fmt.Sprintf("当前事件：%s打出 %s", sourceNickname, toTileLabel(round.ReactionWindow.Tile))
	}
	if round.Phase == domain.RoundPhaseActing {
		currentNickname := room.Seats[round.CurrentTurnSeatIndex].Nickname
		return fmt.Sprintf("当前事件：轮到%s出牌", currentNickname)
	}
	return "当前事件：等待下一步"
}

func buildSelfActions(round *domain.RoundState, seatIndex int) []TableAction {
	if round == nil {
		return []TableAction{}
	}
	actions := make([]TableAction, 0)
	if round.Phase == domain.RoundPhaseResponding && round.ReactionWindow != nil {
		for _, candidate := range round.ReactionWindow.CandidateActionsBySeat[seatIndex] {
			if candidate == domain.ActionHu && !appengine.CanHuWithRuleSet(round.EffectiveRuleSet(), round.Hands[seatIndex], round.ReactionWindow.Tile, false) {
				continue
			}
			actions = append(actions, TableAction{
				Type:             string(candidate),
				Label:            actionLabel(candidate),
				ReactionWindowID: round.ReactionWindow.WindowID,
			})
		}
		if len(actions) > 0 && !containsAction(actions, string(domain.ActionPass)) {
			actions = append(actions, TableAction{Type: string(domain.ActionPass), Label: actionLabel(domain.ActionPass), ReactionWindowID: round.ReactionWindow.WindowID})
		}
		return actions
	}
	if round.Phase != domain.RoundPhaseActing || round.CurrentTurnSeatIndex != seatIndex {
		return []TableAction{}
	}
	hasOptionalPrompt := false
	if !round.ActingPromptPassed {
		winningTile := round.LatestDraw
		if winningTile == "" {
			winningTile = round.Hands[seatIndex].LatestDraw
		}
		if (winningTile != "" || round.IsHongzhong()) && appengine.CanHuWithRuleSet(round.EffectiveRuleSet(), round.Hands[seatIndex], winningTile, true) {
			actions = append(actions, TableAction{Type: string(domain.ActionHu), Label: actionLabel(domain.ActionHu)})
			hasOptionalPrompt = true
		}
	}
	seenKongTiles := map[domain.Tile]struct{}{}
	for _, tile := range round.Hands[seatIndex].ConcealedTiles {
		tileCode := domain.Tile(tile)
		if !round.ActingPromptPassed && !(round.IsHongzhong() && tileCode == appengine.HongzhongTile) {
			if _, ok := seenKongTiles[tileCode]; !ok {
				if rules.CanAnKong(round.Hands[seatIndex], tileCode) {
					actions = append(actions, TableAction{Type: string(domain.ActionAnKong), Label: actionLabel(domain.ActionAnKong), Tile: string(tileCode)})
					hasOptionalPrompt = true
				}
				if rules.CanBuKong(round.Hands[seatIndex], round.Hands[seatIndex].Melds, tileCode) {
					actions = append(actions, TableAction{Type: string(domain.ActionBuKong), Label: actionLabel(domain.ActionBuKong), Tile: string(tileCode)})
					hasOptionalPrompt = true
				}
				seenKongTiles[tileCode] = struct{}{}
			}
		}
		actions = append(actions, TableAction{Type: string(domain.ActionDiscard), Label: actionLabel(domain.ActionDiscard), Tile: string(tileCode)})
	}
	if hasOptionalPrompt && !containsAction(actions, string(domain.ActionPass)) {
		actions = append(actions, TableAction{Type: string(domain.ActionPass), Label: actionLabel(domain.ActionPass)})
	}
	return dedupeActions(actions)
}

func buildWaits(round *domain.RoundState, seatIndex int) []TableWait {
	waits := appengine.ListWaits(round, seatIndex)
	return toTableWaits(waits)
}

func buildDiscardWaits(round *domain.RoundState, seatIndex int) map[string][]TableWait {
	discardWaits := appengine.ListDiscardWaits(round, seatIndex)
	if len(discardWaits) == 0 {
		return nil
	}
	result := make(map[string][]TableWait, len(discardWaits))
	for tile, waits := range discardWaits {
		converted := toTableWaits(waits)
		if len(converted) > 0 {
			result[toTileLabel(tile)] = converted
		}
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

func toTableWaits(waits []appengine.Wait) []TableWait {
	if len(waits) == 0 {
		return nil
	}
	result := make([]TableWait, 0, len(waits))
	for _, wait := range waits {
		result = append(result, TableWait{
			Tile:       toTileLabel(wait.Tile),
			Multiplier: wait.Multiplier,
			Reason:     multiplierReasonLabel(wait.Reason),
			Remaining:  wait.Remaining,
		})
	}
	return result
}

func containsAction(actions []TableAction, actionType string) bool {
	for _, action := range actions {
		if action.Type == actionType {
			return true
		}
	}
	return false
}

func dedupeActions(actions []TableAction) []TableAction {
	seen := map[string]struct{}{}
	result := make([]TableAction, 0, len(actions))
	for _, action := range actions {
		key := action.Type + "|" + action.Tile + "|" + action.ReactionWindowID
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, action)
	}
	return result
}

func actionLabel(action domain.ActionType) string {
	switch action {
	case domain.ActionDiscard:
		return "出牌"
	case domain.ActionPong:
		return "碰"
	case domain.ActionMingKong:
		return "杠"
	case domain.ActionAnKong:
		return "暗杠"
	case domain.ActionBuKong:
		return "补杠"
	case domain.ActionHu:
		return "胡"
	case domain.ActionPass:
		return "过"
	default:
		return string(action)
	}
}

func buildCenterDiscards(round *domain.RoundState, selfSeatIndex int) TableDiscardSnapshot {
	return TableDiscardSnapshot{
		Top:    toTileLabels(round.Hands[relativeSeat(selfSeatIndex, 2)].DiscardedTiles),
		Left:   toTileLabels(round.Hands[relativeSeat(selfSeatIndex, 1)].DiscardedTiles),
		Right:  toTileLabels(round.Hands[relativeSeat(selfSeatIndex, 3)].DiscardedTiles),
		Bottom: toTileLabels(round.Hands[selfSeatIndex].DiscardedTiles),
	}
}

func relativeSeat(selfSeatIndex int, offset int) int {
	return (selfSeatIndex + offset) % 4
}

func relativeDistance(selfSeatIndex int, targetSeatIndex int) int {
	return (targetSeatIndex - selfSeatIndex + 4) % 4
}

func buildRoundResult(room *domain.Room, round *domain.RoundState, selfSeatIndex int, scores map[int]int) *TableRoundResult {
	result := round.Result
	if result == nil {
		return nil
	}
	totalScores := cloneScoreMap(scores)
	for seatIndex, delta := range result.ScoreDeltas {
		totalScores[seatIndex] += delta
	}
	seatIndices := roomOccupiedSeats(room)
	deltas := make([]TableScoreDelta, 0, len(seatIndices))
	gangScores := make([]TableScoreDelta, 0, len(seatIndices))
	huScores := make([]TableScoreDelta, 0, len(seatIndices))
	roundScores := make([]TableScoreDelta, 0, len(seatIndices))
	totals := make([]TableTotalScore, 0, len(seatIndices))
	for _, seatIndex := range seatIndices {
		seat := room.Seats[seatIndex]
		deltas = append(deltas, TableScoreDelta{Nickname: seat.Nickname, Delta: result.ScoreDeltas[seatIndex]})
		gangScores = append(gangScores, TableScoreDelta{Nickname: seat.Nickname, Delta: result.GangScoreDeltas[seatIndex]})
		huScores = append(huScores, TableScoreDelta{Nickname: seat.Nickname, Delta: result.HuScoreDeltas[seatIndex]})
		roundScores = append(roundScores, TableScoreDelta{
			Nickname: seat.Nickname,
			Delta:    result.HuScoreDeltas[seatIndex] + result.GangScoreDeltas[seatIndex],
		})
		totals = append(totals, TableTotalScore{Nickname: seat.Nickname, Score: totalScores[seatIndex]})
	}
	return &TableRoundResult{
		Title:           "本局结算",
		WinnerLine:      buildWinnerLine(room, result),
		BonusTile:       toOptionalTileLabel(result.BonusTile),
		BonusTiles:      toTileLabels(result.BonusTiles),
		BonusHitTiles:   toTileLabels(result.BonusHitTiles),
		BonusTileSource: result.BonusTileSource,
		PatternLabel:    multiplierReasonLabel(result.AppliedMultiplierReason),
		MultiplierLabel: fmt.Sprintf("%d倍", result.AppliedMultiplier),
		Deltas:          deltas,
		GangScores:      gangScores,
		HuScores:        huScores,
		RoundScores:     roundScores,
		TotalScores:     totals,
		Hands:           buildSettlementHands(room, round, selfSeatIndex),
		ExpRewards:      append([]domain.ExpReward(nil), result.ExpRewards...),
	}
}

func buildSettlementHands(room *domain.Room, round *domain.RoundState, selfSeatIndex int) []TableSettlementHand {
	seats := roomOccupiedSeats(room)
	sort.SliceStable(seats, func(i, j int) bool {
		return relativeDistance(selfSeatIndex, seats[i]) < relativeDistance(selfSeatIndex, seats[j])
	})
	winners := map[int]struct{}{}
	winningTile := domain.Tile("")
	separateFromHand := false
	if round.Result != nil && !round.Result.IsLiuju {
		for _, seatIndex := range round.Result.WinnerSeats {
			winners[seatIndex] = struct{}{}
		}
		winningTile = settlementWinningTile(round)
		separateFromHand = round.Result.PaymentType == "zimo"
	}
	hands := make([]TableSettlementHand, 0, len(seats))
	for _, seatIndex := range seats {
		_, winner := winners[seatIndex]
		concealed := round.Hands[seatIndex].ConcealedTiles
		shownWin := ""
		if winner && winningTile != "" {
			shownWin = toTileLabel(winningTile)
			if separateFromHand {
				concealed = removeLastTile(concealed, winningTile)
			}
		}
		hands = append(hands, TableSettlementHand{
			SeatLabel:   settlementSeatLabel(relativeDistance(selfSeatIndex, seatIndex)),
			Nickname:    room.Seats[seatIndex].Nickname,
			Delta:       round.Result.ScoreDeltas[seatIndex],
			Melds:       toMeldTileLabels(sortMelds(round.Hands[seatIndex].Melds)),
			Concealed:   toTileLabels(sortSettlementTiles(concealed)),
			WinningTile: shownWin,
			Winner:      winner,
		})
	}
	return hands
}

func settlementWinningTile(round *domain.RoundState) domain.Tile {
	result := round.Result
	if result == nil || result.IsLiuju {
		return ""
	}
	if result.PaymentType == "zimo" && len(result.WinnerSeats) == 1 {
		hand := round.Hands[result.WinnerSeats[0]]
		if hand.LatestDraw != "" {
			return hand.LatestDraw
		}
		if round.LatestDraw != "" {
			return round.LatestDraw
		}
	}
	return result.BonusTile
}

func settlementSeatLabel(distance int) string {
	switch distance {
	case 0:
		return "本家"
	case 1:
		return "下家"
	case 2:
		return "对家"
	default:
		return "上家"
	}
}

func removeLastTile(tiles []domain.Tile, tile domain.Tile) []domain.Tile {
	last := -1
	for index, item := range tiles {
		if item == tile {
			last = index
		}
	}
	if last == -1 {
		return append([]domain.Tile(nil), tiles...)
	}
	removed := make([]domain.Tile, 0, len(tiles)-1)
	removed = append(removed, tiles[:last]...)
	return append(removed, tiles[last+1:]...)
}

func buildWinnerLine(room *domain.Room, result *domain.RoundResult) string {
	if result == nil {
		return "本局结算"
	}
	if result.IsLiuju {
		return "流局"
	}
	winnerNames := make([]string, 0, len(result.WinnerSeats))
	for _, seatIndex := range result.WinnerSeats {
		winnerNames = append(winnerNames, room.Seats[seatIndex].Nickname)
	}
	switch result.PaymentType {
	case "zimo":
		return fmt.Sprintf("%s · 自摸胡", strings.Join(winnerNames, "、"))
	case "qiang_bugang":
		return fmt.Sprintf("%s · 抢补杠胡", strings.Join(winnerNames, "、"))
	default:
		return fmt.Sprintf("%s · 点炮胡", strings.Join(winnerNames, "、"))
	}
}

func multiplierReasonLabel(reason string) string {
	switch reason {
	case "pengpenghu":
		return "碰碰胡"
	case "qi_xiao_dui":
		return "七小对"
	case "hao_hua_qi_dui":
		return "豪华七小对"
	case "shuang_long_qi_dui":
		return "双龙七对"
	case "san_long_qi_dui":
		return "三龙七对"
	case "hun_yi_se":
		return "混一色"
	case "si_xi":
		return "四喜"
	case "san_yuan":
		return "三元"
	case "shisanyao":
		return "十三幺"
	case "tian_hu":
		return "天胡"
	case "di_hu":
		return "地胡"
	case "gang_shang_hua":
		return "杠上开花"
	case "gang_hou_dian_pao":
		return "杠后点炮"
	case "qiang_bugang":
		return "抢补杠胡"
	case "no_hongzhong":
		return "无红中自摸"
	case "hongzhong_zimo":
		return "红中自摸"
	case "four_hongzhong":
		return "四红中自摸"
	case "any_wait":
		return "任意"
	default:
		return "平胡"
	}
}

func roomOccupiedSeats(room *domain.Room) []int {
	seatIndices := make([]int, 0, len(room.Seats))
	for _, seat := range room.Seats {
		if seat.PlayerID == "" {
			continue
		}
		seatIndices = append(seatIndices, seat.SeatIndex)
	}
	return seatIndices
}

func cloneScoreMap(scores map[int]int) map[int]int {
	copied := make(map[int]int, len(scores))
	for seatIndex, score := range scores {
		copied[seatIndex] = score
	}
	return copied
}

func sortMelds(melds [][]domain.Tile) [][]domain.Tile {
	sorted := make([][]domain.Tile, 0, len(melds))
	for _, meld := range melds {
		sorted = append(sorted, sortSettlementTiles(meld))
	}
	return sorted
}

func sortSettlementTiles(tiles []domain.Tile) []domain.Tile {
	sorted := append([]domain.Tile(nil), tiles...)
	sort.SliceStable(sorted, func(i, j int) bool {
		return displayTileKey(sorted[i]) < displayTileKey(sorted[j])
	})
	return sorted
}

func displayTileKey(tile domain.Tile) int {
	switch string(tile) {
	case "东":
		return 300
	case "南":
		return 301
	case "西":
		return 302
	case "北":
		return 303
	case "中":
		return 304
	case "发":
		return 305
	case "白":
		return 306
	}
	code := string(tile)
	if len(code) != 2 {
		return 999
	}
	rank := int(code[0] - '0')
	switch code[1] {
	case 'W':
		return rank
	case 'B':
		return 100 + rank
	case 'T':
		return 200 + rank
	default:
		return 900 + rank
	}
}

func toMeldTileLabels(melds [][]domain.Tile) [][]string {
	labels := make([][]string, 0, len(melds))
	for _, meld := range melds {
		labels = append(labels, toTileLabels(meld))
	}
	return labels
}

func toTileLabels(tiles []domain.Tile) []string {
	labels := make([]string, 0, len(tiles))
	for _, tile := range tiles {
		labels = append(labels, toTileLabel(tile))
	}
	return labels
}

func toOptionalTileLabel(tile domain.Tile) string {
	if tile == "" {
		return ""
	}
	return toTileLabel(tile)
}

func toTileLabel(tile domain.Tile) string {
	code := string(tile)
	if code == "东" || code == "南" || code == "西" || code == "北" || code == "中" || code == "发" || code == "白" {
		return code
	}
	if len(code) != 2 {
		return code
	}
	switch code[1] {
	case 'W':
		return string(code[0]) + "万"
	case 'T':
		return string(code[0]) + "条"
	case 'B':
		return string(code[0]) + "筒"
	default:
		return code
	}
}
