package engine

import (
	"maja/internal/domain"
	"testing"
)

func TestHongzhongStartRoundUses112TilesWithoutOtherHonors(t *testing.T) {
	eng := New()
	round := domain.NewRound(1, 0)
	round.RuleSet = domain.RuleSetHongzhong

	if err := eng.StartRound(round); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	total := len(round.Wall)
	hongzhongCount := 0
	forbidden := map[domain.Tile]bool{"东": true, "南": true, "西": true, "北": true, "发": true, "白": true}
	checkTile := func(tile domain.Tile) {
		if forbidden[tile] {
			t.Fatalf("unexpected forbidden honor tile %q in hongzhong wall", tile)
		}
		if tile == HongzhongTile {
			hongzhongCount++
		}
	}

	for _, tile := range round.Wall {
		checkTile(tile)
	}
	for seat := 0; seat < 4; seat++ {
		total += len(round.Hands[seat].ConcealedTiles)
		for _, tile := range round.Hands[seat].ConcealedTiles {
			checkTile(tile)
		}
	}

	if total != 112 {
		t.Fatalf("expected 112 total tiles in hongzhong mode, got %d", total)
	}
	if hongzhongCount != 4 {
		t.Fatalf("expected exactly 4 hongzhong tiles, got %d", hongzhongCount)
	}
	if round.RemainingTileCount != 59 {
		t.Fatalf("expected 59 remaining wall tiles for 4 players, got %d", round.RemainingTileCount)
	}
}

func TestHongzhongCanHuWildcardCases(t *testing.T) {
	cases := []struct {
		name      string
		hand      domain.HandState
		wantWin   bool
	}{
		{
			name: "edge sequence 8W 9W with hongzhong as 7W",
			hand: domain.HandState{
				ConcealedTiles: []domain.Tile{"1W", "2W", "3W", "4T", "5T", "6T", "2B", "2B", "2B", "8W", "9W", "中", "5B", "5B"},
			},
			wantWin: true,
		},
		{
			name: "gap sequence 1W 3W with hongzhong as 2W",
			hand: domain.HandState{
				ConcealedTiles: []domain.Tile{"1W", "3W", "中", "4T", "5T", "6T", "2B", "2B", "2B", "7B", "8B", "9B", "5B", "5B"},
			},
			wantWin: true,
		},
		{
			name: "two hongzhong as pair",
			hand: domain.HandState{
				ConcealedTiles: []domain.Tile{"1W", "2W", "3W", "4T", "5T", "6T", "2B", "2B", "2B", "7B", "8B", "9B", "中", "中"},
			},
			wantWin: true,
		},
		{
			name: "seven pairs with two hongzhong wildcards",
			hand: domain.HandState{
				ConcealedTiles: []domain.Tile{"1W", "1W", "3W", "3W", "5T", "5T", "7T", "7T", "2B", "2B", "4B", "9B", "中", "中"},
			},
			wantWin: true,
		},
		{
			name: "long qi dui without wildcards",
			hand: domain.HandState{
				ConcealedTiles: []domain.Tile{"3W", "3W", "5W", "5W", "6W", "6W", "1B", "1B", "2T", "2T", "3T", "3T", "3T", "3T"},
			},
			wantWin: true,
		},
		{
			name: "shuang long qi dui without wildcards",
			hand: domain.HandState{
				ConcealedTiles: []domain.Tile{"3W", "3W", "3W", "3W", "5W", "5W", "5W", "5W", "6W", "6W", "1B", "1B", "2T", "2T"},
			},
			wantWin: true,
		},
		{
			name: "shuang long qi dui with one hongzhong wildcard",
			hand: domain.HandState{
				ConcealedTiles: []domain.Tile{"3W", "3W", "3W", "3W", "5W", "5W", "5W", "6W", "6W", "1B", "1B", "2T", "2T", "中"},
			},
			wantWin: true,
		},
		{
			name: "four hongzhong instant win even with disconnected tiles",
			hand: domain.HandState{
				ConcealedTiles: []domain.Tile{"中", "中", "中", "中", "1W", "4W", "7W", "2T", "5T", "8T", "3B", "6B", "9B", "1B"},
			},
			wantWin: true,
		},
		{
			name: "non winning hand with one hongzhong",
			hand: domain.HandState{
				ConcealedTiles: []domain.Tile{"中", "1W", "4W", "7W", "2T", "5T", "8T", "3B", "6B", "9B", "1B", "5B", "9W", "2W"},
			},
			wantWin: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CanHuWithRuleSet(domain.RuleSetHongzhong, tc.hand, "", true)
			if got != tc.wantWin {
				t.Fatalf("expected %v, got %v", tc.wantWin, got)
			}
		})
	}
}

