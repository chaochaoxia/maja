package engine

import (
    "maja/internal/domain"
    "testing"
)

func TestResolveReactionAllowsMultipleHuWinners(t *testing.T) {
    eng := New()
    round := domain.NewRound(1, 0)
    round.Phase = domain.RoundPhaseResponding
    round.Hands[3] = domain.HandState{DiscardedTiles: []domain.Tile{"2W"}}
    round.ReactionWindow = &domain.ReactionWindow{
        WindowID:        "rw-1",
        SourceSeatIndex: 3,
        Tile:            domain.Tile("2W"),
        CandidateActionsBySeat: map[int][]domain.ActionType{
            1: {domain.ActionHu},
            2: {domain.ActionHu},
        },
        ResponsesBySeat: map[int]domain.ActionType{
            1: domain.ActionHu,
            2: domain.ActionHu,
        },
    }

    err := eng.ResolveReactionWindow(round)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if round.Phase != domain.RoundPhaseSettling {
        t.Fatalf("expected settling phase, got %s", round.Phase)
    }
    if len(round.Result.WinnerSeats) != 2 {
        t.Fatalf("expected 2 winners, got %d", len(round.Result.WinnerSeats))
    }
    if round.Result.WinType != "discard_hu" {
        t.Fatalf("expected win type discard_hu, got %s", round.Result.WinType)
    }
    if round.Result.SourceSeat != 3 {
        t.Fatalf("expected source seat 3, got %d", round.Result.SourceSeat)
    }
    if round.Result.ScoreDeltas[1] != 6 || round.Result.ScoreDeltas[2] != 6 {
        t.Fatalf("expected winners +6/+6, got %#v", round.Result.ScoreDeltas)
    }
    if round.Result.ScoreDeltas[3] != -12 {
        t.Fatalf("expected source seat delta -12, got %d", round.Result.ScoreDeltas[3])
    }
    if round.Result.PaymentType != "multi_hu" {
        t.Fatalf("expected payment type multi_hu, got %s", round.Result.PaymentType)
    }
    if round.Result.BaseScore != 6 {
        t.Fatalf("expected base score 6, got %d", round.Result.BaseScore)
    }
    if round.Result.AppliedMultiplier != 1 {
        t.Fatalf("expected multiplier 1, got %d", round.Result.AppliedMultiplier)
    }
    if round.Result.HuScoreDeltas[1] != 6 || round.Result.HuScoreDeltas[2] != 6 || round.Result.HuScoreDeltas[3] != -12 {
        t.Fatalf("unexpected hu score deltas: %#v", round.Result.HuScoreDeltas)
    }
    if got := len(round.Hands[3].DiscardedTiles); got != 0 {
        t.Fatalf("expected source discard pile empty after hu, got %d", got)
    }
    if round.ReactionWindow != nil {
        t.Fatal("expected reaction window to be cleared after hu settlement")
    }
}
