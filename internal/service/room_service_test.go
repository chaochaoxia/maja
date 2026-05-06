package service

import (
	"encoding/json"
	"fmt"
	"maja/internal/domain"
	"maja/internal/store"
	"testing"
)

func TestCreateRoomReturnsOwnerSeatAndToken(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)

	room, playerID, token, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if room.OwnerPlayerID != playerID {
		t.Fatalf("expected owner player id %s, got %s", playerID, room.OwnerPlayerID)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}
}

func TestCreateRoomPersistsRoomSnapshot(t *testing.T) {
	sessions := NewSessionService()
	repo := &recordingRoomRepository{}
	rooms := NewRoomService(sessions, nil, nil)
	rooms.repo = repo

	room, _, _, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	if len(repo.savedRooms) != 1 {
		t.Fatalf("expected 1 saved room, got %d", len(repo.savedRooms))
	}
	if repo.savedRooms[0].RoomCode != room.RoomCode {
		t.Fatalf("expected saved room code %s, got %s", room.RoomCode, repo.savedRooms[0].RoomCode)
	}
	if repo.savedRooms[0].Status != "waiting" {
		t.Fatalf("expected saved status waiting, got %s", repo.savedRooms[0].Status)
	}
}

func TestJoinRoomAssignsNextAvailableSeatAndReturnsToken(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)

	room, _, _, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}

	joinedRoom, playerID, token, err := rooms.JoinRoom(room.RoomCode, "阿强")
	if err != nil {
		t.Fatalf("unexpected join room error: %v", err)
	}
	if joinedRoom.Seats[1].PlayerID != playerID {
		t.Fatalf("expected seat 1 player id %s, got %s", playerID, joinedRoom.Seats[1].PlayerID)
	}
	if joinedRoom.Seats[1].Nickname != "阿强" {
		t.Fatalf("expected seat 1 nickname 阿强, got %s", joinedRoom.Seats[1].Nickname)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}
}

func TestGetRoomReturnsExistingRoomByCode(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)

	createdRoom, _, _, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}

	loadedRoom, err := rooms.GetRoom(createdRoom.RoomCode)
	if err != nil {
		t.Fatalf("unexpected get room error: %v", err)
	}
	if loadedRoom.RoomCode != createdRoom.RoomCode {
		t.Fatalf("expected room code %s, got %s", createdRoom.RoomCode, loadedRoom.RoomCode)
	}
}

func TestStartMatchRequiresOwnerAndFourOccupiedSeats(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)

	room, ownerID, _, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿强")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿明")

	err = rooms.StartMatch(room.RoomCode, ownerID)
	if err == nil {
		t.Fatal("expected start match to fail when room is not full")
	}
}

func TestStartMatchByTokenStartsRoundAndMarksRoomPlaying(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)

	room, _, ownerToken, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿强")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿明")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿红")

	round, err := rooms.StartMatchByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	if room.Status != "playing" {
		t.Fatalf("expected room status playing, got %s", room.Status)
	}
	if room.CurrentRound != 1 {
		t.Fatalf("expected current round 1, got %d", room.CurrentRound)
	}
	if round == nil {
		t.Fatal("expected round to be created")
	}
	if round.Phase != "acting" {
		t.Fatalf("expected round phase acting, got %s", round.Phase)
	}
}

func TestStartMatchByTokenPersistsPlayingRoom(t *testing.T) {
	sessions := NewSessionService()
	repo := &recordingRoomRepository{}
	rooms := NewRoomService(sessions, nil, nil)
	rooms.repo = repo

	room, _, ownerToken, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿强")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿明")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿红")

	_, err = rooms.StartMatchByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	if len(repo.savedRooms) < 2 {
		t.Fatalf("expected at least 2 saved room snapshots, got %d", len(repo.savedRooms))
	}
	last := repo.savedRooms[len(repo.savedRooms)-1]
	if last.RoomCode != room.RoomCode {
		t.Fatalf("expected saved room code %s, got %s", room.RoomCode, last.RoomCode)
	}
	if last.Status != "playing" {
		t.Fatalf("expected saved status playing, got %s", last.Status)
	}
}

