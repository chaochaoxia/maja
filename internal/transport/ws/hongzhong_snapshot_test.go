package ws

import (
	"maja/internal/domain"
	"maja/internal/runtime"
	"testing"
)

func TestBuildTableSnapshotHongzhongWildcardActionsAndBirds(t *testing.T) {
	room := &domain.Room{
		RoomCode:    "HZ0001",
		JoinCode:    "666888",
		RuleSet:     domain.RuleSetHongzhong,
		TotalRounds: 8,
		Seats: [4]domain.Seat{
			{SeatIndex: 0, PlayerID: "p1", Nickname: "你", Online: true, Owner: true},
			{SeatIndex: 1, PlayerID: "p2", Nickname: "林叔", Online: true},
		},
	}

	round := domain.NewRound(1, 0)
	round.RuleSet = domain.RuleSetHongzhong
	round.SetActiveSeatIndices([]int{0, 1})
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 0
	round.Hands[0] = domain.HandState{
		ConcealedTiles: []domain.Tile{"中", "中", "中", "中", "1W", "4W", "7W", "2T", "5T", "8T", "3B", "6B", "9B", "1B"},
		LatestDraw:     "中",
	}
	round.LatestDraw = "中"

	snap, ok := BuildTableSnapshot(room, round, "p1", runtime.TimeoutSnapshot{})
	if !ok {
		t.Fatal("expected snapshot to build")
	}
	if snap.RuleSet != domain.RuleSetHongzhong || snap.WildcardTile != "中" {
		t.Fatalf("expected hongzhong metadata, got ruleSet=%q wildcard=%q", snap.RuleSet, snap.WildcardTile)
	}

	hasHu := false
	hasPass := false
	hasWildDiscard := false
	for _, act := range snap.SelfActions {
		if act.Type == string(domain.ActionHu) {
			hasHu = true
		}
		if act.Type == string(domain.ActionPass) {
			hasPass = true
		}
		if act.Type == string(domain.ActionDiscard) && act.Tile == "中" {
			hasWildDiscard = true
		}
		if (act.Type == string(domain.ActionAnKong) || act.Type == string(domain.ActionBuKong)) && act.Tile == "中" {
			t.Fatalf("expected hongzhong to be excluded from an_kong/bu_kong actions, got %+v", act)
		}
	}
	if !hasHu || !hasPass || !hasWildDiscard {
		t.Fatalf("expected Hu, Pass, and Discard(中) actions when holding 4 hongzhong, got %+v", snap.SelfActions)
	}

	// After player clicks 过 during acting phase, Hu and Pass disappear while Discard stays available.
	round.ActingPromptPassed = true
	afterPassSnap, ok := BuildTableSnapshot(room, round, "p1", runtime.TimeoutSnapshot{})
	if !ok {
		t.Fatal("expected snapshot after pass")
	}
	hasDiscard := false
	for _, act := range afterPassSnap.SelfActions {
		if act.Type == string(domain.ActionHu) || act.Type == string(domain.ActionPass) {
			t.Fatalf("expected Hu and Pass to be hidden after passing acting prompt, got %+v", afterPassSnap.SelfActions)
		}
		if act.Type == string(domain.ActionDiscard) {
			hasDiscard = true
		}
	}
	if !hasDiscard {
		t.Fatalf("expected discard actions to remain available after passing acting prompt, got %+v", afterPassSnap.SelfActions)
	}

	// Verify 8-bird result projection.
	round.Result = &domain.RoundResult{
		WinnerSeats:             []int{0},
		WinType:                 "self_draw_hu",
		PaymentType:             "zimo",
		BonusTile:               "1W",
		BonusTiles:              []domain.Tile{"1W", "2W", "5T", "3T", "9B", "4B", "中", "8W"},
		BonusHitTiles:           []domain.Tile{"1W", "5T", "9B", "中"},
		BonusTileSource:         "wall",
		AppliedMultiplier:       2,
		AppliedMultiplierReason: "no_hongzhong",
		ScoreDeltas:             map[int]int{0: 10, 1: -10},
		HuScoreDeltas:           map[int]int{0: 10, 1: -10},
	}
	settledSnap, ok := BuildTableSnapshot(room, round, "p1", runtime.TimeoutSnapshot{})
	if !ok || settledSnap.RoundResult == nil {
		t.Fatal("expected settled snapshot")
	}
	if len(settledSnap.RoundResult.BonusTiles) != 8 || len(settledSnap.RoundResult.BonusHitTiles) != 4 {
		t.Fatalf("expected 8 bonusTiles and 4 hits, got %+v", settledSnap.RoundResult)
	}
	if settledSnap.RoundResult.PatternLabel != "无红中自摸" || settledSnap.RoundResult.MultiplierLabel != "2倍" {
		t.Fatalf("unexpected labels: %+v", settledSnap.RoundResult)
	}

	// Verify 14-tile acting turn exposes discardWaits with 任意.
	roundWait := domain.NewRound(1, 0)
	roundWait.RuleSet = domain.RuleSetHongzhong
	roundWait.SetActiveSeatIndices([]int{0, 1})
	roundWait.Phase = domain.RoundPhaseActing
	roundWait.CurrentTurnSeatIndex = 0
	roundWait.Hands[0] = domain.HandState{
		ConcealedTiles: []domain.Tile{"1W", "2W", "3W", "4T", "5T", "6T", "7B", "8B", "9B", "2B", "2B", "2B", "中", "9T"},
		LatestDraw:     "9T",
	}
	waitSnap, ok := BuildTableSnapshot(room, roundWait, "p1", runtime.TimeoutSnapshot{})
	if !ok {
		t.Fatal("expected snapshot for discardWaits")
	}
	if got := waitSnap.DiscardWaits["9条"]; len(got) != 1 || got[0].Tile != "任意" {
		t.Fatalf("expected discardWaits[9条] to be 任意, got %+v", waitSnap.DiscardWaits)
	}
}
