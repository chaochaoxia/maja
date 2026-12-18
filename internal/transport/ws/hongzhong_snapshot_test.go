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
	for _, act := range snap.SelfActions {
		if act.Type == string(domain.ActionHu) {
			hasHu = true
		}
		if (act.Type == string(domain.ActionDiscard) || act.Type == string(domain.ActionAnKong)) && act.Tile == "中" {
			t.Fatalf("expected hongzhong to be excluded from discard/an_kong actions, got %+v", act)
		}
	}
	if !hasHu {
		t.Fatalf("expected direct Hu action when holding 4 hongzhong, got %+v", snap.SelfActions)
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
}