func TestGetCurrentRoundReturnsStartedRound(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)

	room, _, ownerToken, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿强")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿明")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿红")

	startedRound, err := rooms.StartMatchByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}

	currentRound, err := rooms.GetCurrentRound(room.RoomCode)
	if err != nil {
		t.Fatalf("unexpected get current round error: %v", err)
	}
	if currentRound != startedRound {
		t.Fatal("expected current round to match started round")
	}
}

func TestStartMatchByTokenPublishesRoomEvents(t *testing.T) {
	sessions := NewSessionService()
	broadcaster := &recordingRoomBroadcaster{}
	rooms := NewRoomService(sessions, nil, broadcaster)

	room, _, ownerToken, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿强")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿明")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿红")

	_, err = rooms.StartMatchByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	if len(broadcaster.eventTypes) != 3 {
		t.Fatalf("expected 3 events, got %d", len(broadcaster.eventTypes))
	}
	if broadcaster.eventTypes[0] != "room.snapshot" {
		t.Fatalf("expected first event room.snapshot, got %s", broadcaster.eventTypes[0])
	}
	if broadcaster.eventTypes[1] != "room.match_started" {
		t.Fatalf("expected second event room.match_started, got %s", broadcaster.eventTypes[1])
	}
	if broadcaster.eventTypes[2] != "table.snapshot" {
		t.Fatalf("expected third event table.snapshot, got %s", broadcaster.eventTypes[2])
	}
}

func TestStartNextRoundByTokenStartsNextRoundWithWinnerAsDealer(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)

	room, _, ownerToken, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿强")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿明")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿红")

	startedRound, err := rooms.StartMatchByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	startedRound.Phase = domain.RoundPhaseSettling
	startedRound.Result = &domain.RoundResult{WinnerSeats: []int{2}}

	nextRound, err := rooms.StartNextRoundByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start next round error: %v", err)
	}
	if nextRound == nil {
		t.Fatal("expected next round to be created")
	}
	if nextRound.RoundIndex != 2 {
		t.Fatalf("expected next round index 2, got %d", nextRound.RoundIndex)
	}
	if nextRound.DealerSeatIndex != 2 {
		t.Fatalf("expected next dealer seat 2, got %d", nextRound.DealerSeatIndex)
	}
	if nextRound.Phase != domain.RoundPhaseActing {
		t.Fatalf("expected next round phase acting, got %s", nextRound.Phase)
	}
	if room.CurrentRound != 2 {
		t.Fatalf("expected room current round 2, got %d", room.CurrentRound)
	}
}

func TestStartNextRoundByTokenUsesSourceSeatAsDealerAfterMultiHu(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)

	room, _, ownerToken, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿强")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿明")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿红")

	startedRound, err := rooms.StartMatchByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	startedRound.Phase = domain.RoundPhaseSettling
	startedRound.Result = &domain.RoundResult{
		WinnerSeats: []int{1, 2},
		SourceSeat:  3,
		WinType:     "discard_hu",
	}

	nextRound, err := rooms.StartNextRoundByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start next round error: %v", err)
	}
	if nextRound == nil {
		t.Fatal("expected next round to be created")
	}
	if nextRound.DealerSeatIndex != 3 {
		t.Fatalf("expected source seat 3 to become dealer after multi-hu, got %d", nextRound.DealerSeatIndex)
	}
}

