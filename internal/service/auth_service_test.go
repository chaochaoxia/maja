package service

import (
	"encoding/base64"
	"maja/internal/domain"
	"strings"
	"testing"
)

func TestAuthServiceRegisterLoginProfileAndAvatarSizeLimit(t *testing.T) {
	auth := NewAuthService()

	// Confirm password mismatch must fail
	if _, _, err := auth.Register(RegisterInput{
		Username:        "player_one",
		Password:        "secret123",
		ConfirmPassword: "wrong",
		Nickname:        "雀王一号",
	}); err == nil {
		t.Fatal("expected error for mismatched confirm password")
	}

	// Oversized base64 avatar (> 200KB) must fail
	oversized := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(make([]byte, domain.MaxAvatarBytes+10))
	if _, _, err := auth.Register(RegisterInput{
		Username:        "player_one",
		Password:        "secret123",
		ConfirmPassword: "secret123",
		Nickname:        "雀王一号",
		Avatar:          oversized,
	}); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("expected avatar too large error, got %v", err)
	}

	// Valid small base64 avatar succeeds
	tinyImg := "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte{137, 80, 78, 71, 13, 10, 26, 10})
	user, token, err := auth.Register(RegisterInput{
		Username:        "player_one",
		Password:        "secret123",
		ConfirmPassword: "secret123",
		Nickname:        "雀王一号",
		Avatar:          tinyImg,
	})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}
	if user.Level != 1 || user.Title != "纯血大冤种" || user.Avatar != tinyImg || token == "" {
		t.Fatalf("unexpected registered user: %+v", user)
	}

	// Login with correct credentials succeeds
	loggedIn, loginToken, err := auth.Login("player_one", "secret123")
	if err != nil || loggedIn.UserID != user.UserID || loginToken == "" {
		t.Fatalf("login failed: user=%+v err=%v", loggedIn, err)
	}

	// Update profile nickname & preset avatar
	updated, err := auth.UpdateProfile(loginToken, "新昵称", "avatar-3")
	if err != nil {
		t.Fatalf("update profile failed: %v", err)
	}
	if updated.Nickname != "新昵称" || updated.Avatar != "avatar-3" {
		t.Fatalf("unexpected updated user: %+v", updated)
	}

	// Change password rejects wrong old password
	if err := auth.ChangePassword(loginToken, "wrongpass", "newpass123", "newpass123"); err == nil {
		t.Fatal("expected error for wrong old password")
	}
	// Change password rejects mismatched confirmation
	if err := auth.ChangePassword(loginToken, "secret123", "newpass123", "different"); err == nil {
		t.Fatal("expected error for mismatched confirm password")
	}
	// Change password succeeds and new password works for login
	if err := auth.ChangePassword(loginToken, "secret123", "newpass123", "newpass123"); err != nil {
		t.Fatalf("change password failed: %v", err)
	}
	if _, _, err := auth.Login("player_one", "secret123"); err == nil {
		t.Fatal("expected old password to be rejected after password change")
	}
	if _, _, err := auth.Login("player_one", "newpass123"); err != nil {
		t.Fatalf("expected new password to succeed, got %v", err)
	}
}

func TestLoggedInUserExpGrantAndLevelProgression(t *testing.T) {
	auth := NewAuthService()
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)
	rooms.SetAuthService(auth)

	user, _, err := auth.Register(RegisterInput{
		Username:        "mahjong_pro",
		Password:        "pass1234",
		ConfirmPassword: "pass1234",
		Nickname:        "东风客",
		Avatar:          "avatar-4",
	})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}

	// Verify LV1..LV10 threshold calculation
	for _, tier := range domain.LevelTiers {
		prog := domain.ComputeLevel(tier.MinExp)
		if prog.Level != tier.Level || prog.Title != tier.Title {
			t.Fatalf("exp %d expected LV.%d %s, got LV.%d %s", tier.MinExp, tier.Level, tier.Title, prog.Level, prog.Title)
		}
	}

	// Start a normal 2-player match with logged-in user and win by self-draw -> should grant +2 EXP (1 round + 1 Hu)
	// (Solo bot matches intentionally do not grant EXP.)
	room, playerID, _, err := rooms.CreateRoomForUser(&user, "", 4, "", domain.RuleSetClassic)
	if err != nil {
		t.Fatalf("create room for user failed: %v", err)
	}
	if _, _, _, err := rooms.JoinRoom(room.RoomCode, "牌友乙"); err != nil {
		t.Fatalf("join room failed: %v", err)
	}
	if err := rooms.StartMatch(room.RoomCode, playerID); err != nil {
		t.Fatalf("start match failed: %v", err)
	}
	if room.Seats[0].Nickname != "东风客" || room.Seats[0].Avatar != "avatar-4" || room.Seats[0].Level != 1 {
		t.Fatalf("expected logged-in user seat auto-filled, got %+v", room.Seats[0])
	}

	// Give seat 0 a ready winning hand and trigger self-draw Hu
	if _, _, err := rooms.runtimes.GetOrCreate(room.RoomCode).MutateCurrentRound(func(current *domain.RoundState) error {
		current.Hands[0] = domain.HandState{
			ConcealedTiles: []domain.Tile{"1W", "2W", "3W", "4T", "5T", "6T", "7B", "8B", "9B", "2B", "2B", "2B", "5W", "5W"},
			LatestDraw:     "5W",
		}
		current.LatestDraw = "5W"
		current.Phase = domain.RoundPhaseActing
		current.CurrentTurnSeatIndex = 0
		return nil
	}, rooms.nextTimeoutPlan); err != nil {
		t.Fatalf("mutate failed: %v", err)
	}

	round, _, err := rooms.ApplyPlayerAction(room.RoomCode, playerID, PlayerActionInput{Action: domain.ActionHu})
	if err != nil {
		t.Fatalf("hu failed: %v", err)
	}
	if round.Result == nil || len(round.Result.ExpRewards) != 1 {
		t.Fatalf("expected 1 exp reward in round result, got %+v", round.Result)
	}
	if round.Result.ExpRewards[0].Gained != 2 || !round.Result.ExpRewards[0].WonHu || round.Result.ExpRewards[0].TotalExp != 2 {
		t.Fatalf("expected +2 EXP for Hu win, got %+v", round.Result.ExpRewards[0])
	}

	// Grant 28 more EXP (total 30 EXP) -> level up to LV.2 麻将绝缘体
	for i := 0; i < 14; i++ {
		_, _, _ = auth.GrantRoundExp(user.UserID, 0, true)
	}
	after, ok := auth.GetUserByID(user.UserID)
	if !ok || after.Exp != 30 || after.Level != 2 || after.Title != "麻将绝缘体" {
		t.Fatalf("expected LV.2 麻将绝缘体 at 30 exp, got %+v", after)
	}
	if maxProg := domain.ComputeLevel(2000); maxProg.Level != 10 || maxProg.Title != "万物皆可胡" || !maxProg.MaxLevel {
		t.Fatalf("expected LV.10 万物皆可胡 at 2000 exp, got %+v", maxProg)
	}
}
