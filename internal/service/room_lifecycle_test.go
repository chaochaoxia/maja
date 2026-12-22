package service

import (
	"maja/internal/domain"
	"testing"
	"time"
)

func TestTransferOwnerInWaitingAndPlayingRoom(t *testing.T) {
	sessions := NewSessionService(nil)
	broadcaster := &recordingRoomBroadcaster{}
	rooms := NewRoomService(sessions, nil, broadcaster)

	room, _, ownerToken, err := rooms.CreateRoom("房主甲", 8)
	if err != nil {
		t.Fatalf("create room failed: %v", err)
	}
	_, p2ID, p2Token, err := rooms.JoinRoom(room.RoomCode, "牌友乙")
	if err != nil {
		t.Fatalf("join room failed: %v", err)
	}

	// Non-owner cannot transfer ownership
	if _, err := rooms.TransferOwnerByToken(room.RoomCode, p2Token, 0); err == nil {
		t.Fatalf("expected non-owner transfer to fail")
	}

	// Owner transfers ownership to seat 1
	updated, err := rooms.TransferOwnerByToken(room.RoomCode, ownerToken, 1)
	if err != nil {
		t.Fatalf("transfer owner failed: %v", err)
	}
	if updated.OwnerPlayerID != p2ID {
		t.Fatalf("expected OwnerPlayerID %s, got %s", p2ID, updated.OwnerPlayerID)
	}
	if updated.Seats[0].Owner || !updated.Seats[1].Owner {
		t.Fatalf("expected seat owner flags updated: seat0=%v seat1=%v", updated.Seats[0].Owner, updated.Seats[1].Owner)
	}

	// New owner starts match, then transfers ownership back during play
	if _, err := rooms.StartMatchByToken(room.RoomCode, p2Token); err != nil {
		t.Fatalf("new owner start match failed: %v", err)
	}
	beforeCount := len(broadcaster.eventTypes)
	updatedPlaying, err := rooms.TransferOwnerByToken(room.RoomCode, p2Token, 0)
	if err != nil {
		t.Fatalf("transfer owner during playing failed: %v", err)
	}
	if !updatedPlaying.Seats[0].Owner || updatedPlaying.Seats[1].Owner {
		t.Fatalf("expected seat 0 to be owner again")
	}
	sawTableSnapshot := false
	for _, evt := range broadcaster.eventTypes[beforeCount:] {
		if evt == "table.snapshot" {
			sawTableSnapshot = true
			break
		}
	}
	if !sawTableSnapshot {
		t.Fatalf("expected table.snapshot broadcast after in-game owner transfer, got %v", broadcaster.eventTypes[beforeCount:])
	}
}