func TestStartNextRoundByTokenPublishesRoomAndTableEvents(t *testing.T) {
	sessions := NewSessionService()
	broadcaster := &recordingRoomBroadcaster{}
	rooms := NewRoomService(sessions, nil, broadcaster)

	room, _, ownerToken, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿强")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿明")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿红")

	startedRound, err := rooms.StartMatchByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	startedRound.Phase = domain.RoundPhaseSettling
	startedRound.Result = &domain.RoundResult{WinnerSeats: []int{2}}
	broadcaster.eventTypes = nil

	_, err = rooms.StartNextRoundByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start next round error: %v", err)
	}
	if len(broadcaster.eventTypes) != 2 {
		t.Fatalf("expected 2 next-round events, got %d", len(broadcaster.eventTypes))
	}
	if broadcaster.eventTypes[0] != "room.snapshot" {
		t.Fatalf("expected first next-round event room.snapshot, got %s", broadcaster.eventTypes[0])
	}
	if broadcaster.eventTypes[1] != "table.snapshot" {
		t.Fatalf("expected second next-round event table.snapshot, got %s", broadcaster.eventTypes[1])
	}
}

func TestStartNextRoundByTokenMarksRoomFinishedWhenTotalRoundsExceeded(t *testing.T) {
	sessions := NewSessionService()
	broadcaster := &recordingRoomBroadcaster{}
	rooms := NewRoomService(sessions, nil, broadcaster)

	room, _, ownerToken, err := rooms.CreateRoom("阿杰", 1)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿强")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿明")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿红")

	startedRound, err := rooms.StartMatchByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	startedRound.Phase = domain.RoundPhaseSettling
	startedRound.Result = &domain.RoundResult{WinnerSeats: []int{1}}
	broadcaster.eventTypes = nil

	nextRound, err := rooms.StartNextRoundByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start next round error: %v", err)
	}
	if nextRound != nil {
		t.Fatal("expected no next round when total rounds exceeded")
	}
	if room.Status != domain.RoomStatusFinished {
		t.Fatalf("expected room status finished, got %s", room.Status)
	}
	if room.CurrentRound != 1 {
		t.Fatalf("expected room current round to remain 1, got %d", room.CurrentRound)
	}
	if len(broadcaster.eventTypes) != 2 {
		t.Fatalf("expected 2 finished events, got %d", len(broadcaster.eventTypes))
	}
	if broadcaster.eventTypes[0] != "room.snapshot" {
		t.Fatalf("expected first finished event room.snapshot, got %s", broadcaster.eventTypes[0])
	}
	if broadcaster.eventTypes[1] != "match.summary" {
		t.Fatalf("expected second finished event match.summary, got %s", broadcaster.eventTypes[1])
	}
}

func TestStartNextRoundByTokenPublishesMatchSummaryWhenMatchEnds(t *testing.T) {
	sessions := NewSessionService()
	broadcaster := &recordingRoomBroadcaster{}
	rooms := NewRoomService(sessions, nil, broadcaster)

	room, _, ownerToken, err := rooms.CreateRoom("阿杰", 1)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿强")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿明")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿红")

	startedRound, err := rooms.StartMatchByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	startedRound.Phase = domain.RoundPhaseSettling
	startedRound.Result = &domain.RoundResult{
		WinnerSeats:             []int{0},
		WinType:                 "self_draw_hu",
		SourceSeat:              0,
		PaymentType:             "zimo",
		AppliedMultiplier:       2,
		ScoreDeltas:             map[int]int{0: 12, 1: -4, 2: -4, 3: -4},
		HuScoreDeltas:           map[int]int{0: 9, 1: -3, 2: -3, 3: -3},
		GangScoreDeltas:         map[int]int{0: 3, 1: -1, 2: -1, 3: -1},
		FollowDealerScoreDeltas: map[int]int{},
	}
	broadcaster.eventTypes = nil

	_, err = rooms.StartNextRoundByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected finish match error: %v", err)
	}
	if len(broadcaster.eventTypes) != 2 {
		t.Fatalf("expected 2 finished events, got %d", len(broadcaster.eventTypes))
	}
	if broadcaster.eventTypes[0] != "room.snapshot" {
		t.Fatalf("expected first finished event room.snapshot, got %s", broadcaster.eventTypes[0])
	}
	if broadcaster.eventTypes[1] != "match.summary" {
		t.Fatalf("expected second finished event match.summary, got %s", broadcaster.eventTypes[1])
	}
}

