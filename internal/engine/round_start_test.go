package engine

import (
    "maja/internal/domain"
    "testing"
)

func TestStartRoundDealsHandsAndSetsDealerTurn(t *testing.T) {
    eng := New()
    round := domain.NewRound(1, 0)

    err := eng.StartRound(round)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if round.Phase != domain.RoundPhaseActing {
        t.Fatalf("expected acting phase, got %s", round.Phase)
    }
    if len(round.Hands[0].ConcealedTiles) != 14 {
        t.Fatalf("expected dealer to hold 14 tiles, got %d", len(round.Hands[0].ConcealedTiles))
    }
    if len(round.Hands[1].ConcealedTiles) != 13 {
        t.Fatalf("expected non-dealer to hold 13 tiles, got %d", len(round.Hands[1].ConcealedTiles))
    }
}
