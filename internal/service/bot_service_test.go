package service

import (
	"testing"
	"time"

	"maja/internal/domain"
)

func TestSoloBotMatchZeroDBInstantFinishAndMemoryCleanup(t *testing.T) {
	repo := &recordingRoomRepository{}
	svc := NewRoomService(NewSessionService(), repo, nil)

	room, _, token, err := svc.CreateSoloMatchForUserWithBotOptions(
		nil,
		"测试玩家",
		8,
		"avatar-2",
		domain.RuleSetHongzhong,
		domain.RoomRuleConfig{},
		3,
		domain.BotDifficultyNormal,
	)
	if err != nil {
		t.Fatalf("create solo bot match failed: %v", err)
	}
	if !room.Solo || room.Status != domain.RoomStatusPlaying {
		t.Fatalf("expected playing solo room, got %+v", room)
	}

	// Verify 3 distinct bots from the 4 custom characters
	allowed := map[string]bool{"塞狗肥": true, "油": true, "头家": true, "外省": true}
	seen := map[string]bool{}
	botCount := 0
	for i := 1; i < 4; i++ {
		seat := room.Seats[i]
		if !seat.IsBot || !seat.Online {
			t.Fatalf("seat %d should be online bot, got %+v", i, seat)
		}
		if !allowed[seat.Nickname] {
			t.Fatalf("unexpected bot nickname %q", seat.Nickname)
		}
		if seen[seat.Nickname] {
			t.Fatalf("duplicate bot nickname %q", seat.Nickname)
		}
		seen[seat.Nickname] = true
		botCount++
	}
	if botCount != 3 {
		t.Fatalf("expected 3 bots, got %d", botCount)
	}

	// Verify zero DB writes for solo room
	if len(repo.savedRooms) != 0 || len(repo.runtimeByRoom) != 0 || len(repo.savedRoundResults) != 0 || len(repo.savedMatchSummaries) != 0 || len(repo.openings) != 0 {
		t.Fatalf("expected zero DB writes for solo room, got rooms=%d runtimes=%d results=%d summaries=%d openings=%d",
			len(repo.savedRooms), len(repo.runtimeByRoom), len(repo.savedRoundResults), len(repo.savedMatchSummaries), len(repo.openings))
	}

	// Verify player can finish solo match early at ANY phase (even during acting)
	summary, err := svc.FinishMatchEarlyByToken(room.RoomCode, token)
	if err != nil {
		t.Fatalf("finish solo match early during acting failed: %v", err)
	}
	if !summary.EndedEarly {
		t.Fatalf("expected summary.EndedEarly=true")
	}

	// Leaving finished solo room immediately releases memory
	if err := svc.LeaveFinishedRoomByToken(room.RoomCode, token); err != nil {
		t.Fatalf("leave finished solo room failed: %v", err)
	}
	if _, err := svc.GetRoom(room.RoomCode); err == nil {
		t.Fatalf("expected solo room to be deleted from memory after leaving")
	}
}

func TestSoloRoomIdleAndOfflineMemorySweep(t *testing.T) {
	svc := NewRoomService(NewSessionService(), nil, nil)
	room, _, _, err := svc.CreateSoloMatchForUserWithBotOptions(
		nil,
		"挂机玩家",
		4,
		"",
		domain.RuleSetClassic,
		domain.RoomRuleConfig{},
		1,
		domain.BotDifficultyEasy,
	)
	if err != nil {
		t.Fatalf("create solo match failed: %v", err)
	}
	room.OwnerOfflineAt = time.Now().Add(-15 * time.Minute)
	svc.DismissExpiredRooms(time.Now())
	if _, err := svc.GetRoom(room.RoomCode); err == nil {
		t.Fatalf("expected offline solo room to be swept from memory")
	}
}

func TestFriendRoomAddAndRemoveBot(t *testing.T) {
	svc := NewRoomService(NewSessionService(), nil, nil)
	room, _, ownerToken, err := svc.CreateRoom("房主小王", 8)
	if err != nil {
		t.Fatalf("create room failed: %v", err)
	}
	_, _, guestToken, err := svc.JoinRoom(room.RoomCode, "牌友阿明")
	if err != nil {
		t.Fatalf("join room failed: %v", err)
	}

	// Non-owner cannot add bot
	if _, err := svc.AddBotToSeatByToken(room.RoomCode, guestToken, 2, domain.BotDifficultyNormal); err == nil {
		t.Fatalf("expected non-owner add bot to fail")
	}

	// Owner adds two distinct bots to seats 2 and 3
	updated, err := svc.AddBotToSeatByToken(room.RoomCode, ownerToken, 2, domain.BotDifficultyHard)
	if err != nil {
		t.Fatalf("owner add bot seat 2 failed: %v", err)
	}
	if !updated.Seats[2].IsBot || !updated.Seats[2].Online {
		t.Fatalf("expected seat 2 to be online bot, got %+v", updated.Seats[2])
	}
	updated, err = svc.AddBotToSeatByToken(room.RoomCode, ownerToken, 3, "")
	if err != nil {
		t.Fatalf("owner add bot seat 3 failed: %v", err)
	}
	if !updated.Seats[3].IsBot || updated.Seats[3].Nickname == updated.Seats[2].Nickname {
		t.Fatalf("expected distinct bot in seat 3, got seat2=%s seat3=%s", updated.Seats[2].Nickname, updated.Seats[3].Nickname)
	}

	// Cannot transfer ownership to a bot
	if _, err := svc.TransferOwnerByToken(room.RoomCode, ownerToken, 2); err == nil {
		t.Fatalf("expected transfer ownership to bot to fail")
	}

	// Owner removes bot from seat 3
	updated, err = svc.RemoveBotFromSeatByToken(room.RoomCode, ownerToken, 3)
	if err != nil {
		t.Fatalf("owner remove bot failed: %v", err)
	}
	if updated.Seats[3].PlayerID != "" || updated.Seats[3].IsBot {
		t.Fatalf("expected seat 3 to be empty after bot removal, got %+v", updated.Seats[3])
	}

	// Cannot remove human seat via RemoveBot
	if _, err := svc.RemoveBotFromSeatByToken(room.RoomCode, ownerToken, 1); err == nil {
		t.Fatalf("expected removing non-bot seat to fail")
	}
}