func TestStartNextRoundByTokenKeepsDealerAfterLiuju(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)

	room, _, ownerToken, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿强")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿明")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿红")

	startedRound, err := rooms.StartMatchByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	startedRound.DealerSeatIndex = 3
	startedRound.CurrentTurnSeatIndex = 3
	startedRound.Phase = domain.RoundPhaseSettling
	startedRound.Result = &domain.RoundResult{IsLiuju: true}

	nextRound, err := rooms.StartNextRoundByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start next round error: %v", err)
	}
	if nextRound == nil {
		t.Fatal("expected next round to be created")
	}
	if nextRound.DealerSeatIndex != 3 {
		t.Fatalf("expected dealer seat 3 after liuju, got %d", nextRound.DealerSeatIndex)
	}
}

func TestStartNextRoundByTokenRejectsNonOwner(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)

	room, _, ownerToken, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, otherToken, _ := rooms.JoinRoom(room.RoomCode, "阿强")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿明")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿红")

	startedRound, err := rooms.StartMatchByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	startedRound.Phase = domain.RoundPhaseSettling
	startedRound.Result = &domain.RoundResult{WinnerSeats: []int{1}}

	nextRound, err := rooms.StartNextRoundByToken(room.RoomCode, otherToken)
	if err == nil {
		t.Fatal("expected non-owner to be rejected")
	}
	if nextRound != nil {
		t.Fatal("expected no next round when non-owner triggers")
	}
}

func TestStartNextRoundByTokenRejectsWhenRoundNotSettled(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)

	room, _, ownerToken, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿强")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿明")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿红")

	startedRound, err := rooms.StartMatchByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	startedRound.Result = &domain.RoundResult{WinnerSeats: []int{1}}

	nextRound, err := rooms.StartNextRoundByToken(room.RoomCode, ownerToken)
	if err == nil {
		t.Fatal("expected unsettled round to be rejected")
	}
	if nextRound != nil {
		t.Fatal("expected no next round when round is not settled")
	}
}

func TestStartNextRoundByTokenRejectsInvalidToken(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)

	room, _, ownerToken, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿强")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿明")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿红")

	startedRound, err := rooms.StartMatchByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	startedRound.Phase = domain.RoundPhaseSettling
	startedRound.Result = &domain.RoundResult{WinnerSeats: []int{1}}

	nextRound, err := rooms.StartNextRoundByToken(room.RoomCode, "invalid-token")
	if err == nil {
		t.Fatal("expected invalid token to be rejected")
	}
	if nextRound != nil {
		t.Fatal("expected no next round when token is invalid")
	}
}

func TestStartNextRoundByTokenRejectsWhenRoundResultMissing(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)

	room, _, ownerToken, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿强")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿明")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿红")

	startedRound, err := rooms.StartMatchByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	startedRound.Phase = domain.RoundPhaseSettling
	startedRound.Result = nil

	nextRound, err := rooms.StartNextRoundByToken(room.RoomCode, ownerToken)
	if err == nil {
		t.Fatal("expected missing round result to be rejected")
	}
	if nextRound != nil {
		t.Fatal("expected no next round when round result is missing")
	}
}

