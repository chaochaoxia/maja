package service

import (
	"maja/internal/domain"
	"maja/internal/engine"
	"testing"
)

func TestCreateRoomWithHongzhongRuleSetAndTimeoutSkipsHongzhong(t *testing.T) {
	sessions := NewSessionService()
	svc := NewRoomService(sessions, nil, nil)

	room, _, _, err := svc.CreateRoomWithOptions("房主", 8, "avatar-1", domain.RuleSetHongzhong)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	if room.RuleSet != domain.RuleSetHongzhong {
		t.Fatalf("expected room ruleSet hongzhong, got %q", room.RuleSet)
	}

	if _, _, _, err := svc.CreateRoomWithOptions("房主", 8, "", domain.RuleSet("unknown")); err == nil {
		t.Fatal("expected error for invalid ruleSet")
	}

	soloRoom, _, _, err := svc.CreateSoloMatchWithOptions("单人", 4, "", domain.RuleSetHongzhong)
	if err != nil {
		t.Fatalf("unexpected solo hongzhong error: %v", err)
	}
	round := svc.runtimes.GetOrCreate(soloRoom.RoomCode).SnapshotRound()
	if round == nil || !round.IsHongzhong() {
		t.Fatalf("expected active round with hongzhong ruleSet, got %+v", round)
	}

	// Put hongzhong at index 0 and ensure timeout auto-discard skips it.
	if _, _, err := svc.runtimes.GetOrCreate(soloRoom.RoomCode).MutateCurrentRound(func(current *domain.RoundState) error {
		current.Hands[0].ConcealedTiles = []domain.Tile{engine.HongzhongTile, "3W", "4T", "5B"}
		current.Phase = domain.RoundPhaseActing
		current.CurrentTurnSeatIndex = 0
		return nil
	}, svc.nextTimeoutPlan); err != nil {
		t.Fatalf("mutate failed: %v", err)
	}

	if err := svc.ProcessRoundTimeout(soloRoom.RoomCode); err != nil {
		t.Fatalf("unexpected timeout error: %v", err)
	}
	after := svc.runtimes.GetOrCreate(soloRoom.RoomCode).SnapshotRound()
	if after.LatestDiscard != "3W" {
		t.Fatalf("expected timeout auto-discard to skip hongzhong and discard 3W, got %q", after.LatestDiscard)
	}
}

func TestActingPhasePassDismissesSelfDrawHuAndAllowsDiscard(t *testing.T) {
	sessions := NewSessionService()
	svc := NewRoomService(sessions, nil, nil)

	soloRoom, playerID, _, err := svc.CreateSoloMatchWithOptions("单人", 4, "", domain.RuleSetHongzhong)
	if err != nil {
		t.Fatalf("unexpected solo hongzhong error: %v", err)
	}

	if _, _, err := svc.runtimes.GetOrCreate(soloRoom.RoomCode).MutateCurrentRound(func(current *domain.RoundState) error {
		current.Hands[0].ConcealedTiles = []domain.Tile{"中", "中", "中", "中", "1W", "4W", "7W", "2T", "5T", "8T", "3B", "6B", "9B", "1B"}
		current.Hands[0].LatestDraw = "中"
		current.LatestDraw = "中"
		current.Phase = domain.RoundPhaseActing
		current.CurrentTurnSeatIndex = 0
		return nil
	}, svc.nextTimeoutPlan); err != nil {
		t.Fatalf("mutate failed: %v", err)
	}

	roundAfterPass, _, err := svc.ApplyPlayerAction(soloRoom.RoomCode, playerID, PlayerActionInput{
		Action: domain.ActionPass,
	})
	if err != nil {
		t.Fatalf("expected pass during acting phase to succeed, got %v", err)
	}
	if !roundAfterPass.ActingPromptPassed || roundAfterPass.Phase != domain.RoundPhaseActing {
		t.Fatalf("expected ActingPromptPassed=true in acting phase, got passed=%v phase=%s", roundAfterPass.ActingPromptPassed, roundAfterPass.Phase)
	}

	roundAfterDiscard, _, err := svc.ApplyPlayerAction(soloRoom.RoomCode, playerID, PlayerActionInput{
		Action: domain.ActionDiscard,
		Tile:   "1W",
	})
	if err != nil {
		t.Fatalf("expected discard after pass to succeed, got %v", err)
	}
	if roundAfterDiscard.ActingPromptPassed {
		t.Fatal("expected ActingPromptPassed to reset after discard")
	}
}
