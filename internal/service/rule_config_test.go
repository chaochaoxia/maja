package service

import (
	"maja/internal/domain"
	"testing"
)

func TestCreateRoomForUserWithConfigAppliesCustomTimeoutAndRuleConfig(t *testing.T) {
	sessions := NewSessionService()
	svc := NewRoomService(sessions, nil, nil)

	cfg := domain.RoomRuleConfig{
		ActingTimeoutSeconds:    15,
		HongzhongBirdCount:      6,
		DisableNoWildcardDouble: true,
	}
	room, _, ownerToken, err := svc.CreateRoomForUserWithConfig(nil, "房主", 8, "avatar-1", domain.RuleSetHongzhong, cfg, "")
	if err != nil {
		t.Fatalf("CreateRoomForUserWithConfig failed: %v", err)
	}
	if room.RuleConfig.ActingTimeoutSeconds != 15 || room.RuleConfig.HongzhongBirdCount != 6 || !room.RuleConfig.DisableNoWildcardDouble {
		t.Fatalf("unexpected room.RuleConfig: %+v", room.RuleConfig)
	}
	if _, _, _, err := svc.JoinRoom(room.RoomCode, "玩家2"); err != nil {
		t.Fatalf("JoinRoom failed: %v", err)
	}
	round, err := svc.StartMatchByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("StartMatchByToken failed: %v", err)
	}
	if round.EffectiveActingTimeoutSeconds() != 15 {
		t.Fatalf("expected EffectiveActingTimeoutSeconds=15, got %d", round.EffectiveActingTimeoutSeconds())
	}
	if round.EffectiveHongzhongBirdCount() != 6 {
		t.Fatalf("expected EffectiveHongzhongBirdCount=6, got %d", round.EffectiveHongzhongBirdCount())
	}
	timeout := svc.GetRoundTimeout(room.RoomCode)
	if timeout.TimeoutSeconds != 15 {
		t.Fatalf("expected runtime timeout=15s, got %d", timeout.TimeoutSeconds)
	}
}