func TestStartNextRoundByTokenPersistsRoundResultBeforeCreatingNextRound(t *testing.T) {
	sessions := NewSessionService()
	repo := &recordingRoomRepository{}
	rooms := NewRoomService(sessions, repo, nil)

	room, _, ownerToken, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿强")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿明")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿红")

	startedRound, err := rooms.StartMatchByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	startedRound.Phase = domain.RoundPhaseSettling
	startedRound.Result = &domain.RoundResult{
		WinnerSeats: []int{2},
		WinType:     "discard_hu",
		ScoreDeltas: map[int]int{2: 6, 0: -6},
	}

	_, err = rooms.StartNextRoundByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start next round error: %v", err)
	}
	if len(repo.savedRoundResults) != 1 {
		t.Fatalf("expected 1 saved round result, got %d", len(repo.savedRoundResults))
	}
	if repo.savedRoundResults[0].RoomCode != room.RoomCode {
		t.Fatalf("expected saved room code %s, got %s", room.RoomCode, repo.savedRoundResults[0].RoomCode)
	}
	if repo.savedRoundResults[0].RoundIndex != 1 {
		t.Fatalf("expected saved round index 1, got %d", repo.savedRoundResults[0].RoundIndex)
	}
}

func TestStartNextRoundByTokenPersistsMatchSummaryWhenMatchEnds(t *testing.T) {
	sessions := NewSessionService()
	repo := &recordingRoomRepository{}
	rooms := NewRoomService(sessions, repo, nil)

	room, _, ownerToken, err := rooms.CreateRoom("阿杰", 1)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿强")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿明")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿红")

	startedRound, err := rooms.StartMatchByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	startedRound.Phase = domain.RoundPhaseSettling
	startedRound.Result = &domain.RoundResult{
		WinnerSeats:             []int{0},
		WinType:                 "discard_hu",
		ScoreDeltas:             map[int]int{0: 12, 1: -4, 2: -4, 3: -4},
		HuScoreDeltas:           map[int]int{0: 12, 1: -4, 2: -4, 3: -4},
		GangScoreDeltas:         map[int]int{},
		FollowDealerScoreDeltas: map[int]int{},
	}

	_, err = rooms.StartNextRoundByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start next round error: %v", err)
	}
	if len(repo.savedMatchSummaries) != 1 {
		t.Fatalf("expected 1 saved match summary, got %d", len(repo.savedMatchSummaries))
	}
}

