package service

import (
	"testing"

	"maja/internal/domain"
)

func TestLoginRevokesPreviousSessionToken(t *testing.T) {
	auth := NewAuthService()
	_, token1, err := auth.Register(RegisterInput{
		Username:        "solo_king",
		Password:        "secret123",
		ConfirmPassword: "secret123",
		Nickname:        "雀王",
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, ok := auth.Authenticate(token1); !ok {
		t.Fatalf("expected initial token to authenticate")
	}

	// Second login on another device must revoke token1
	_, token2, err := auth.Login("solo_king", "secret123")
	if err != nil {
		t.Fatalf("second login: %v", err)
	}
	if token2 == token1 {
		t.Fatalf("expected distinct token on new login")
	}
	if _, ok := auth.Authenticate(token1); ok {
		t.Fatalf("expected old token1 to be revoked after new login")
	}
	if _, ok := auth.Authenticate(token2); !ok {
		t.Fatalf("expected new token2 to authenticate")
	}
}

func TestJoinRoomReusesSeatForSameAuthenticatedUser(t *testing.T) {
	auth := NewAuthService()
	user, _, err := auth.Register(RegisterInput{
		Username:        "same_user",
		Password:        "secret123",
		ConfirmPassword: "secret123",
		Nickname:        "阿明",
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	sessions := NewSessionService(nil)
	rooms := NewRoomService(sessions, nil, nil)
	rooms.SetAuthService(auth)
	rooms.SetRoomCodeGenerator(func() string { return "661122" })

	room, ownerPlayerID, _, err := rooms.CreateRoomForUser(&user, user.Nickname, 8, user.Avatar, domain.RuleSetClassic)
	if err != nil {
		t.Fatalf("create room: %v", err)
	}

	// Same authenticated user tries to join the same room again -> must reuse seat 0, not occupy seat 1
	rejoinedRoom, rejoinedPlayerID, rejoinedToken, err := rooms.JoinRoomForUser(&user, room.RoomCode, user.Nickname, user.Avatar)
	if err != nil {
		t.Fatalf("rejoin same room: %v", err)
	}
	if rejoinedPlayerID != ownerPlayerID {
		t.Fatalf("expected same playerID %q, got %q", ownerPlayerID, rejoinedPlayerID)
	}
	if rejoinedToken == "" {
		t.Fatalf("expected non-empty rejoined player token")
	}

	occupied := 0
	for _, seat := range rejoinedRoom.Seats {
		if seat.PlayerID != "" {
			occupied++
		}
	}
	if occupied != 1 {
		t.Fatalf("expected only 1 occupied seat after same-user rejoin, got %d", occupied)
	}
}