func TestFinishMatchEarlyAndContinueVoteFlow(t *testing.T) {
	sessions := NewSessionService(nil)
	broadcaster := &recordingRoomBroadcaster{}
	rooms := NewRoomService(sessions, nil, broadcaster)
	rooms.SetContinueVoteTimeout(2 * time.Second)

	room, _, ownerToken, err := rooms.CreateRoom("房主甲", 8)
	if err != nil {
		t.Fatalf("create room failed: %v", err)
	}
	_, _, p2Token, err := rooms.JoinRoom(room.RoomCode, "牌友乙")
	if err != nil {
		t.Fatalf("join p2 failed: %v", err)
	}
	_, _, p3Token, err := rooms.JoinRoom(room.RoomCode, "牌友丙")
	if err != nil {
		t.Fatalf("join p3 failed: %v", err)
	}
	if _, err := rooms.StartMatchByToken(room.RoomCode, ownerToken); err != nil {
		t.Fatalf("start match failed: %v", err)
	}

	// Cannot finish early while still acting
	if _, err := rooms.FinishMatchEarlyByToken(room.RoomCode, ownerToken); err == nil {
		t.Fatalf("expected finish early to fail before round is settled")
	}

	// Force round 1 into settling with known score deltas
	rt := rooms.runtimes.GetOrCreate(room.RoomCode)
	if _, _, err := rt.MutateCurrentRound(func(round *domain.RoundState) error {
		round.Phase = domain.RoundPhaseSettling
		round.Result = &domain.RoundResult{
			WinnerSeats: []int{1},
			WinType:     "self_draw",
			PaymentType: "zimo",
			ScoreDeltas: map[int]int{0: -4, 1: 8, 2: -4},
			HuScoreDeltas: map[int]int{0: -4, 1: 8, 2: -4},
		}
		return nil
	}, rooms.nextTimeoutPlan); err != nil {
		t.Fatalf("mutate settling failed: %v", err)
	}

	// Non-owner cannot finish early
	if _, err := rooms.FinishMatchEarlyByToken(room.RoomCode, p2Token); err == nil {
		t.Fatalf("expected non-owner finish early to fail")
	}

	// Owner finishes early -> summary includes round 1 scores and endedEarly=true
	summary, err := rooms.FinishMatchEarlyByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("finish match early failed: %v", err)
	}
	if !summary.EndedEarly || summary.CompletedRounds != 1 || summary.TotalRounds != 8 {
		t.Fatalf("unexpected summary metadata: %+v", summary)
	}
	if len(summary.Rankings) != 3 || summary.Rankings[0].Nickname != "牌友乙" || summary.Rankings[0].Score != 8 {
		t.Fatalf("unexpected summary rankings: %+v", summary.Rankings)
	}
	if room.Status != domain.RoomStatusFinished {
		t.Fatalf("expected room status finished, got %s", room.Status)
	}

	// Non-owner cannot propose continue
	if _, err := rooms.ProposeContinueByToken(room.RoomCode, p2Token, 8); err == nil {
		t.Fatalf("expected non-owner propose continue to fail")
	}

	// Invalid round count rejected
	if _, err := rooms.ProposeContinueByToken(room.RoomCode, ownerToken, 6); err == nil {
		t.Fatalf("expected invalid continue rounds to fail")
	}

	// Owner proposes +4 rounds after early finish
	vote, err := rooms.ProposeContinueByToken(room.RoomCode, ownerToken, 4)
	if err != nil {
		t.Fatalf("propose continue failed: %v", err)
	}
	if vote.Status != domain.ContinueVotePending || vote.Decisions[0] != "agree" {
		t.Fatalf("unexpected initial vote: %+v", vote)
	}

	// Player 2 agrees -> still pending waiting for player 3
	voteAfterP2, err := rooms.RespondContinueByToken(room.RoomCode, p2Token, vote.VoteID, "agree")
	if err != nil {
		t.Fatalf("p2 agree failed: %v", err)
	}
	if voteAfterP2.Status != domain.ContinueVotePending {
		t.Fatalf("expected vote still pending with 2/3, got %s", voteAfterP2.Status)
	}

	// Player 3 rejects -> vote rejected, room stays finished
	voteRejected, err := rooms.RespondContinueByToken(room.RoomCode, p3Token, vote.VoteID, "reject")
	if err != nil {
		t.Fatalf("p3 reject failed: %v", err)
	}
	if voteRejected.Status != domain.ContinueVoteRejected || voteRejected.RejectedByName != "牌友丙" {
		t.Fatalf("expected rejected by 牌友丙, got %+v", voteRejected)
	}
	if room.Status != domain.RoomStatusFinished {
		t.Fatalf("expected room to remain finished after rejection")
	}

	// Owner re-proposes +8 rounds; all players agree -> round 2 starts with TotalRounds = 1 + 8 = 9 and accumulated scores!
	vote2, err := rooms.ProposeContinueByToken(room.RoomCode, ownerToken, 8)
	if err != nil {
		t.Fatalf("re-propose continue failed: %v", err)
	}
	if _, err := rooms.RespondContinueByToken(room.RoomCode, p2Token, vote2.VoteID, "agree"); err != nil {
		t.Fatalf("p2 agree vote2 failed: %v", err)
	}
	voteApproved, err := rooms.RespondContinueByToken(room.RoomCode, p3Token, vote2.VoteID, "agree")
	if err != nil {
		t.Fatalf("p3 agree vote2 failed: %v", err)
	}
	if voteApproved.Status != domain.ContinueVoteApproved {
		t.Fatalf("expected vote approved, got %+v", voteApproved)
	}
	if room.Status != domain.RoomStatusPlaying || room.CurrentRound != 2 || room.TotalRounds != 9 {
		t.Fatalf("unexpected continued room state: status=%s current=%d total=%d", room.Status, room.CurrentRound, room.TotalRounds)
	}
	liveScores := rooms.buildLiveScores(room.RoomCode)
	if liveScores[1] != 8 || liveScores[0] != -4 || liveScores[2] != -4 {
		t.Fatalf("expected accumulated scores preserved after continue, got %v", liveScores)
	}
	nextRound, err := rooms.GetCurrentRound(room.RoomCode)
	if err != nil || nextRound.RoundIndex != 2 || nextRound.DealerSeatIndex != 1 {
		t.Fatalf("expected continued round 2 with dealer seat 1 (previous winner), got round=%+v err=%v", nextRound, err)
	}
}