func TestStartNextRoundByTokenBuildsMatchSummaryContentWhenMatchEnds(t *testing.T) {
	sessions := NewSessionService()
	repo := &recordingRoomRepository{}
	rooms := NewRoomService(sessions, repo, nil)

	room, _, ownerToken, err := rooms.CreateRoom("阿杰", 2)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿强")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿明")
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿红")

	startedRound, err := rooms.StartMatchByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	startedRound.Phase = domain.RoundPhaseSettling
	startedRound.Result = &domain.RoundResult{
		WinnerSeats:             []int{0},
		WinType:                 "self_draw_hu",
		SourceSeat:              0,
		PaymentType:             "zimo",
		AppliedMultiplier:       2,
		ScoreDeltas:             map[int]int{0: 12, 1: -4, 2: -4, 3: -4},
		HuScoreDeltas:           map[int]int{0: 9, 1: -3, 2: -3, 3: -3},
		GangScoreDeltas:         map[int]int{0: 3, 1: -1, 2: -1, 3: -1},
		FollowDealerScoreDeltas: map[int]int{},
	}

	nextRound, err := rooms.StartNextRoundByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start next round error: %v", err)
	}
	if nextRound == nil {
		t.Fatal("expected next round to be created")
	}
	if len(repo.savedMatchSummaries) != 0 {
		t.Fatalf("expected no saved match summary before final round, got %d", len(repo.savedMatchSummaries))
	}

	nextRound.Phase = domain.RoundPhaseSettling
	nextRound.Result = &domain.RoundResult{
		WinnerSeats:             []int{1, 2},
		WinType:                 "discard_hu",
		SourceSeat:              3,
		PaymentType:             "qiang_bugang",
		AppliedMultiplier:       1,
		ScoreDeltas:             map[int]int{0: -1, 1: 7, 2: 6, 3: -12},
		HuScoreDeltas:           map[int]int{0: 0, 1: 6, 2: 6, 3: -12},
		GangScoreDeltas:         map[int]int{0: 0, 1: 0, 2: 0, 3: 0},
		FollowDealerScoreDeltas: map[int]int{0: -1, 1: 1, 2: 0, 3: 0},
	}

	_, err = rooms.StartNextRoundByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected finish match error: %v", err)
	}
	if len(repo.savedMatchSummaries) != 1 {
		t.Fatalf("expected 1 saved match summary, got %d", len(repo.savedMatchSummaries))
	}

	var summary domain.MatchSummary
	if err := json.Unmarshal(repo.savedMatchSummaries[0].SummaryJSON, &summary); err != nil {
		t.Fatalf("unexpected unmarshal match summary error: %v", err)
	}
	if len(summary.Rankings) != 4 {
		t.Fatalf("expected 4 rankings, got %d", len(summary.Rankings))
	}

	first := summary.Rankings[0]
	if first.Nickname != "阿杰" {
		t.Fatalf("expected first nickname 阿杰, got %s", first.Nickname)
	}
	if first.Score != 11 || first.Rank != 1 {
		t.Fatalf("expected 阿杰 score/rank 11/1, got %d/%d", first.Score, first.Rank)
	}
	if first.HuCount != 1 || first.WinRounds != 1 || first.ZimoCount != 1 || first.BigHuCount != 1 {
		t.Fatalf("expected 阿杰 win stats 1/1/1/1, got %d/%d/%d/%d", first.HuCount, first.WinRounds, first.ZimoCount, first.BigHuCount)
	}
	if first.HuScore != 9 || first.GangScore != 3 || first.FollowDealerScore != -1 {
		t.Fatalf("expected 阿杰 score parts 9/3/-1, got %d/%d/%d", first.HuScore, first.GangScore, first.FollowDealerScore)
	}

	second := summary.Rankings[1]
	if second.Nickname != "阿强" {
		t.Fatalf("expected second nickname 阿强, got %s", second.Nickname)
	}
	if second.Score != 3 || second.Rank != 2 {
		t.Fatalf("expected 阿强 score/rank 3/2, got %d/%d", second.Score, second.Rank)
	}
	if second.HuCount != 1 || second.WinRounds != 1 || second.QiangGangWinCount != 1 {
		t.Fatalf("expected 阿强 hu stats 1/1/1, got %d/%d/%d", second.HuCount, second.WinRounds, second.QiangGangWinCount)
	}
	if second.HuScore != 3 || second.GangScore != -1 || second.FollowDealerScore != 1 {
		t.Fatalf("expected 阿强 score parts 3/-1/1, got %d/%d/%d", second.HuScore, second.GangScore, second.FollowDealerScore)
	}

	third := summary.Rankings[2]
	if third.Nickname != "阿明" {
		t.Fatalf("expected third nickname 阿明, got %s", third.Nickname)
	}
	if third.Score != 2 || third.Rank != 3 {
		t.Fatalf("expected 阿明 score/rank 2/3, got %d/%d", third.Score, third.Rank)
	}
	if third.HuCount != 1 || third.WinRounds != 1 || third.QiangGangWinCount != 1 {
		t.Fatalf("expected 阿明 hu stats 1/1/1, got %d/%d/%d", third.HuCount, third.WinRounds, third.QiangGangWinCount)
	}
	if third.HuScore != 3 || third.GangScore != -1 || third.FollowDealerScore != 0 {
		t.Fatalf("expected 阿明 score parts 3/-1/0, got %d/%d/%d", third.HuScore, third.GangScore, third.FollowDealerScore)
	}

	fourth := summary.Rankings[3]
	if fourth.Nickname != "阿红" {
		t.Fatalf("expected fourth nickname 阿红, got %s", fourth.Nickname)
	}
	if fourth.Score != -16 || fourth.Rank != 4 {
		t.Fatalf("expected 阿红 score/rank -16/4, got %d/%d", fourth.Score, fourth.Rank)
	}
	if fourth.DiscardLossCount != 1 {
		t.Fatalf("expected 阿红 discard loss count 1, got %d", fourth.DiscardLossCount)
	}
	if fourth.HuScore != -15 || fourth.GangScore != -1 || fourth.FollowDealerScore != 0 {
		t.Fatalf("expected 阿红 score parts -15/-1/0, got %d/%d/%d", fourth.HuScore, fourth.GangScore, fourth.FollowDealerScore)
	}
}