func TestHongzhongAllowsDiscardWithoutPongOrKongAndForbidsSelfKong(t *testing.T) {
	eng := New()
	round := domain.NewRound(1, 0)
	round.RuleSet = domain.RuleSetHongzhong
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 0
	round.Wall = []domain.Tile{"9T", "8T"}
	round.RemainingTileCount = len(round.Wall)
	round.Hands[0] = domain.HandState{
		ConcealedTiles: []domain.Tile{"中", "中", "中", "中", "1W", "2W", "3W", "4T", "5T", "6T", "7B", "8B", "9B", "2B"},
		Melds:          [][]domain.Tile{{"中", "中", "中"}},
	}
	// Opponent holds 3 hongzhong — still must NOT be able to Pong or MingKong a discarded hongzhong.
	round.Hands[1] = domain.HandState{
		ConcealedTiles: []domain.Tile{"中", "中", "中", "1W", "2W", "3W", "4T", "5T", "6T", "7B", "8B", "9B", "5B"},
	}

	if err := eng.ApplyAnKong(round, 0, HongzhongTile); err == nil {
		t.Fatal("expected error when an-konging hongzhong")
	}
	if err := eng.ApplyBuKong(round, 0, HongzhongTile); err == nil {
		t.Fatal("expected error when bu-konging hongzhong")
	}
	if err := eng.ApplyDiscard(round, 0, HongzhongTile); err != nil {
		t.Fatalf("expected discarding hongzhong to succeed, got %v", err)
	}
	if round.ReactionWindow != nil {
		t.Fatalf("expected no pong/ming_kong reaction window for discarded hongzhong, got %+v", round.ReactionWindow)
	}
	if round.LatestDiscard != HongzhongTile {
		t.Fatalf("expected latest discard to be hongzhong, got %q", round.LatestDiscard)
	}
}

func TestHongzhongOnlyAllowsSelfDrawHuNoDiscardHuNoQiangBuGang(t *testing.T) {
	eng := New()
	round := domain.NewRound(1, 0)
	round.RuleSet = domain.RuleSetHongzhong
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 0
	round.Wall = []domain.Tile{"9T", "8T", "7T"}
	round.RemainingTileCount = len(round.Wall)
	round.Hands[0] = domain.HandState{
		ConcealedTiles: []domain.Tile{"5B", "1W", "2W", "3W"},
		Melds:          [][]domain.Tile{{"2T", "2T", "2T"}, {"3T", "3T", "3T"}, {"4T", "4T", "4T"}},
	}
	// Seat 1 is in Tenpai waiting on 5B (would win on discard in classic mode).
	round.Hands[1] = domain.HandState{
		ConcealedTiles: []domain.Tile{"5B", "1W", "2W", "3W", "4T", "5T", "6T", "7B", "8B", "9B", "2B", "3B", "4B"},
	}

	if err := eng.ApplyDiscard(round, 0, "5B"); err != nil {
		t.Fatalf("unexpected discard error: %v", err)
	}
	if round.ReactionWindow != nil {
		t.Fatalf("expected no discard Hu reaction window in hongzhong mode, got %+v", round.ReactionWindow)
	}

	// Now test BuKong: no Qiang Bu Gang reaction window in hongzhong mode.
	round2 := domain.NewRound(1, 0)
	round2.RuleSet = domain.RuleSetHongzhong
	round2.Phase = domain.RoundPhaseActing
	round2.CurrentTurnSeatIndex = 0
	round2.Wall = []domain.Tile{"9T", "8T"}
	round2.RemainingTileCount = len(round2.Wall)
	round2.Hands[0] = domain.HandState{
		ConcealedTiles: []domain.Tile{"5B", "1W"},
		Melds:          [][]domain.Tile{{"5B", "5B", "5B"}, {"2T", "2T", "2T"}, {"3T", "3T", "3T"}, {"4T", "4T", "4T"}},
	}
	round2.Hands[1] = domain.HandState{
		ConcealedTiles: []domain.Tile{"5B", "1W", "2W", "3W", "4T", "5T", "6T", "7B", "8B", "9B", "2B", "3B", "4B"},
	}
	if err := eng.ApplyBuKong(round2, 0, "5B"); err != nil {
		t.Fatalf("unexpected bu-kong error: %v", err)
	}
	if round2.ReactionWindow != nil || round2.Phase != domain.RoundPhaseActing {
		t.Fatalf("expected immediate bu-kong without qiang-bugang window, got phase=%s window=%+v", round2.Phase, round2.ReactionWindow)
	}
}