func TestContinueSoloStartsImmediatelyAndLeaveCancelsPendingVote(t *testing.T) {
	sessions := NewSessionService(nil)
	rooms := NewRoomService(sessions, nil, nil)

	soloRoom, _, soloToken, err := rooms.CreateSoloMatch("独行侠", 4)
	if err != nil {
		t.Fatalf("create solo failed: %v", err)
	}
	rt := rooms.runtimes.GetOrCreate(soloRoom.RoomCode)
	if _, _, err := rt.MutateCurrentRound(func(round *domain.RoundState) error {
		round.Phase = domain.RoundPhaseSettling
		round.Result = &domain.RoundResult{ScoreDeltas: map[int]int{0: 6}}
		return nil
	}, rooms.nextTimeoutPlan); err != nil {
		t.Fatalf("mutate solo settling failed: %v", err)
	}
	if _, err := rooms.FinishMatchEarlyByToken(soloRoom.RoomCode, soloToken); err != nil {
		t.Fatalf("solo finish early failed: %v", err)
	}
	vote, err := rooms.ProposeContinueByToken(soloRoom.RoomCode, soloToken, 4)
	if err != nil {
		t.Fatalf("solo continue failed: %v", err)
	}
	if vote.Status != domain.ContinueVoteApproved || soloRoom.Status != domain.RoomStatusPlaying || soloRoom.TotalRounds != 5 {
		t.Fatalf("expected solo continue immediate start, vote=%+v room=%+v", vote, soloRoom)
	}

	// Verify leaving finished room cancels a pending multiplayer vote
	multiRoom, _, mOwnerToken, err := rooms.CreateRoom("房主", 4)
	if err != nil {
		t.Fatalf("create multi room failed: %v", err)
	}
	_, _, mGuestToken, err := rooms.JoinRoom(multiRoom.RoomCode, "牌友")
	if err != nil {
		t.Fatalf("join multi room failed: %v", err)
	}
	if _, err := rooms.StartMatchByToken(multiRoom.RoomCode, mOwnerToken); err != nil {
		t.Fatalf("start multi room failed: %v", err)
	}
	mrt := rooms.runtimes.GetOrCreate(multiRoom.RoomCode)
	if _, _, err := mrt.MutateCurrentRound(func(round *domain.RoundState) error {
		round.Phase = domain.RoundPhaseSettling
		round.Result = &domain.RoundResult{ScoreDeltas: map[int]int{0: 2, 1: -2}}
		return nil
	}, rooms.nextTimeoutPlan); err != nil {
		t.Fatalf("mutate multi settling failed: %v", err)
	}
	if _, err := rooms.FinishMatchEarlyByToken(multiRoom.RoomCode, mOwnerToken); err != nil {
		t.Fatalf("finish multi early failed: %v", err)
	}
	if _, err := rooms.ProposeContinueByToken(multiRoom.RoomCode, mOwnerToken, 8); err != nil {
		t.Fatalf("propose multi continue failed: %v", err)
	}
	if err := rooms.LeaveFinishedRoomByToken(multiRoom.RoomCode, mGuestToken); err != nil {
		t.Fatalf("leave finished room failed: %v", err)
	}
	afterLeave := rooms.GetContinueVote(multiRoom.RoomCode)
	if afterLeave == nil || afterLeave.Status != domain.ContinueVoteRejected || afterLeave.RejectedByName != "牌友" {
		t.Fatalf("expected leave to cancel continue vote, got %+v", afterLeave)
	}
}

