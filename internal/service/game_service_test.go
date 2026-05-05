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
