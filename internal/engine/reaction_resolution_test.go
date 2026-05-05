package engine

import (
    "maja/internal/domain"
    "testing"
)

func TestResolveReactionChoosesPongWhenNoHigherPriorityExists(t *testing.T) {
    eng := New()
    round := domain.NewRound(1, 0)
    round.Phase = domain.RoundPhaseResponding
    round.ReactionWindow = &domain.ReactionWindow{
        WindowID:        "rw-1",
        SourceSeatIndex: 0,
        Tile:            domain.Tile("5T"),
        CandidateActionsBySeat: map[int][]domain.ActionType{
            1: {domain.ActionPong},
        },
        ResponsesBySeat: map[int]domain.ActionType{},
    }

    err := eng.ApplyReaction(round, 1, "rw-1", domain.ActionPong)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if round.CurrentTurnSeatIndex != 1 {
        t.Fatalf("expected turn to move to seat 1, got %d", round.CurrentTurnSeatIndex)
    }
    if round.Phase != domain.RoundPhaseActing {
        t.Fatalf("expected acting phase, got %s", round.Phase)
    }
}
