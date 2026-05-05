package engine

import (
    "maja/internal/domain"
    "testing"
)

func TestResolveReactionAllowsMultipleHuWinners(t *testing.T) {
    eng := New()
    round := domain.NewRound(1, 0)
    round.Phase = domain.RoundPhaseResponding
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
}
