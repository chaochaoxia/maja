package service

import (
	"maja/internal/domain"
	"testing"
)

func TestRoomServiceAssignsUniqueRandomAvatarsWhenUnselected(t *testing.T) {
	sessions := NewSessionService()
	svc := NewRoomService(sessions, nil, nil)

	room, _, _, err := svc.CreateRoom("房主", 8)
	if err != nil {
		t.Fatalf("create room error: %v", err)
	}
	if !domain.IsValidAvatarID(room.Seats[0].Avatar) {
		t.Fatalf("expected valid random avatar for owner, got %q", room.Seats[0].Avatar)
	}

	seen := map[string]bool{room.Seats[0].Avatar: true}
	for _, name := range []string{"玩家二", "玩家三", "玩家四"} {
		joinedRoom, _, _, err := svc.JoinRoom(room.RoomCode, name)
		if err != nil {
			t.Fatalf("join %s error: %v", name, err)
		}
		room = joinedRoom
	}

	for i, seat := range room.Seats {
		if !domain.IsValidAvatarID(seat.Avatar) {
			t.Fatalf("seat %d has invalid avatar %q", i, seat.Avatar)
		}
		if i > 0 && seen[seat.Avatar] {
			t.Fatalf("duplicate avatar %q assigned across seats: %+v", seat.Avatar, room.Seats)
		}
		seen[seat.Avatar] = true
	}
}

func TestRoomServiceRejectsDuplicateAvatarSelectionAndAllowsSwitching(t *testing.T) {
	sessions := NewSessionService()
	svc := NewRoomService(sessions, nil, nil)

	room, _, ownerToken, err := svc.CreateRoomWithAvatar("房主", 8, "avatar-1")
	if err != nil {
		t.Fatalf("create room with avatar error: %v", err)
	}
	if room.Seats[0].Avatar != "avatar-1" {
		t.Fatalf("expected avatar-1, got %q", room.Seats[0].Avatar)
	}

	// Joining with already-taken avatar must fail
	if _, _, _, err := svc.JoinRoomWithAvatar(room.RoomCode, "林叔", "avatar-1"); err == nil {
		t.Fatal("expected error when joining with taken avatar")
	}

	// Joining with an available avatar succeeds
	room, _, p2Token, err := svc.JoinRoomWithAvatar(room.RoomCode, "林叔", "avatar-2")
	if err != nil {
		t.Fatalf("join room with available avatar error: %v", err)
	}
	if room.Seats[1].Avatar != "avatar-2" {
		t.Fatalf("expected avatar-2, got %q", room.Seats[1].Avatar)
	}

	// Player 2 cannot switch to owner's avatar-1
	if _, err := svc.SelectAvatarByToken(room.RoomCode, p2Token, "avatar-1"); err == nil {
		t.Fatal("expected error when switching to taken avatar")
	}

	// Player 2 can switch to unused avatar-5
	updated, err := svc.SelectAvatarByToken(room.RoomCode, p2Token, "avatar-5")
	if err != nil {
		t.Fatalf("switch to unused avatar error: %v", err)
	}
	if updated.Seats[1].Avatar != "avatar-5" {
		t.Fatalf("expected avatar-5, got %q", updated.Seats[1].Avatar)
	}

	// Now owner can take avatar-2 since player 2 released it
	updated, err = svc.SelectAvatarByToken(room.RoomCode, ownerToken, "avatar-2")
	if err != nil {
		t.Fatalf("owner switch to released avatar-2 error: %v", err)
	}
	if updated.Seats[0].Avatar != "avatar-2" {
		t.Fatalf("expected owner avatar-2, got %q", updated.Seats[0].Avatar)
	}
}

func TestRoomServiceAllowsSelectingEmptySeatBeforeMatchStarts(t *testing.T) {
	sessions := NewSessionService()
	svc := NewRoomService(sessions, nil, nil)

	room, _, ownerToken, err := svc.CreateRoomWithAvatar("房主", 8, "avatar-3")
	if err != nil {
		t.Fatalf("create room error: %v", err)
	}
	room, _, p2Token, err := svc.JoinRoomWithAvatar(room.RoomCode, "林叔", "avatar-4")
	if err != nil {
		t.Fatalf("join room error: %v", err)
	}

	// Player 2 moves from seat 1 to empty seat 3
	updated, err := svc.SelectSeatByToken(room.RoomCode, p2Token, 3)
	if err != nil {
		t.Fatalf("select empty seat 3 error: %v", err)
	}
	if updated.Seats[1].PlayerID != "" {
		t.Fatalf("expected old seat 1 to be empty, got %+v", updated.Seats[1])
	}
	if updated.Seats[3].Nickname != "林叔" || updated.Seats[3].Avatar != "avatar-4" || updated.Seats[3].SeatIndex != 3 {
		t.Fatalf("expected 林叔 with avatar-4 in seat 3, got %+v", updated.Seats[3])
	}

	// Owner cannot move into occupied seat 3
	if _, err := svc.SelectSeatByToken(room.RoomCode, ownerToken, 3); err == nil {
		t.Fatal("expected error when moving into occupied seat")
	}

	// Owner moves from seat 0 to seat 2 and starts match
	updated, err = svc.SelectSeatByToken(room.RoomCode, ownerToken, 2)
	if err != nil {
		t.Fatalf("owner select seat 2 error: %v", err)
	}
	if !updated.Seats[2].Owner || updated.Seats[2].Nickname != "房主" {
		t.Fatalf("expected owner preserved at seat 2, got %+v", updated.Seats[2])
	}

	if _, err := svc.StartMatchByToken(room.RoomCode, ownerToken); err != nil {
		t.Fatalf("start match after seat swap error: %v", err)
	}

	// Seat & avatar selection blocked after match started
	if _, err := svc.SelectSeatByToken(room.RoomCode, p2Token, 0); err == nil {
		t.Fatal("expected seat switch rejected after match started")
	}
	if _, err := svc.SelectAvatarByToken(room.RoomCode, p2Token, "avatar-8"); err == nil {
		t.Fatal("expected avatar switch rejected after match started")
	}
}
