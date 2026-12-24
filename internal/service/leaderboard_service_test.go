package service

import "testing"

func TestAuthServiceLeaderboardRanksAllFourFunnyBoards(t *testing.T) {
	auth := NewAuthService(nil)

	u1, _, err := auth.Register(RegisterInput{Username: "god_player", Password: "pass1234", ConfirmPassword: "pass1234", Nickname: "雀神阿明", Avatar: "avatar-1"})
	if err != nil {
		t.Fatalf("Register u1 failed: %v", err)
	}
	u2, _, err := auth.Register(RegisterInput{Username: "charity_king", Password: "pass1234", ConfirmPassword: "pass1234", Nickname: "点炮王老李", Avatar: "avatar-2"})
	if err != nil {
		t.Fatalf("Register u2 failed: %v", err)
	}
	u3, _, err := auth.Register(RegisterInput{Username: "hz_dealer", Password: "pass1234", ConfirmPassword: "pass1234", Nickname: "红中批发商", Avatar: "avatar-3"})
	if err != nil {
		t.Fatalf("Register u3 failed: %v", err)
	}

	// u1: 3 hu wins (2 zimo), 1 draw round
	for i := 0; i < 3; i++ {
		if _, _, err := auth.GrantRoundExpWithStats(u1.UserID, 0, RoundStatsInput{WonHu: true, IsZimo: i < 2, HongzhongCount: 1}); err != nil {
			t.Fatalf("GrantRoundExpWithStats u1 failed: %v", err)
		}
	}
	// u2: 2 dianpao, 2 draw rounds
	for i := 0; i < 2; i++ {
		if _, _, err := auth.GrantRoundExpWithStats(u2.UserID, 1, RoundStatsInput{IsDianpao: true, HongzhongCount: 0}); err != nil {
			t.Fatalf("GrantRoundExpWithStats u2 dianpao failed: %v", err)
		}
		if _, _, err := auth.GrantRoundExpWithStats(u2.UserID, 1, RoundStatsInput{IsDrawRound: true}); err != nil {
			t.Fatalf("GrantRoundExpWithStats u2 draw failed: %v", err)
		}
	}
	// u3: 1 hu, 7 hongzhong total
	if _, _, err := auth.GrantRoundExpWithStats(u3.UserID, 2, RoundStatsInput{WonHu: true, HongzhongCount: 4}); err != nil {
		t.Fatalf("GrantRoundExpWithStats u3 failed: %v", err)
	}
	if _, _, err := auth.GrantRoundExpWithStats(u3.UserID, 2, RoundStatsInput{HongzhongCount: 3}); err != nil {
		t.Fatalf("GrantRoundExpWithStats u3 second failed: %v", err)
	}

	resp := auth.GetLeaderboard(u2.UserID, 10)
	if len(resp.Boards) != 4 {
		t.Fatalf("expected 4 boards, got %d", len(resp.Boards))
	}

	byKey := map[string]LeaderboardBoard{}
	for _, b := range resp.Boards {
		byKey[b.Key] = b
	}

	if got := byKey["god"].Entries[0].UserID; got != u1.UserID {
		t.Fatalf("expected u1 #1 on god board, got %s", got)
	}
	if got := byKey["dianpao"].Entries[0].UserID; got != u2.UserID || !byKey["dianpao"].Entries[0].IsSelf {
		t.Fatalf("expected u2 #1 (self) on dianpao board, got %+v", byKey["dianpao"].Entries[0])
	}
	if byKey["dianpao"].SelfEntry == nil || byKey["dianpao"].SelfEntry.Rank != 1 {
		t.Fatalf("expected selfEntry rank 1 on dianpao board, got %+v", byKey["dianpao"].SelfEntry)
	}
	if got := byKey["hongzhong"].Entries[0].UserID; got != u3.UserID || byKey["hongzhong"].Entries[0].Value != 7 {
		t.Fatalf("expected u3 #1 with 7 hongzhong, got %+v", byKey["hongzhong"].Entries[0])
	}
	if got := byKey["draw"].Entries[0].UserID; got != u2.UserID || byKey["draw"].Entries[0].Value != 2 {
		t.Fatalf("expected u2 #1 with 2 draw rounds, got %+v", byKey["draw"].Entries[0])
	}
}
