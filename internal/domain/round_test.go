package domain

import "testing"

func TestNewRoundStartsInDealingPhase(t *testing.T) {
    round := NewRound(1, 0)
    if round.Phase != RoundPhaseDealing {
        t.Fatalf("expected dealing, got %s", round.Phase)
    }
    if round.CurrentTurnSeatIndex != 0 {
        t.Fatalf("expected dealer seat 0, got %d", round.CurrentTurnSeatIndex)
    }
}
