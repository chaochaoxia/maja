package service

import (
	"testing"

	"maja/internal/domain"
)

type recordingPushHub struct {
	online map[string]bool
	events []struct {
		userID string
		evType string
	}
}

func (h *recordingPushHub) IsUserOnline(userID string) bool { return h.online[userID] }
func (h *recordingPushHub) PushToUser(userID string, eventType string, _ any) {
	h.events = append(h.events, struct {
		userID string
		evType string
	}{userID: userID, evType: eventType})
}

func TestSocialFriendsDMAndRoomInviteGuards(t *testing.T) {
	auth := NewAuthService()
	u1, _, err := auth.Register(RegisterInput{Username: "alice01", Password: "password1", ConfirmPassword: "password1", Nickname: "爱丽丝"})
	if err != nil {
		t.Fatalf("register u1: %v", err)
	}
	u2, _, err := auth.Register(RegisterInput{Username: "bob0002", Password: "password1", ConfirmPassword: "password1", Nickname: "鲍勃"})
	if err != nil {
		t.Fatalf("register u2: %v", err)
	}
	if len(u1.FriendCode) != 6 || len(u2.FriendCode) != 6 || u1.FriendCode == u2.FriendCode {
		t.Fatalf("expected distinct 6-digit friend codes, got %q and %q", u1.FriendCode, u2.FriendCode)
	}

	// Username availability check
	if ok, _ := auth.CheckUsernameAvailability("alice01"); ok {
		t.Fatalf("expected existing username to be unavailable")
	}
	if ok, _ := auth.CheckUsernameAvailability("newplayer99"); !ok {
		t.Fatalf("expected fresh username to be available")
	}

	rooms := NewRoomService(NewSessionService(), nil, nil)
	hub := &recordingPushHub{online: map[string]bool{u1.UserID: true, u2.UserID: true}}
	social := NewSocialService(auth, rooms, nil, hub)

	// Search by friendCode and username
	found, err := social.SearchUser(u1.UserID, u2.FriendCode)
	if err != nil || found.UserID != u2.UserID || found.Relation != "none" {
		t.Fatalf("search by friendCode failed: %+v err=%v", found, err)
	}

	// Cannot DM before being friends
	if _, err := social.SendDirectMessage(u1.UserID, u2.UserID, domain.DMTypeText, "hi", "", 0); err == nil {
		t.Fatalf("expected DM before friendship to fail")
	}

	// Send & accept friend request
	if _, err := social.SendFriendRequest(u1.UserID, u2.UserID); err != nil {
		t.Fatalf("send friend request: %v", err)
	}
	if err := social.RespondFriendRequest(u2.UserID, u1.UserID, true); err != nil {
		t.Fatalf("accept friend request: %v", err)
	}

	// Send text and voice DM
	if _, err := social.SendDirectMessage(u1.UserID, u2.UserID, domain.DMTypeText, "来打牌", "", 0); err != nil {
		t.Fatalf("send text DM: %v", err)
	}
	if _, err := social.SendDirectMessage(u1.UserID, u2.UserID, domain.DMTypeVoice, "", "/api/voice/files/dm/2026-12-28/abcdef0123456789.webm", 3200); err != nil {
		t.Fatalf("send voice DM: %v", err)
	}

	// Create room and invite friend
	room, _, _, err := rooms.CreateRoomForUser(&u1, u1.Nickname, 8, u1.Avatar, domain.RuleSetHongzhong)
	if err != nil {
		t.Fatalf("create room: %v", err)
	}
	msg, invite, err := social.SendRoomInvite(u1.UserID, u2.UserID, room.RoomCode)
	if err != nil || msg.MsgType != domain.DMTypeRoomInvite || invite.RoomCode != room.RoomCode {
		t.Fatalf("send room invite failed: msg=%+v invite=%+v err=%v", msg, invite, err)
	}

	// If u2 joins room, inviting u2 again should say already in room
	if _, _, _, err := rooms.JoinRoomForUser(&u2, room.RoomCode, u2.Nickname, u2.Avatar); err != nil {
		t.Fatalf("u2 join room: %v", err)
	}
	if _, _, err := social.SendRoomInvite(u1.UserID, u2.UserID, room.RoomCode); err == nil {
		t.Fatalf("expected inviting friend already in room to fail")
	}
}
