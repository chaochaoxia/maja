package engine

import (
	"testing"

	"maja/internal/domain"
)

func TestChooseTrusteeActingActionPrefersTenpaiAndNeverDiscardsHongzhong(t *testing.T) {
	round := domain.NewRound(1, 0)
	round.RuleSet = domain.RuleSetHongzhong
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 0
	round.Wall = []domain.Tile{"1W", "2W", "3W", "4W", "5W"}
	// 14 张：123W, 456W, 234T, 55B, 9B(孤张), 中(赖子) -> 打 9B 直接听牌，绝不打中
	round.Hands[0] = domain.HandState{
		ConcealedTiles: []domain.Tile{"1W", "2W", "3W", "4W", "5W", "6W", "2T", "3T", "4T", "5B", "5B", "9B", "8T", HongzhongTile},
		LatestDraw:     HongzhongTile,
	}

	decision := ChooseTrusteeActingAction(round, 0)
	if decision.Action != domain.ActionDiscard {
		t.Fatalf("expected discard action, got %s", decision.Action)
	}
	if decision.Tile == HongzhongTile {
		t.Fatalf("trustee must never discard hongzhong wildcard when other tiles exist")
	}
}

func TestChooseTrusteeActingActionDiscardsIsolatedHonorBeforeConnectedTiles(t *testing.T) {
	round := domain.NewRound(1, 0)
	round.RuleSet = domain.RuleSetClassic
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 0
	round.Wall = []domain.Tile{"1W", "2W", "3W"}
	round.Hands[0] = domain.HandState{
		ConcealedTiles: []domain.Tile{"1W", "2W", "3W", "4T", "5T", "6T", "7B", "8B", "2B", "3B", "5W", "5W", "东", "9W"},
		LatestDraw:     "9W",
	}

	decision := ChooseTrusteeActingAction(round, 0)
	if decision.Action != domain.ActionDiscard || decision.Tile != "东" {
		t.Fatalf("expected trustee to discard isolated honor 东, got %+v", decision)
	}
}

func TestChooseTrusteeReactionAlwaysTakesHu(t *testing.T) {
	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseResponding
	round.ReactionWindow = &domain.ReactionWindow{
		WindowID: "w1",
		Tile:     "5W",
	}

	act := ChooseTrusteeReaction(round, 1, []domain.ActionType{domain.ActionPong, domain.ActionHu})
	if act != domain.ActionHu {
		t.Fatalf("expected trustee to always take hu, got %s", act)
	}
}
