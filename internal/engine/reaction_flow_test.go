package engine

import (
    "maja/internal/domain"
    "testing"
)

func TestDiscardCreatesReactionWindow(t *testing.T) {
    eng := New()
    round := domain.NewRound(1, 0)
    round.Phase = domain.RoundPhaseActing
    round.CurrentTurnSeatIndex = 0
    round.Hands[0] = domain.HandState{ConcealedTiles: []domain.Tile{"5T"}}
    round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "1W"}}

    err := eng.ApplyDiscard(round, 0, domain.Tile("5T"))
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if round.Phase != domain.RoundPhaseResponding {
        t.Fatalf("expected responding phase, got %s", round.Phase)
    }
    if round.ReactionWindow == nil {
        t.Fatal("expected reaction window to be created")
    }
}
