package service

import (
	"testing"
	"time"

	"maja/internal/domain"
)

func TestListUserMatchHistoryReturnsFinishedNonSoloMatches(t *testing.T) {
	svc := NewRoomService(NewSessionService(), nil, nil)
	user := &domain.User{
		UserID:   "u_hist_1",
		Username: "histplayer",
		Nickname: "战绩哥",
		Avatar:   "avatar-2",
	}

	room, _, _, err := svc.CreateRoomForUser(user, user.Nickname, 8, user.Avatar, domain.RuleSetHongzhong)
	if err != nil {
		t.Fatalf("create room failed: %v", err)
	}
	room.Status = domain.RoomStatusFinished
	room.LastActiveAt = time.Now()
	svc.summaries[room.RoomCode] = domain.MatchSummary{
		TotalRounds:     8,
		CompletedRounds: 8,
		Rankings: []domain.PlayerRanking{
			{Rank: 1, Nickname: "战绩哥", Score: 36, HuCount: 5, DiscardLossCount: 0, WinRounds: 5},
			{Rank: 2, Nickname: "塞狗肥", Score: -36, HuCount: 1, DiscardLossCount: 2, WinRounds: 1},
		},
	}

	// Solo room should NOT appear in personal match history
	soloRoom, _, _, err := svc.CreateSoloMatchForUserWithBotOptions(
		user,
		user.Nickname,
		4,
		user.Avatar,
		domain.RuleSetClassic,
		domain.RoomRuleConfig{},
		1,
		domain.BotDifficultyNormal,
	)
	if err != nil {
		t.Fatalf("create solo room failed: %v", err)
	}
	soloRoom.Status = domain.RoomStatusFinished
	svc.summaries[soloRoom.RoomCode] = domain.MatchSummary{
		TotalRounds:     4,
		CompletedRounds: 4,
		Rankings: []domain.PlayerRanking{
			{Rank: 1, Nickname: "战绩哥", Score: 12, HuCount: 2, WinRounds: 2},
		},
	}

	resp := svc.ListUserMatchHistory(user.UserID, 20)
	if resp.TotalMatches != 1 || resp.TotalWins != 1 || resp.TotalScore != 36 || resp.BestScore != 36 {
		t.Fatalf("unexpected history summary: %+v", resp)
	}
	if len(resp.Items) != 1 || resp.Items[0].RoomCode != room.RoomCode || resp.Items[0].MyScore != 36 {
		t.Fatalf("unexpected history items: %+v", resp.Items)
	}
}
