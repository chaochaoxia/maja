package service

import (
	"maja/internal/domain"
	"testing"
)

func TestApplyReactionRejectsStaleWindowID(t *testing.T) {
	svc := NewGameService(nil, nil)
	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseResponding
	round.ReactionWindow = &domain.ReactionWindow{WindowID: "rw-current"}

	err := svc.ValidateReactionWindow(round, "rw-old")
	if err == nil {
		t.Fatal("expected stale window error")
	}
}

func TestValidateReactionCandidateRejectsUnavailableAction(t *testing.T) {
	svc := NewGameService(nil, nil)
	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseResponding
	round.ReactionWindow = &domain.ReactionWindow{
		WindowID: "rw-current",
		CandidateActionsBySeat: map[int][]domain.ActionType{
			0: {domain.ActionPass},
		},
	}

	err := svc.ValidateReactionCandidate(round, 0, domain.ActionHu)
	if err == nil {
		t.Fatal("expected illegal action error")
	}
	if err.Error() != "illegal action" {
		t.Fatalf("expected illegal action error, got %v", err)
	}
}

func TestValidateReactionCandidateAllowsPassWhenSeatHasReactionOptions(t *testing.T) {
	svc := NewGameService(nil, nil)
	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseResponding
	round.ReactionWindow = &domain.ReactionWindow{
		WindowID: "rw-current",
		CandidateActionsBySeat: map[int][]domain.ActionType{
			1: {domain.ActionPong},
		},
	}

	err := svc.ValidateReactionCandidate(round, 1, domain.ActionPass)
	if err != nil {
		t.Fatalf("expected pass to be legal, got %v", err)
	}
}