func TestHongzhongDisablesFollowDealer(t *testing.T) {
	eng := New()
	round := domain.NewRound(1, 0)
	round.RuleSet = domain.RuleSetHongzhong
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 0
	round.Wall = []domain.Tile{"1B", "2B", "3B", "4B", "5B", "6B"}
	round.RemainingTileCount = len(round.Wall)
	for seat := 0; seat < 4; seat++ {
		round.Hands[seat] = domain.HandState{ConcealedTiles: []domain.Tile{"3W", "7T"}}
	}

	for seat := 0; seat < 4; seat++ {
		if err := eng.ApplyDiscard(round, seat, "3W"); err != nil {
			t.Fatalf("seat %d discard failed: %v", seat, err)
		}
	}
	if len(round.PendingFollowDealerScoreDeltas) != 0 {
		t.Fatalf("expected no follow-dealer deltas in hongzhong mode, got %+v", round.PendingFollowDealerScoreDeltas)
	}
}

func TestHongzhongSelfDrawHuScoringAnd8Birds(t *testing.T) {
	eng := New()

	// Case 1: With Hongzhong (even All Triplets big hand -> still 1x!), 8 wall birds with 4 hits (1W, 5T, 9B, 中).
	roundWithWild := domain.NewRound(1, 0)
	roundWithWild.RuleSet = domain.RuleSetHongzhong
	roundWithWild.Phase = domain.RoundPhaseActing
	roundWithWild.CurrentTurnSeatIndex = 0
	// Tail 8 tiles are popped from the end of Wall: 4 hits (1W, 5T, 9B, 中) + 4 misses (2W, 3T, 4B, 8W).
	roundWithWild.Wall = []domain.Tile{"7W", "2W", "3T", "4B", "8W", "1W", "5T", "9B", "中"}
	roundWithWild.RemainingTileCount = len(roundWithWild.Wall)
	roundWithWild.Hands[0] = domain.HandState{
		ConcealedTiles: []domain.Tile{"2W", "2W", "2W", "3W", "3W", "3W", "4W", "4W", "4W", "6W", "6W", "6W", "7W", "中"},
		LatestDraw:     "中",
	}
	roundWithWild.LatestDraw = "中"

	if err := eng.ApplySelfDrawHu(roundWithWild, 0); err != nil {
		t.Fatalf("unexpected self-draw error: %v", err)
	}
	res := roundWithWild.Result
	if res == nil {
		t.Fatal("expected non-nil result")
	}
	if res.AppliedMultiplier != 1 {
		t.Fatalf("expected 1x with hongzhong even on big hand, got %dx (%s)", res.AppliedMultiplier, res.AppliedMultiplierReason)
	}
	if len(res.BonusTiles) != 8 || len(res.BonusHitTiles) != 4 || res.BonusTileSource != "wall" {
		t.Fatalf("expected 8 wall birds with 4 hits, got total=%d hits=%d source=%s", len(res.BonusTiles), len(res.BonusHitTiles), res.BonusTileSource)
	}
	// base = 1 + 4 = 5, multiplier = 1 => each payer pays 5, winner +15.
	if res.ScoreDeltas[0] != 15 || res.ScoreDeltas[1] != -5 {
		t.Fatalf("expected +15/-5 score deltas, got %+v", res.ScoreDeltas)
	}

	// Case 2: Without Hongzhong (hard Zimo -> 2x!), same 4 hits => (1 + 4) * 2 = 10 per payer, winner +30.
	roundHard := domain.NewRound(1, 0)
	roundHard.RuleSet = domain.RuleSetHongzhong
	roundHard.Phase = domain.RoundPhaseActing
	roundHard.CurrentTurnSeatIndex = 0
	roundHard.Wall = []domain.Tile{"2W", "3T", "4B", "8W", "1W", "5T", "9B", "中"}
	roundHard.RemainingTileCount = len(roundHard.Wall)
	roundHard.Hands[0] = domain.HandState{
		ConcealedTiles: []domain.Tile{"1W", "2W", "3W", "4T", "5T", "6T", "7B", "8B", "9B", "2B", "2B", "2B", "5W", "5W"},
		LatestDraw:     "5W",
	}
	roundHard.LatestDraw = "5W"

	if err := eng.ApplySelfDrawHu(roundHard, 0); err != nil {
		t.Fatalf("unexpected hard zimo error: %v", err)
	}
	resHard := roundHard.Result
	if resHard.AppliedMultiplier != 2 || resHard.AppliedMultiplierReason != "no_hongzhong" {
		t.Fatalf("expected 2x no_hongzhong, got %dx (%s)", resHard.AppliedMultiplier, resHard.AppliedMultiplierReason)
	}
	if resHard.ScoreDeltas[0] != 30 || resHard.ScoreDeltas[1] != -10 {
		t.Fatalf("expected +30/-10 score deltas, got %+v", resHard.ScoreDeltas)
	}

	// Case 3: Fewer than 8 tiles left in wall -> draws 8 birds from fresh 112-tile deck.
	roundFresh := domain.NewRound(1, 0)
	roundFresh.RuleSet = domain.RuleSetHongzhong
	roundFresh.Phase = domain.RoundPhaseActing
	roundFresh.CurrentTurnSeatIndex = 0
	roundFresh.Wall = []domain.Tile{"2W", "3W"}
	roundFresh.RemainingTileCount = 2
	roundFresh.Hands[0] = domain.HandState{
		ConcealedTiles: []domain.Tile{"中", "中", "中", "中", "1W", "4W", "7W", "2T", "5T", "8T", "3B", "6B", "9B", "1B"},
		LatestDraw:     "中",
	}
	roundFresh.LatestDraw = "中"

	if err := eng.ApplySelfDrawHu(roundFresh, 0); err != nil {
		t.Fatalf("unexpected 4-hongzhong hu error: %v", err)
	}
	if len(roundFresh.Result.BonusTiles) != 8 || roundFresh.Result.BonusTileSource != "fresh_deck" {
		t.Fatalf("expected 8 birds from fresh_deck, got len=%d source=%s", len(roundFresh.Result.BonusTiles), roundFresh.Result.BonusTileSource)
	}
}

