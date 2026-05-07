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
	if round.ActiveSeatCount() != 4 {
		t.Fatalf("expected default active seat count 4, got %d", round.ActiveSeatCount())
	}
}

func TestSetActiveSeatIndicesOverridesRoundParticipants(t *testing.T) {
	round := NewRound(1, 2)
	round.SetActiveSeatIndices([]int{0, 2})

	activeSeatIndices := round.GetActiveSeatIndices()
	if len(activeSeatIndices) != 2 {
		t.Fatalf("expected 2 active seats, got %d", len(activeSeatIndices))
	}
	if activeSeatIndices[0] != 0 || activeSeatIndices[1] != 2 {
		t.Fatalf("expected active seats [0 2], got %v", activeSeatIndices)
	}
}