func TestBuildMatchSummaryCountsHighMultipliersAsBigHu(t *testing.T) {
	sessions := NewSessionService()
	repo := &recordingRoomRepository{
		savedRoundResults: []store.RoundResultModel{
			{
				RoomCode:   "824613",
				RoundIndex: 1,
				ResultJSON: mustMarshalRoundResult(t, domain.RoundResult{
					WinnerSeats:             []int{0},
					WinType:                 "self_draw_hu",
					SourceSeat:              0,
					PaymentType:             "zimo",
					AppliedMultiplier:       10,
					AppliedMultiplierReason: "tian_hu",
					ScoreDeltas:             map[int]int{0: 30, 1: -10, 2: -10, 3: -10},
					HuScoreDeltas:           map[int]int{0: 30, 1: -10, 2: -10, 3: -10},
					GangScoreDeltas:         map[int]int{},
					FollowDealerScoreDeltas: map[int]int{},
				}),
			},
			{
				RoomCode:   "824613",
				RoundIndex: 2,
				ResultJSON: mustMarshalRoundResult(t, domain.RoundResult{
					WinnerSeats:             []int{1},
					WinType:                 "discard_hu",
					SourceSeat:              3,
					PaymentType:             "dianpao",
					AppliedMultiplier:       13,
					AppliedMultiplierReason: "shisanyao",
					ScoreDeltas:             map[int]int{0: 0, 1: 26, 2: 0, 3: -26},
					HuScoreDeltas:           map[int]int{0: 0, 1: 26, 2: 0, 3: -26},
					GangScoreDeltas:         map[int]int{},
					FollowDealerScoreDeltas: map[int]int{},
				}),
			},
		},
	}
	rooms := NewRoomService(sessions, repo, nil)
	room := &domain.Room{
		RoomCode: "824613",
		Seats: [4]domain.Seat{
			{SeatIndex: 0, Nickname: "阿杰"},
			{SeatIndex: 1, Nickname: "阿强"},
			{SeatIndex: 2, Nickname: "阿明"},
			{SeatIndex: 3, Nickname: "阿红"},
		},
	}

	summary, err := rooms.buildMatchSummary(room)
	if err != nil {
		t.Fatalf("unexpected build match summary error: %v", err)
	}
	if len(summary.Rankings) != 4 {
		t.Fatalf("expected 4 rankings, got %d", len(summary.Rankings))
	}

	if rankingByNickname(summary.Rankings, "阿强").BigHuCount != 1 {
		t.Fatalf("expected 阿强 big hu count 1, got %d", rankingByNickname(summary.Rankings, "阿强").BigHuCount)
	}
	if rankingByNickname(summary.Rankings, "阿杰").BigHuCount != 1 {
		t.Fatalf("expected 阿杰 big hu count 1, got %d", rankingByNickname(summary.Rankings, "阿杰").BigHuCount)
	}
}

func rankingByNickname(rankings []domain.PlayerRanking, nickname string) domain.PlayerRanking {
	for _, ranking := range rankings {
		if ranking.Nickname == nickname {
			return ranking
		}
	}
	return domain.PlayerRanking{}
}