func TestBuildDetectedTableEffectCoversAllCallAndWinTypes(t *testing.T) {
	room := &domain.Room{
		RoomCode: "824613",
		RuleSet:  domain.RuleSetClassic,
		Seats: [4]domain.Seat{
			{SeatIndex: 0, PlayerID: "p1", Nickname: "雀神甲", Avatar: "avatar-1", Level: 10, Title: "万物皆可胡"},
			{SeatIndex: 1, PlayerID: "p2", Nickname: "牌友乙", Avatar: "avatar-2", Level: 5, Title: "暗中扣牌鼠"},
			{SeatIndex: 2, PlayerID: "p3", Nickname: "牌友丙", Avatar: "avatar-3", Level: 2, Title: "麻将绝缘体"},
			{SeatIndex: 3, PlayerID: "p4", Nickname: "游客丁", Avatar: "avatar-4", Level: 0, Title: ""},
		},
	}

	// 1. 暗杠
	beforeAnKong := domain.NewRound(1, 0)
	beforeAnKong.Phase = domain.RoundPhaseActing
	afterAnKong := cloneRoundState(beforeAnKong)
	fxAnKong, ok := buildDetectedTableEffect(room, beforeAnKong, afterAnKong, 1, PlayerActionInput{
		Action: domain.ActionAnKong,
		Tile:   domain.Tile("5W"),
	})
	if !ok || fxAnKong.Kind != domain.TableEffectGang || fxAnKong.SubLabel != "暗杠" || fxAnKong.ActorLevel != 5 || fxAnKong.Tile != "5万" {
		t.Fatalf("unexpected an_kong effect: ok=%v fx=%+v", ok, fxAnKong)
	}

	// 2. 碰（响应窗口结算）
	beforePeng := domain.NewRound(1, 0)
	beforePeng.Phase = domain.RoundPhaseResponding
	beforePeng.ReactionWindow = &domain.ReactionWindow{
		SourceSeatIndex: 2,
		Tile:            domain.Tile("3B"),
	}
	afterPeng := cloneRoundState(beforePeng)
	afterPeng.Phase = domain.RoundPhaseActing
	afterPeng.ReactionWindow = nil
	afterPeng.Hands[1].Melds = append(afterPeng.Hands[1].Melds, []domain.Tile{"3B", "3B", "3B"})
	fxPeng, ok := buildDetectedTableEffect(room, beforePeng, afterPeng, 1, PlayerActionInput{Action: domain.ActionPong})
	if !ok || fxPeng.Kind != domain.TableEffectPeng || fxPeng.ActorSeat != 1 || fxPeng.SourceSeat == nil || *fxPeng.SourceSeat != 2 || fxPeng.Tile != "3筒" {
		t.Fatalf("unexpected peng effect: ok=%v fx=%+v", ok, fxPeng)
	}

	// 3. 点炮一炮多响
	beforeDianpao := domain.NewRound(1, 0)
	beforeDianpao.Phase = domain.RoundPhaseResponding
	beforeDianpao.ReactionWindow = &domain.ReactionWindow{
		SourceSeatIndex: 2,
		Tile:            domain.Tile("7T"),
	}
	afterDianpao := cloneRoundState(beforeDianpao)
	afterDianpao.Phase = domain.RoundPhaseSettling
	afterDianpao.Result = &domain.RoundResult{
		WinnerSeats:             []int{0, 1},
		WinType:                 "discard_hu",
		SourceSeat:              2,
		PaymentType:             "discard_hu",
		AppliedMultiplier:       2,
		AppliedMultiplierReason: "碰碰胡",
	}
	fxDianpao, ok := buildDetectedTableEffect(room, beforeDianpao, afterDianpao, 0, PlayerActionInput{Action: domain.ActionHu})
	if !ok || fxDianpao.Kind != domain.TableEffectDianpao || fxDianpao.SubLabel != "一炮多响" || fxDianpao.ActorLevel != 10 || fxDianpao.SourceSeat == nil || *fxDianpao.SourceSeat != 2 || len(fxDianpao.ActorSeats) != 2 || fxDianpao.Tile != "7条" {
		t.Fatalf("unexpected dianpao effect: ok=%v fx=%+v", ok, fxDianpao)
	}

	// 4. 自摸（LV.10）
	beforeZimo := domain.NewRound(1, 0)
	beforeZimo.Phase = domain.RoundPhaseActing
	beforeZimo.Hands[0].LatestDraw = domain.Tile("中")
	afterZimo := cloneRoundState(beforeZimo)
	afterZimo.Phase = domain.RoundPhaseSettling
	afterZimo.RuleSet = domain.RuleSetHongzhong
	afterZimo.Result = &domain.RoundResult{
		WinnerSeats:             []int{0},
		WinType:                 "self_draw",
		PaymentType:             "zimo",
		AppliedMultiplier:       2,
		AppliedMultiplierReason: "无红中",
	}
	fxZimo, ok := buildDetectedTableEffect(room, beforeZimo, afterZimo, 0, PlayerActionInput{Action: domain.ActionHu})
	if !ok || fxZimo.Kind != domain.TableEffectZimo || fxZimo.SubLabel != "无红中自摸" || fxZimo.ActorTitle != "万物皆可胡" || fxZimo.Tile != "中" {
		t.Fatalf("unexpected zimo effect: ok=%v fx=%+v", ok, fxZimo)
	}
}
