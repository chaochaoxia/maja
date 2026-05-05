package engine

import (
    "maja/internal/domain"
    "maja/internal/rules"
    "testing"
)

func TestSettleSelfDrawAddsThreeAndChargesOthers(t *testing.T) {
    result := settleSelfDraw(2)
    if result.ScoreDeltas[2] != 3 {
        t.Fatalf("expected winner +3, got %d", result.ScoreDeltas[2])
    }
    if result.ScoreDeltas[0] != -1 || result.ScoreDeltas[1] != -1 || result.ScoreDeltas[3] != -1 {
        t.Fatalf("unexpected loser deltas: %#v", result.ScoreDeltas)
    }
}

func TestIsLiujuWhenWallIsEmpty(t *testing.T) {
    round := domain.NewRound(1, 0)
    round.Wall = nil
    if !rules.IsLiuju(round) {
        t.Fatal("expected liuju when wall is empty")
    }
}