func TestBuildMatchSummarySortsEqualScoresBySeatOrder(t *testing.T) {
	sessions := NewSessionService()
	repo := &recordingRoomRepository{
		savedRoundResults: []store.RoundResultModel{
			{
				RoomCode:   "824613",
				RoundIndex: 1,
				ResultJSON: mustMarshalRoundResult(t, domain.RoundResult{
					ScoreDeltas:             map[int]int{0: 0, 1: 0, 2: 0, 3: 0},
					HuScoreDeltas:           map[int]int{},
					GangScoreDeltas:         map[int]int{},
					FollowDealerScoreDeltas: map[int]int{},
				}),
			},
		},
	}
	rooms := NewRoomService(sessions, repo, nil)
	room := &domain.Room{RoomCode: "824613"}
	room.Seats[0] = domain.Seat{SeatIndex: 0, Nickname: "阿杰"}
	room.Seats[1] = domain.Seat{SeatIndex: 1, Nickname: "阿强"}
	room.Seats[2] = domain.Seat{SeatIndex: 2, Nickname: "阿明"}
	room.Seats[3] = domain.Seat{SeatIndex: 3, Nickname: "阿红"}

	summary, err := rooms.buildMatchSummary(room)
	if err != nil {
		t.Fatalf("unexpected build match summary error: %v", err)
	}
	if len(summary.Rankings) != 4 {
		t.Fatalf("expected 4 rankings, got %d", len(summary.Rankings))
	}
	for i, nickname := range []string{"阿杰", "阿强", "阿明", "阿红"} {
		if summary.Rankings[i].Nickname != nickname {
			t.Fatalf("expected ranking %d nickname %s, got %s", i, nickname, summary.Rankings[i].Nickname)
		}
		if summary.Rankings[i].Rank != i+1 {
			t.Fatalf("expected ranking %d rank %d, got %d", i, i+1, summary.Rankings[i].Rank)
		}
	}
}

func mustMarshalRoundResult(t *testing.T, result domain.RoundResult) []byte {
	t.Helper()
	payload, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("unexpected marshal round result error: %v", err)
	}
	return payload
}

type recordingRoomRepository struct {
	savedRooms          []store.RoomModel
	savedRoundResults   []store.RoundResultModel
	savedMatchSummaries []store.MatchSummaryModel
}

func (r *recordingRoomRepository) SaveRoom(model store.RoomModel) error {
	r.savedRooms = append(r.savedRooms, model)
	return nil
}

func (r *recordingRoomRepository) SaveRoundResult(model store.RoundResultModel) error {
	r.savedRoundResults = append(r.savedRoundResults, model)
	return nil
}

func (r *recordingRoomRepository) ListRoundResults(roomCode string) ([]store.RoundResultModel, error) {
	results := make([]store.RoundResultModel, 0, len(r.savedRoundResults))
	for _, model := range r.savedRoundResults {
		if model.RoomCode == roomCode {
			results = append(results, model)
		}
	}
	return results, nil
}

func (r *recordingRoomRepository) SaveMatchSummary(model store.MatchSummaryModel) error {
	r.savedMatchSummaries = append(r.savedMatchSummaries, model)
	return nil
}

func (r *recordingRoomRepository) GetMatchSummary(roomCode string) (store.MatchSummaryModel, error) {
	for i := len(r.savedMatchSummaries) - 1; i >= 0; i-- {
		if r.savedMatchSummaries[i].RoomCode == roomCode {
			return r.savedMatchSummaries[i], nil
		}
	}
	return store.MatchSummaryModel{}, fmt.Errorf("match summary not found")
}

type recordingRoomBroadcaster struct {
	eventTypes []string
}

func (r *recordingRoomBroadcaster) PublishRoomSnapshot(_ *domain.Room) {
	r.eventTypes = append(r.eventTypes, "room.snapshot")
}

func (r *recordingRoomBroadcaster) PublishMatchStarted(_ *domain.Room) {
	r.eventTypes = append(r.eventTypes, "room.match_started")
}

func (r *recordingRoomBroadcaster) PublishMatchSummary(_ string, _ domain.MatchSummary) {
	r.eventTypes = append(r.eventTypes, "match.summary")
}

func (r *recordingRoomBroadcaster) PublishTableSnapshot(_ string, _ int, _ *domain.RoundState) {
	r.eventTypes = append(r.eventTypes, "table.snapshot")
}