func TestHongzhongListWaitsShowsAnyWhenWaitingAll28Tiles(t *testing.T) {
	round := domain.NewRound(1, 0)
	round.RuleSet = domain.RuleSetHongzhong
	// 4 complete melds + 1 lone hongzhong => ANY of the 28 tiles completes the pair and wins!
	round.Hands[0] = domain.HandState{
		ConcealedTiles: []domain.Tile{"1W", "2W", "3W", "4T", "5T", "6T", "7B", "8B", "9B", "2B", "2B", "2B", "中"},
	}

	waits := ListWaits(round, 0)
	if len(waits) != 1 || waits[0].Tile != AnyWaitTile {
		t.Fatalf("expected single '任意' wait, got %+v", waits)
	}

	// Regular Tenpai without hongzhong: waiting on 1W, 4W (2x) and 中 (1x), no East/South/West/North/Fa/Bai.
	round2 := domain.NewRound(1, 0)
	round2.RuleSet = domain.RuleSetHongzhong
	round2.Hands[0] = domain.HandState{
		ConcealedTiles: []domain.Tile{"2W", "3W", "4T", "5T", "6T", "7B", "8B", "9B", "2B", "2B", "2B", "5B", "5B"},
	}
	waits2 := ListWaits(round2, 0)
	if len(waits2) != 3 {
		t.Fatalf("expected 3 waits (1W, 4W, 中), got %+v", waits2)
	}
	for _, w := range waits2 {
		if w.Tile == HongzhongTile && w.Multiplier != 1 {
			t.Fatalf("expected 1x for waiting on hongzhong, got %+v", w)
		}
		if w.Tile != HongzhongTile && w.Multiplier != 2 {
			t.Fatalf("expected 2x for hard wait %s, got %+v", w.Tile, w)
		}
	}
}

func TestHongzhongListDiscardWaitsOnActingTurn(t *testing.T) {
	round := domain.NewRound(1, 0)
	round.RuleSet = domain.RuleSetHongzhong
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 0
	// 14 tiles: discarding 9T leaves 4 melds + 1 hongzhong -> waits on 任意!
	round.Hands[0] = domain.HandState{
		ConcealedTiles: []domain.Tile{"1W", "2W", "3W", "4T", "5T", "6T", "7B", "8B", "9B", "2B", "2B", "2B", "中", "9T"},
		LatestDraw:     "9T",
	}

	discardWaits := ListDiscardWaits(round, 0)
	if len(discardWaits) == 0 {
		t.Fatal("expected non-empty discardWaits on 14-tile acting turn")
	}
	waitsAfter9T := discardWaits["9T"]
	if len(waitsAfter9T) != 1 || waitsAfter9T[0].Tile != AnyWaitTile {
		t.Fatalf("expected discarding 9T to wait on 任意, got %+v", waitsAfter9T)
	}
	// Discarding hongzhong leaves 9T single wait (2x hard zimo).
	waitsAfterWild := discardWaits[HongzhongTile]
	if len(waitsAfterWild) != 2 {
		t.Fatalf("expected discarding hongzhong to wait on 9T (2x) and 中 (1x), got %+v", waitsAfterWild)
	}
}
