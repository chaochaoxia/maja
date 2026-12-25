package service

import (
	"encoding/json"
	"fmt"
	"maja/internal/domain"
	"maja/internal/runtime"
	"maja/internal/store"
	"reflect"
	"testing"
	"time"

	"gorm.io/gorm"
)

func TestCreateRoomReturnsOwnerSeatAndToken(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)
	rooms.roomCodeGenerator = &fixedRoomCodeGenerator{codes: []string{"824613"}}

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
	if len(room.JoinCode) != 6 || room.JoinCode == room.RoomCode {
		t.Fatalf("expected a 6-digit join code distinct from %s, got %s", room.RoomCode, room.JoinCode)
	}
}

func TestJoinRoomAcceptsSixDigitJoinCode(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)
	rooms.roomCodeGenerator = &fixedRoomCodeGenerator{codes: []string{"243316987481255936"}}

	created, _, _, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create error: %v", err)
	}
	joined, _, _, err := rooms.JoinRoom(created.JoinCode, "阿强")
	if err != nil {
		t.Fatalf("unexpected join error: %v", err)
	}
	if joined.RoomCode != created.RoomCode {
		t.Fatalf("expected internal room %s, got %s", created.RoomCode, joined.RoomCode)
	}
}

func TestCreateRoomPersistsRoomSnapshot(t *testing.T) {
	sessions := NewSessionService()
	repo := &recordingRoomRepository{}
	rooms := NewRoomService(sessions, nil, nil)
	rooms.roomCodeGenerator = &fixedRoomCodeGenerator{codes: []string{"824613"}}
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
	if repo.savedRooms[0].OwnerPlayerID != room.OwnerPlayerID {
		t.Fatalf("expected saved owner %s, got %s", room.OwnerPlayerID, repo.savedRooms[0].OwnerPlayerID)
	}
	if repo.savedRooms[0].CurrentRound != 0 {
		t.Fatalf("expected saved current round 0, got %d", repo.savedRooms[0].CurrentRound)
	}
	var seats [4]domain.Seat
	if err := json.Unmarshal(repo.savedRooms[0].SeatsJSON, &seats); err != nil {
		t.Fatalf("unexpected unmarshal seats json error: %v", err)
	}
	if seats[0].PlayerID != room.OwnerPlayerID {
		t.Fatalf("expected persisted owner seat %s, got %s", room.OwnerPlayerID, seats[0].PlayerID)
	}
}

func TestJoinRoomPersistsUpdatedSeats(t *testing.T) {
	sessions := NewSessionService()
	repo := &recordingRoomRepository{}
	rooms := NewRoomService(sessions, nil, nil)
	rooms.roomCodeGenerator = &fixedRoomCodeGenerator{codes: []string{"824613"}}
	rooms.repo = repo

	room, _, _, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	joinedRoom, joinedPlayerID, _, err := rooms.JoinRoom(room.RoomCode, "阿强")
	if err != nil {
		t.Fatalf("unexpected join room error: %v", err)
	}
	if len(repo.savedRooms) != 1 {
		t.Fatalf("expected one active persisted room record after join, got %d", len(repo.savedRooms))
	}
	last := repo.savedRooms[0]
	var seats [4]domain.Seat
	if err := json.Unmarshal(last.SeatsJSON, &seats); err != nil {
		t.Fatalf("unexpected unmarshal seats json error: %v", err)
	}
	if seats[1].PlayerID != joinedPlayerID {
		t.Fatalf("expected persisted joined player %s, got %s", joinedPlayerID, seats[1].PlayerID)
	}
	if joinedRoom.Seats[1].PlayerID != joinedPlayerID {
		t.Fatalf("expected joined room seat 1 player %s, got %s", joinedPlayerID, joinedRoom.Seats[1].PlayerID)
	}
}

func TestJoinRoomPublishesSnapshot(t *testing.T) {
	sessions := NewSessionService()
	broadcaster := &recordingRoomBroadcaster{}
	rooms := NewRoomService(sessions, nil, broadcaster)
	rooms.roomCodeGenerator = &fixedRoomCodeGenerator{codes: []string{"824613"}}

	room, _, _, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	if _, _, _, err := rooms.JoinRoom(room.RoomCode, "阿强"); err != nil {
		t.Fatalf("unexpected join room error: %v", err)
	}
	if len(broadcaster.eventTypes) != 1 || broadcaster.eventTypes[0] != "room.snapshot" {
		t.Fatalf("expected one room.snapshot broadcast, got %+v", broadcaster.eventTypes)
	}
}

func TestJoinRoomAssignsNextAvailableSeatAndReturnsToken(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)
	rooms.roomCodeGenerator = &fixedRoomCodeGenerator{codes: []string{"824613"}}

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

func TestJoinRoomRejectsPlayingRoomWithoutSideEffects(t *testing.T) {
	sessions := NewSessionService()
	repo := &recordingRoomRepository{}
	rooms := NewRoomService(sessions, repo, nil)
	rooms.roomCodeGenerator = &fixedRoomCodeGenerator{codes: []string{"824613"}}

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

	beforeNextPlayer := rooms.nextPlayer
	beforeSavedRooms := len(repo.savedRooms)
	beforeSeats := room.Seats

	joinedRoom, playerID, token, err := rooms.JoinRoom(room.RoomCode, "路人")
	if err == nil {
		t.Fatal("expected join on playing room to be rejected")
	}
	if err.Error() != "room already started" {
		t.Fatalf("expected room already started, got %v", err)
	}
	if joinedRoom != nil || playerID != "" || token != "" {
		t.Fatalf("expected no join result on rejection, got room=%v playerID=%q token=%q", joinedRoom, playerID, token)
	}
	if rooms.nextPlayer != beforeNextPlayer {
		t.Fatalf("expected nextPlayer to stay %d, got %d", beforeNextPlayer, rooms.nextPlayer)
	}
	if len(repo.savedRooms) != beforeSavedRooms {
		t.Fatalf("expected saved room count to stay %d, got %d", beforeSavedRooms, len(repo.savedRooms))
	}
	if !reflect.DeepEqual(room.Seats, beforeSeats) {
		t.Fatalf("expected seats unchanged, got before=%+v after=%+v", beforeSeats, room.Seats)
	}
}

func TestJoinRoomRejectsFinishedRoomWithoutSideEffects(t *testing.T) {
	sessions := NewSessionService()
	repo := &recordingRoomRepository{}
	rooms := NewRoomService(sessions, repo, nil)
	rooms.roomCodeGenerator = &fixedRoomCodeGenerator{codes: []string{"824613"}}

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
	startedRound.Result = &domain.RoundResult{WinnerSeats: []int{0}}
	_, err = rooms.StartNextRoundByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected finish match error: %v", err)
	}

	beforeNextPlayer := rooms.nextPlayer
	beforeSavedRooms := len(repo.savedRooms)
	beforeSeats := room.Seats

	joinedRoom, playerID, token, err := rooms.JoinRoom(room.RoomCode, "路人")
	if err == nil {
		t.Fatal("expected join on finished room to be rejected")
	}
	if err.Error() != "room already finished" {
		t.Fatalf("expected room already finished, got %v", err)
	}
	if joinedRoom != nil || playerID != "" || token != "" {
		t.Fatalf("expected no join result on rejection, got room=%v playerID=%q token=%q", joinedRoom, playerID, token)
	}
	if rooms.nextPlayer != beforeNextPlayer {
		t.Fatalf("expected nextPlayer to stay %d, got %d", beforeNextPlayer, rooms.nextPlayer)
	}
	if len(repo.savedRooms) != beforeSavedRooms {
		t.Fatalf("expected saved room count to stay %d, got %d", beforeSavedRooms, len(repo.savedRooms))
	}
	if !reflect.DeepEqual(room.Seats, beforeSeats) {
		t.Fatalf("expected seats unchanged, got before=%+v after=%+v", beforeSeats, room.Seats)
	}
}

func TestLeaveRoomByTokenClearsSeatPersistsAndPublishesSnapshot(t *testing.T) {
	repo := &recordingRoomRepository{}
	sessions := NewSessionService(repo)
	broadcaster := &recordingRoomBroadcaster{}
	rooms := NewRoomService(sessions, repo, broadcaster)

	room, _, _, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, joinedPlayerID, joinedToken, err := rooms.JoinRoom(room.RoomCode, "阿强")
	if err != nil {
		t.Fatalf("unexpected join room error: %v", err)
	}
	broadcaster.eventTypes = nil

	updatedRoom, err := rooms.LeaveRoomByToken(room.RoomCode, joinedToken)
	if err != nil {
		t.Fatalf("unexpected leave room error: %v", err)
	}
	if updatedRoom.Seats[1].PlayerID != "" {
		t.Fatalf("expected seat 1 to be cleared, got %s", updatedRoom.Seats[1].PlayerID)
	}
	if updatedRoom.Seats[1].Nickname != "" || updatedRoom.Seats[1].Owner || updatedRoom.Seats[1].Online {
		t.Fatalf("expected cleared seat fields, got %+v", updatedRoom.Seats[1])
	}
	last := repo.savedRooms[len(repo.savedRooms)-1]
	var seats [4]domain.Seat
	if err := json.Unmarshal(last.SeatsJSON, &seats); err != nil {
		t.Fatalf("unexpected unmarshal seats json error: %v", err)
	}
	if seats[1].PlayerID != "" {
		t.Fatalf("expected persisted seat 1 cleared, got %s", seats[1].PlayerID)
	}
	if len(broadcaster.eventTypes) != 1 || broadcaster.eventTypes[0] != "room.snapshot" {
		t.Fatalf("expected one room.snapshot broadcast, got %+v", broadcaster.eventTypes)
	}
	if updatedRoom.Seats[0].PlayerID == joinedPlayerID {
		t.Fatal("expected owner seat to stay unchanged")
	}
}

func TestLeaveRoomByTokenRejectsOwnerWhenOtherPlayersRemain(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)

	room, _, ownerToken, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, err = rooms.JoinRoom(room.RoomCode, "阿强")
	if err != nil {
		t.Fatalf("unexpected join room error: %v", err)
	}

	updatedRoom, err := rooms.LeaveRoomByToken(room.RoomCode, ownerToken)
	if err == nil {
		t.Fatal("expected owner leave to be rejected")
	}
	if updatedRoom != nil {
		t.Fatal("expected no room result on rejected owner leave")
	}
}

func TestLeaveRoomByTokenRejectsPlayingRoom(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)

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

	updatedRoom, err := rooms.LeaveRoomByToken(room.RoomCode, ownerToken)
	if err == nil {
		t.Fatal("expected leave on playing room to be rejected")
	}
	if updatedRoom != nil {
		t.Fatal("expected no room result when leave is rejected")
	}
}

func TestDismissRoomByTokenDeletesRoomAndRuntime(t *testing.T) {
	repo := &recordingRoomRepository{runtimeByRoom: map[string]store.RoomRuntimeModel{"824613": {RoomCode: "824613"}}}
	sessions := NewSessionService(repo)
	rooms := NewRoomService(sessions, repo, nil)

	room, _, ownerToken, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	repo.runtimeByRoom[room.RoomCode] = store.RoomRuntimeModel{RoomCode: room.RoomCode}
	rooms.runtimes.GetOrCreate(room.RoomCode)

	if err := rooms.DismissRoomByToken(room.RoomCode, ownerToken); err != nil {
		t.Fatalf("unexpected dismiss room error: %v", err)
	}
	if _, err := rooms.GetRoom(room.RoomCode); err == nil {
		t.Fatal("expected dismissed room to be removed from memory")
	}
	if repo.deletedRoomCode != room.RoomCode {
		t.Fatalf("expected deleted room code %s, got %s", room.RoomCode, repo.deletedRoomCode)
	}
	if _, err := repo.GetRoomRuntime(room.RoomCode); err == nil {
		t.Fatal("expected runtime snapshot to be deleted")
	}
}

func TestDismissExpiredRoomsRemovesRoomsOpenLongerThanTwentyFourHours(t *testing.T) {
	repo := &recordingRoomRepository{runtimeByRoom: map[string]store.RoomRuntimeModel{}}
	sessions := NewSessionService(repo)
	broadcaster := &recordingRoomBroadcaster{}
	rooms := NewRoomService(sessions, repo, broadcaster)
	now := time.Now()

	waiting, _, _, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	playing, _, _, err := rooms.CreateRoom("阿强", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	fresh, _, _, err := rooms.CreateRoom("阿发", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	waiting.CreatedAt = now.Add(-24*time.Hour - time.Minute)
	waiting.Status = domain.RoomStatusWaiting
	playing.CreatedAt = now.Add(-25 * time.Hour)
	playing.Status = domain.RoomStatusPlaying
	rooms.runtimes.GetOrCreate(playing.RoomCode)
	fresh.CreatedAt = now.Add(-24 * time.Hour)
	repo.runtimeByRoom[playing.RoomCode] = store.RoomRuntimeModel{RoomCode: playing.RoomCode}

	rooms.DismissExpiredRooms(now)

	if _, err := rooms.GetRoom(waiting.RoomCode); err == nil {
		t.Fatal("expected waiting room older than 24 hours to be dismissed")
	}
	if _, err := rooms.GetRoom(playing.RoomCode); err == nil {
		t.Fatal("expected playing room older than 24 hours to be dismissed")
	}
	if _, err := repo.GetRoomRuntime(playing.RoomCode); err != nil {
		t.Fatal("expected expired room runtime to stay in the database")
	}
	saved, err := repo.ListRooms()
	if err != nil {
		t.Fatalf("unexpected list rooms error: %v", err)
	}
	closed := map[string]string{}
	for _, model := range saved {
		closed[model.RoomCode] = model.Status
	}
	if closed[waiting.RoomCode] != string(domain.RoomStatusClosed) || closed[playing.RoomCode] != string(domain.RoomStatusClosed) {
		t.Fatalf("expected expired rooms to be marked closed, got %#v", closed)
	}
	if repo.deletedRoomCode != "" {
		t.Fatalf("expected expired rooms to stay in the database, deleted %s", repo.deletedRoomCode)
	}
	if _, err := rooms.GetRoom(fresh.RoomCode); err != nil {
		t.Fatal("expected a room open for exactly 24 hours to stay")
	}
	if len(broadcaster.eventTypes) != 2 {
		t.Fatalf("expected two dismiss events, got %#v", broadcaster.eventTypes)
	}

	restored := NewRoomService(sessions, repo, nil)
	if err := restored.RestoreFromRepository(); err != nil {
		t.Fatalf("unexpected restore error: %v", err)
	}
	if _, err := restored.GetRoom(waiting.RoomCode); err == nil {
		t.Fatal("expected a closed room to stay out of memory after restore")
	}
	if _, err := restored.GetRoom(fresh.RoomCode); err != nil {
		t.Fatal("expected an open room to be restored")
	}
}

func TestExpiredWaitingAndPlayingRoomsCloseImmediatelyOnLookup(t *testing.T) {
	repo := &recordingRoomRepository{runtimeByRoom: map[string]store.RoomRuntimeModel{}}
	sessions := NewSessionService(repo)
	broadcaster := &recordingRoomBroadcaster{}
	rooms := NewRoomService(sessions, repo, broadcaster)

	user := &domain.User{UserID: "u_exp_1", Nickname: "超时测试", Avatar: "avatar-1", Level: 1}
	waiting, _, waitToken, err := rooms.CreateRoomForUser(user, "超时测试", 8, "avatar-1", domain.RuleSetClassic)
	if err != nil {
		t.Fatalf("unexpected create waiting room error: %v", err)
	}
	waiting.CreatedAt = time.Now().Add(-25 * time.Hour)

	if info, ok := rooms.FindActiveRoom(user.UserID, waiting.RoomCode, waitToken); ok || info != nil {
		t.Fatalf("expected expired waiting room not to be returned by FindActiveRoom, got %+v", info)
	}
	if _, err := rooms.GetRoom(waiting.RoomCode); err == nil {
		t.Fatal("expected expired waiting room to be closed after lookup")
	}

	rooms.SetRoomCodeGenerator(func() string { return "771122" })
	playing, _, playToken, err := rooms.CreateSoloMatchForUser(user, "超时测试", 8, "avatar-1", domain.RuleSetClassic)
	if err != nil {
		t.Fatalf("unexpected create playing room error: %v", err)
	}
	playing.CreatedAt = time.Now().Add(-25 * time.Hour)

	if info, ok := rooms.FindActiveRoom(user.UserID, playing.RoomCode, playToken); ok || info != nil {
		t.Fatalf("expected expired playing room not to be returned by FindActiveRoom, got %+v", info)
	}
	if _, err := rooms.GetRoom(playing.RoomCode); err == nil {
		t.Fatal("expected expired playing room to be closed after FindActiveRoom sweep")
	}

	rooms.SetRoomCodeGenerator(func() string { return "771133" })
	joinWaiting, _, _, err := rooms.CreateRoom("房主老王", 4)
	if err != nil {
		t.Fatalf("unexpected create join waiting room error: %v", err)
	}
	joinWaiting.CreatedAt = time.Now().Add(-25 * time.Hour)
	if _, _, _, err := rooms.JoinRoom(joinWaiting.RoomCode, "路人甲"); err == nil {
		t.Fatal("expected joining an expired waiting room to fail and close it")
	}
}

func TestDismissRoomByTokenRejectsNonOwner(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)

	room, _, _, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, joinedToken, err := rooms.JoinRoom(room.RoomCode, "阿强")
	if err != nil {
		t.Fatalf("unexpected join room error: %v", err)
	}

	if err := rooms.DismissRoomByToken(room.RoomCode, joinedToken); err == nil {
		t.Fatal("expected non-owner dismiss to be rejected")
	}
}

func TestDismissRoomByTokenRejectsPlayingAndFinishedRoom(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)

	room, _, ownerToken, err := rooms.CreateRoom("阿杰", 1)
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
	if err := rooms.DismissRoomByToken(room.RoomCode, ownerToken); err == nil {
		t.Fatal("expected dismiss on playing room to be rejected")
	}

	currentRound, err := rooms.GetCurrentRound(room.RoomCode)
	if err != nil {
		t.Fatalf("unexpected get current round error: %v", err)
	}
	currentRound.Phase = domain.RoundPhaseSettling
	currentRound.Result = &domain.RoundResult{WinnerSeats: []int{0}}
	_, err = rooms.StartNextRoundByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected finish match error: %v", err)
	}
	if err := rooms.DismissRoomByToken(room.RoomCode, ownerToken); err == nil {
		t.Fatal("expected dismiss on finished room to be rejected")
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

func TestMarkSeatOnlineUpdatesSeatAndPublishesRoomSnapshot(t *testing.T) {
	sessions := NewSessionService()
	broadcaster := &recordingRoomBroadcaster{}
	rooms := NewRoomService(sessions, nil, broadcaster)

	room, playerID, _, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	room.Seats[0].Online = false

	updatedRoom, changed, err := rooms.MarkSeatOnline(room.RoomCode, playerID)
	if err != nil {
		t.Fatalf("unexpected mark seat online error: %v", err)
	}
	if !changed {
		t.Fatal("expected online state to change")
	}
	if !updatedRoom.Seats[0].Online {
		t.Fatal("expected owner seat to be online")
	}
	if len(broadcaster.eventTypes) != 1 || broadcaster.eventTypes[0] != "room.snapshot" {
		t.Fatalf("expected one room.snapshot broadcast, got %+v", broadcaster.eventTypes)
	}
}

func TestMarkSeatOfflineUpdatesSeatAndPublishesRoomSnapshot(t *testing.T) {
	sessions := NewSessionService()
	broadcaster := &recordingRoomBroadcaster{}
	rooms := NewRoomService(sessions, nil, broadcaster)

	room, playerID, _, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}

	updatedRoom, changed, err := rooms.MarkSeatOffline(room.RoomCode, playerID)
	if err != nil {
		t.Fatalf("unexpected mark seat offline error: %v", err)
	}
	if !changed {
		t.Fatal("expected online state to change")
	}
	if updatedRoom.Seats[0].Online {
		t.Fatal("expected owner seat to be offline")
	}
	if len(broadcaster.eventTypes) != 1 || broadcaster.eventTypes[0] != "room.snapshot" {
		t.Fatalf("expected one room.snapshot broadcast, got %+v", broadcaster.eventTypes)
	}
}

func TestMarkSeatOnlineDoesNotPublishWhenStateUnchanged(t *testing.T) {
	sessions := NewSessionService()
	broadcaster := &recordingRoomBroadcaster{}
	rooms := NewRoomService(sessions, nil, broadcaster)

	room, playerID, _, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}

	updatedRoom, changed, err := rooms.MarkSeatOnline(room.RoomCode, playerID)
	if err != nil {
		t.Fatalf("unexpected mark seat online error: %v", err)
	}
	if changed {
		t.Fatal("expected online state to remain unchanged")
	}
	if !updatedRoom.Seats[0].Online {
		t.Fatal("expected owner seat to remain online")
	}
	if len(broadcaster.eventTypes) != 0 {
		t.Fatalf("expected no broadcasts, got %+v", broadcaster.eventTypes)
	}
}

func TestMarkSeatOfflineDoesNotPublishWhenStateUnchanged(t *testing.T) {
	sessions := NewSessionService()
	broadcaster := &recordingRoomBroadcaster{}
	rooms := NewRoomService(sessions, nil, broadcaster)

	room, playerID, _, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	room.Seats[0].Online = false

	updatedRoom, changed, err := rooms.MarkSeatOffline(room.RoomCode, playerID)
	if err != nil {
		t.Fatalf("unexpected mark seat offline error: %v", err)
	}
	if changed {
		t.Fatal("expected online state to remain unchanged")
	}
	if updatedRoom.Seats[0].Online {
		t.Fatal("expected owner seat to remain offline")
	}
	if len(broadcaster.eventTypes) != 0 {
		t.Fatalf("expected no broadcasts, got %+v", broadcaster.eventTypes)
	}
}

func TestRestoreFromRepositoryRecoversSessionsAndRoomRuntime(t *testing.T) {
	repo := &recordingRoomRepository{}
	originalSessions := NewSessionService(repo)
	originalRooms := NewRoomService(originalSessions, repo, nil)

	room, ownerPlayerID, ownerToken, err := originalRooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, _ = originalRooms.JoinRoom(room.RoomCode, "阿强")
	_, _, _, _ = originalRooms.JoinRoom(room.RoomCode, "阿明")
	_, _, _, _ = originalRooms.JoinRoom(room.RoomCode, "阿红")

	startedRound, err := originalRooms.StartMatchByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	startedRound.RemainingTileCount = 66
	persistedRound, persistedTimeout, err := originalRooms.ApplyPlayerAction(room.RoomCode, ownerPlayerID, PlayerActionInput{
		Action: domain.ActionDiscard,
		Tile:   startedRound.Hands[0].ConcealedTiles[0],
	})
	if err != nil {
		t.Fatalf("unexpected apply player action error: %v", err)
	}

	restoredSessions := NewSessionService(repo)
	restoredRooms := NewRoomService(restoredSessions, repo, nil)
	if err := restoredRooms.RestoreFromRepository(); err != nil {
		t.Fatalf("unexpected restore from repository error: %v", err)
	}
	if restoredPlayerID, ok := restoredSessions.RestorePlayerID(ownerToken); !ok || restoredPlayerID != ownerPlayerID {
		t.Fatalf("expected token %s to restore player %s, got %s ok=%t", ownerToken, ownerPlayerID, restoredPlayerID, ok)
	}
	restoredRoom, err := restoredRooms.GetRoom(room.RoomCode)
	if err != nil {
		t.Fatalf("unexpected get restored room error: %v", err)
	}
	if restoredRoom.OwnerPlayerID != room.OwnerPlayerID {
		t.Fatalf("expected restored owner %s, got %s", room.OwnerPlayerID, restoredRoom.OwnerPlayerID)
	}
	if restoredRoom.CurrentRound != room.CurrentRound {
		t.Fatalf("expected restored current round %d, got %d", room.CurrentRound, restoredRoom.CurrentRound)
	}
	for _, seat := range restoredRoom.Seats {
		if seat.Online {
			t.Fatal("expected restored seats to default offline")
		}
	}
	restoredRound, err := restoredRooms.GetCurrentRound(room.RoomCode)
	if err != nil {
		t.Fatalf("unexpected get restored round error: %v", err)
	}
	if restoredRound.RoundIndex != persistedRound.RoundIndex {
		t.Fatalf("expected restored round index %d, got %d", persistedRound.RoundIndex, restoredRound.RoundIndex)
	}
	if restoredRound.RemainingTileCount != persistedRound.RemainingTileCount {
		t.Fatalf("expected restored remaining tiles %d, got %d", persistedRound.RemainingTileCount, restoredRound.RemainingTileCount)
	}
	restoredTimeout := restoredRooms.GetRoundTimeout(room.RoomCode)
	if restoredTimeout.TimeoutAction != persistedTimeout.TimeoutAction {
		t.Fatalf("expected restored timeout action %s, got %s", persistedTimeout.TimeoutAction, restoredTimeout.TimeoutAction)
	}
	if restoredTimeout.Version != persistedTimeout.Version {
		t.Fatalf("expected restored timeout version %d, got %d", persistedTimeout.Version, restoredTimeout.Version)
	}
	if restoredTimeout.TimeoutSeconds != persistedTimeout.TimeoutSeconds {
		t.Fatalf("expected restored timeout seconds %d, got %d", persistedTimeout.TimeoutSeconds, restoredTimeout.TimeoutSeconds)
	}
}

func TestRestoreFromRepositorySkipsSoftDeletedRooms(t *testing.T) {
	repo := &recordingRoomRepository{}
	sessions := NewSessionService(repo)
	rooms := NewRoomService(sessions, repo, nil)

	room, _, ownerToken, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	if err := rooms.DismissRoomByToken(room.RoomCode, ownerToken); err != nil {
		t.Fatalf("unexpected dismiss room error: %v", err)
	}

	restoredSessions := NewSessionService(repo)
	restoredRooms := NewRoomService(restoredSessions, repo, nil)
	if err := restoredRooms.RestoreFromRepository(); err != nil {
		t.Fatalf("unexpected restore from repository error: %v", err)
	}
	if _, err := restoredRooms.GetRoom(room.RoomCode); err == nil {
		t.Fatal("expected soft-deleted room to be skipped during restore")
	}
}

func TestRestoreFromRepositoryRecoversSessionsWithoutSoftDeletedRoomAndRuntime(t *testing.T) {
	deletedAt := gorm.DeletedAt{Time: time.Now(), Valid: true}
	repo := &recordingRoomRepository{
		savedRooms: []store.RoomModel{{
			RoomCode:      "824613",
			OwnerPlayerID: "p_001",
			TotalRounds:   8,
			Status:        string(domain.RoomStatusPlaying),
			DeletedAt:     deletedAt,
		}},
		runtimeByRoom: map[string]store.RoomRuntimeModel{
			"824613": {
				RoomCode:  "824613",
				RoundJSON: []byte(`{"roundIndex":1}`),
				DeletedAt: deletedAt,
			},
		},
		sessions: []store.SessionModel{{Token: "token-p_001", PlayerID: "p_001"}},
	}

	restoredSessions := NewSessionService(repo)
	restoredRooms := NewRoomService(restoredSessions, repo, nil)
	if err := restoredRooms.RestoreFromRepository(); err != nil {
		t.Fatalf("unexpected restore from repository error: %v", err)
	}
	if restoredPlayerID, ok := restoredSessions.RestorePlayerID("token-p_001"); !ok || restoredPlayerID != "p_001" {
		t.Fatalf("expected token restoration for soft-deleted room session, got %s ok=%t", restoredPlayerID, ok)
	}
	if _, err := restoredRooms.GetRoom("824613"); err == nil {
		t.Fatal("expected soft-deleted room to stay absent during restore")
	}
	if _, err := restoredRooms.GetCurrentRound("824613"); err == nil {
		t.Fatal("expected soft-deleted runtime to stay absent during restore")
	}
}

func TestStartNextRoundByTokenDeletesPersistedRuntimeWhenMatchEnds(t *testing.T) {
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
	startedRound.Result = &domain.RoundResult{WinnerSeats: []int{0}}

	_, err = rooms.StartNextRoundByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start next round error: %v", err)
	}
	if _, err := repo.GetRoomRuntime(room.RoomCode); err == nil {
		t.Fatal("expected persisted runtime to be deleted when match ends")
	}
}

func TestStartMatchRequiresAtLeastTwoPlayers(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)

	room, ownerID, _, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}

	err = rooms.StartMatch(room.RoomCode, ownerID)
	if err == nil || err.Error() != "at least 2 players required" {
		t.Fatalf("expected at least 2 players required, got %v", err)
	}
}

func TestCreateSoloMatchStartsOnePlayer(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)

	room, ownerID, _, err := rooms.CreateSoloMatch("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected solo create error: %v", err)
	}
	if !room.Solo || room.Status != domain.RoomStatusPlaying {
		t.Fatalf("expected a started solo room, got %+v", room)
	}
	round, err := rooms.GetCurrentRound(room.RoomCode)
	if err != nil {
		t.Fatalf("unexpected current round error: %v", err)
	}
	if seats := round.GetActiveSeatIndices(); len(seats) != 1 || seats[0] != 0 || room.OwnerPlayerID != ownerID {
		t.Fatalf("expected only the owner seat, got %#v", seats)
	}
}

func TestStartMatchAllowsTwoOccupiedSeats(t *testing.T) {
	sessions := NewSessionService()
	rooms := NewRoomService(sessions, nil, nil)

	room, _, ownerToken, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, _ = rooms.JoinRoom(room.RoomCode, "阿强")

	round, err := rooms.StartMatchByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	if activeSeatIndices := round.GetActiveSeatIndices(); len(activeSeatIndices) != 2 || activeSeatIndices[0] != 0 || activeSeatIndices[1] != 1 {
		t.Fatalf("expected active seats [0 1], got %v", activeSeatIndices)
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
	if activeSeatIndices := round.GetActiveSeatIndices(); len(activeSeatIndices) != 4 {
		t.Fatalf("expected 4 active seats, got %v", activeSeatIndices)
	}
	snapshot := rooms.GetRoundTimeout(room.RoomCode)
	if snapshot.TimeoutAction != "auto_discard" {
		t.Fatalf("expected acting timeout action auto_discard, got %s", snapshot.TimeoutAction)
	}
	if snapshot.TimeoutSeconds == 0 {
		t.Fatal("expected acting timeout seconds to be initialized")
	}
	if snapshot.DeadlineAt.IsZero() {
		t.Fatal("expected acting timeout deadline to be initialized")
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

	startedRound, err := rooms.StartMatchByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	if len(repo.savedRooms) != 1 {
		t.Fatalf("expected one active persisted room record, got %d", len(repo.savedRooms))
	}
	last := repo.savedRooms[0]
	if last.RoomCode != room.RoomCode {
		t.Fatalf("expected saved room code %s, got %s", room.RoomCode, last.RoomCode)
	}
	if last.Status != "playing" {
		t.Fatalf("expected saved status playing, got %s", last.Status)
	}
	if last.CurrentRound != 1 {
		t.Fatalf("expected saved current round 1, got %d", last.CurrentRound)
	}
	runtimeModel, err := repo.GetRoomRuntime(room.RoomCode)
	if err != nil {
		t.Fatalf("expected runtime snapshot to be persisted: %v", err)
	}
	if runtimeModel.TimeoutAction != string(runtime.TimeoutActionAutoDiscard) {
		t.Fatalf("expected persisted timeout action auto_discard, got %s", runtimeModel.TimeoutAction)
	}
	if runtimeModel.TimeoutVersion == 0 {
		t.Fatal("expected persisted timeout version")
	}
	var persistedRound domain.RoundState
	if err := json.Unmarshal(runtimeModel.RoundJSON, &persistedRound); err != nil {
		t.Fatalf("unexpected unmarshal persisted round error: %v", err)
	}
	if persistedRound.RoundIndex != startedRound.RoundIndex {
		t.Fatalf("expected persisted round index %d, got %d", startedRound.RoundIndex, persistedRound.RoundIndex)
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

func TestRoundLogKeepsOpeningAndAcceptedOrRejectedActions(t *testing.T) {
	sessions := NewSessionService()
	repo := &recordingRoomRepository{}
	rooms := NewRoomService(sessions, repo, nil)

	room, ownerID, ownerToken, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	if _, _, _, err := rooms.JoinRoom(room.RoomCode, "阿强"); err != nil {
		t.Fatalf("unexpected join room error: %v", err)
	}
	round, err := rooms.StartMatchByToken(room.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	dealer := round.DealerSeatIndex
	discarded := round.Hands[dealer].ConcealedTiles[0]
	if _, _, err := rooms.ApplyPlayerAction(room.RoomCode, ownerID, PlayerActionInput{
		Action: domain.ActionDiscard,
		Tile:   discarded,
	}); err != nil {
		t.Fatalf("unexpected discard error: %v", err)
	}
	if _, _, err := rooms.ApplyPlayerAction(room.RoomCode, ownerID, PlayerActionInput{
		Action: domain.ActionDiscard,
		Tile:   "9W",
	}); err == nil {
		t.Fatal("expected a second discard to be rejected")
	}

	log, err := rooms.GetRoundLog(room.RoomCode, 1)
	if err != nil {
		t.Fatalf("unexpected round log error: %v", err)
	}
	var opening domain.RoundState
	if err := json.Unmarshal(log.Opening, &opening); err != nil {
		t.Fatalf("unexpected opening decode error: %v", err)
	}
	if len(opening.Wall) == 0 || len(opening.Hands[dealer].ConcealedTiles) != 14 {
		t.Fatalf("expected opening hands and wall, got wall %d hand %d", len(opening.Wall), len(opening.Hands[dealer].ConcealedTiles))
	}
	if len(log.Actions) < 2 {
		t.Fatalf("expected discard and rejection, got %+v", log.Actions)
	}
	if log.Actions[0].Action != string(domain.ActionDiscard) || !log.Actions[0].Accepted || log.Actions[0].Source != "player" || log.Actions[0].Nickname != "阿杰" || log.Actions[0].Tile != string(discarded) {
		t.Fatalf("unexpected accepted discard %+v", log.Actions[0])
	}
	rejected := log.Actions[len(log.Actions)-1]
	if rejected.Accepted || rejected.RejectReason == "" {
		t.Fatalf("expected rejected action to be kept, got %+v", rejected)
	}
	if len(repo.openings) != 1 || len(repo.actions) < 2 {
		t.Fatalf("expected persisted opening and actions, got openings %d actions %d", len(repo.openings), len(repo.actions))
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
	events := broadcaster.eventTypes
	if len(events) < 3 {
		t.Fatalf("expected start events after join snapshots, got %+v", events)
	}
	events = events[len(events)-3:]
	if events[0] != "room.snapshot" {
		t.Fatalf("expected first event room.snapshot, got %s", events[0])
	}
	if events[1] != "room.match_started" {
		t.Fatalf("expected second event room.match_started, got %s", events[1])
	}
	if events[2] != "table.snapshot" {
		t.Fatalf("expected third event table.snapshot, got %s", events[2])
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
	if snapshot := rooms.GetRoundTimeout(room.RoomCode); snapshot.TimeoutAction != "auto_discard" {
		t.Fatalf("expected next round timeout action auto_discard, got %s", snapshot.TimeoutAction)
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

func TestProcessRoundTimeoutAutoDiscardsFirstTile(t *testing.T) {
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
	round.Hands[0] = domain.HandState{ConcealedTiles: []domain.Tile{"2W", "5T"}}
	round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"1W"}}
	round.Wall = []domain.Tile{"8W", "9W"}
	round.RemainingTileCount = 2
	runtimeState := rooms.runtimes.GetOrCreate(room.RoomCode)
	if _, _, err := runtimeState.MutateCurrentRound(func(current *domain.RoundState) error {
		current.Hands[0] = domain.HandState{ConcealedTiles: []domain.Tile{"2W", "5T"}}
		current.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"1W"}}
		current.Wall = []domain.Tile{"8W", "9W"}
		current.RemainingTileCount = 2
		return nil
	}, rooms.nextTimeoutPlan); err != nil {
		t.Fatalf("unexpected runtime round sync error: %v", err)
	}

	if err := rooms.ProcessRoundTimeout(room.RoomCode); err != nil {
		t.Fatalf("unexpected process timeout error: %v", err)
	}
	if round.Phase != domain.RoundPhaseActing {
		t.Fatalf("expected phase acting after auto discard with no reactions, got %s", round.Phase)
	}
	if round.CurrentTurnSeatIndex != 1 {
		t.Fatalf("expected current turn seat 1 after auto discard, got %d", round.CurrentTurnSeatIndex)
	}
	if round.LatestDiscard != domain.Tile("2W") {
		t.Fatalf("expected latest discard 2W, got %s", round.LatestDiscard)
	}
	if got := len(round.Hands[0].ConcealedTiles); got != 1 {
		t.Fatalf("expected 1 concealed tile left, got %d", got)
	}
	if round.Hands[0].ConcealedTiles[0] != domain.Tile("5T") {
		t.Fatalf("expected remaining tile 5T, got %s", round.Hands[0].ConcealedTiles[0])
	}
	if round.Hands[1].LatestDraw != domain.Tile("9W") {
		t.Fatalf("expected next seat latest draw 9W, got %s", round.Hands[1].LatestDraw)
	}
	if snapshot := rooms.GetRoundTimeout(room.RoomCode); snapshot.TimeoutAction != "auto_discard" {
		t.Fatalf("expected timeout action auto_discard after immediate advance, got %s", snapshot.TimeoutAction)
	}
}

func TestProcessRoundTimeoutAutoPassesRemainingCandidates(t *testing.T) {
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
	round.Phase = domain.RoundPhaseResponding
	round.CurrentTurnSeatIndex = 0
	round.Wall = []domain.Tile{"3W", "8T"}
	round.RemainingTileCount = 2
	round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"1W", "2W"}}
	round.ReactionWindow = &domain.ReactionWindow{
		WindowID:        "rw-1",
		SourceSeatIndex: 0,
		Tile:            domain.Tile("5T"),
		CandidateActionsBySeat: map[int][]domain.ActionType{
			1: {domain.ActionPass},
			2: {domain.ActionPass},
			3: {domain.ActionPass},
		},
		ResponsesBySeat: map[int]domain.ActionType{
			1: domain.ActionPass,
		},
	}
	runtimeState := rooms.runtimes.GetOrCreate(room.RoomCode)
	if _, _, err := runtimeState.MutateCurrentRound(func(current *domain.RoundState) error {
		return nil
	}, rooms.nextTimeoutPlan); err != nil {
		t.Fatalf("unexpected timeout reset error: %v", err)
	}

	if err := rooms.ProcessRoundTimeout(room.RoomCode); err != nil {
		t.Fatalf("unexpected process timeout error: %v", err)
	}
	if round.Phase != domain.RoundPhaseActing {
		t.Fatalf("expected phase acting after auto pass resolve, got %s", round.Phase)
	}
	if round.CurrentTurnSeatIndex != 1 {
		t.Fatalf("expected current turn seat 1, got %d", round.CurrentTurnSeatIndex)
	}
	if got := round.ReactionWindow.ResponsesBySeat[2]; got != domain.ActionPass {
		t.Fatalf("expected seat 2 auto pass, got %s", got)
	}
	if got := round.ReactionWindow.ResponsesBySeat[3]; got != domain.ActionPass {
		t.Fatalf("expected seat 3 auto pass, got %s", got)
	}
}

func TestApplyPlayerActionUpdatesTimeoutAfterDiscard(t *testing.T) {
	sessions := NewSessionService()
	broadcaster := &recordingRoomBroadcaster{}
	rooms := NewRoomService(sessions, nil, broadcaster)

	room, ownerPlayerID, ownerToken, err := rooms.CreateRoom("阿杰", 8)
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
	round.Hands[0] = domain.HandState{ConcealedTiles: []domain.Tile{"5T"}}
	round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "1W"}}
	broadcaster.eventTypes = nil

	updatedRound, timeout, err := rooms.ApplyPlayerAction(room.RoomCode, ownerPlayerID, PlayerActionInput{
		Action: domain.ActionDiscard,
		Tile:   domain.Tile("5T"),
	})
	if err != nil {
		t.Fatalf("unexpected apply player action error: %v", err)
	}
	if updatedRound.Phase != domain.RoundPhaseResponding {
		t.Fatalf("expected phase responding after discard, got %s", updatedRound.Phase)
	}
	if updatedRound.LatestDiscard != domain.Tile("5T") {
		t.Fatalf("expected latest discard 5T, got %s", updatedRound.LatestDiscard)
	}
	if timeout.TimeoutAction != runtime.TimeoutActionAutoPass {
		t.Fatalf("expected timeout action auto_pass, got %s", timeout.TimeoutAction)
	}
	if timeout.TimeoutSeconds != respondingTimeoutSeconds {
		t.Fatalf("expected timeout seconds %d, got %d", respondingTimeoutSeconds, timeout.TimeoutSeconds)
	}
	if len(broadcaster.eventTypes) != 1 || broadcaster.eventTypes[0] != "table.snapshot" {
		t.Fatalf("expected one table.snapshot broadcast, got %+v", broadcaster.eventTypes)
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
			{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰"},
			{SeatIndex: 1, PlayerID: "p_002", Nickname: "阿强"},
			{SeatIndex: 2, PlayerID: "p_003", Nickname: "阿明"},
			{SeatIndex: 3, PlayerID: "p_004", Nickname: "阿红"},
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
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰"}
	room.Seats[1] = domain.Seat{SeatIndex: 1, PlayerID: "p_002", Nickname: "阿强"}
	room.Seats[2] = domain.Seat{SeatIndex: 2, PlayerID: "p_003", Nickname: "阿明"}
	room.Seats[3] = domain.Seat{SeatIndex: 3, PlayerID: "p_004", Nickname: "阿红"}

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
	deletedRoomCode     string
	runtimeByRoom       map[string]store.RoomRuntimeModel
	savedRoundResults   []store.RoundResultModel
	savedMatchSummaries []store.MatchSummaryModel
	sessions            []store.SessionModel
	openings            []store.RoundOpeningModel
	actions             []store.RoundActionLogModel
}

func (r *recordingRoomRepository) SaveRoom(model store.RoomModel) error {
	for i := range r.savedRooms {
		if r.savedRooms[i].RoomCode == model.RoomCode {
			model.ID = r.savedRooms[i].ID
			model.CreatedAt = r.savedRooms[i].CreatedAt
			model.DeletedAt = store.RoomModel{}.DeletedAt
			r.savedRooms[i] = model
			return nil
		}
	}
	r.savedRooms = append(r.savedRooms, model)
	return nil
}

func (r *recordingRoomRepository) ListRooms() ([]store.RoomModel, error) {
	rooms := make([]store.RoomModel, 0, len(r.savedRooms))
	for _, model := range r.savedRooms {
		if model.DeletedAt.Valid {
			continue
		}
		rooms = append(rooms, model)
	}
	return rooms, nil
}

func (r *recordingRoomRepository) DeleteRoom(roomCode string) error {
	r.deletedRoomCode = roomCode
	for i := range r.savedRooms {
		if r.savedRooms[i].RoomCode == roomCode {
			r.savedRooms[i].DeletedAt.Valid = true
			return nil
		}
	}
	return nil
}

func (r *recordingRoomRepository) SaveRoomRuntime(model store.RoomRuntimeModel) error {
	if r.runtimeByRoom == nil {
		r.runtimeByRoom = map[string]store.RoomRuntimeModel{}
	}
	if existing, ok := r.runtimeByRoom[model.RoomCode]; ok {
		model.ID = existing.ID
		model.CreatedAt = existing.CreatedAt
	}
	model.DeletedAt = store.RoomRuntimeModel{}.DeletedAt
	r.runtimeByRoom[model.RoomCode] = model
	return nil
}

func (r *recordingRoomRepository) GetRoomRuntime(roomCode string) (store.RoomRuntimeModel, error) {
	if r.runtimeByRoom == nil {
		return store.RoomRuntimeModel{}, fmt.Errorf("room runtime not found")
	}
	model, ok := r.runtimeByRoom[roomCode]
	if !ok || model.DeletedAt.Valid {
		return store.RoomRuntimeModel{}, fmt.Errorf("room runtime not found")
	}
	return model, nil
}

func (r *recordingRoomRepository) DeleteRoomRuntime(roomCode string) error {
	if r.runtimeByRoom != nil {
		model, ok := r.runtimeByRoom[roomCode]
		if ok {
			model.DeletedAt.Valid = true
			r.runtimeByRoom[roomCode] = model
		}
	}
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

func (r *recordingRoomRepository) SaveSession(model store.SessionModel) error {
	for i := range r.sessions {
		if r.sessions[i].Token == model.Token {
			r.sessions[i] = model
			return nil
		}
	}
	r.sessions = append(r.sessions, model)
	return nil
}

func (r *recordingRoomRepository) ListSessions() ([]store.SessionModel, error) {
	return append([]store.SessionModel(nil), r.sessions...), nil
}

func (r *recordingRoomRepository) SaveRoundOpening(model store.RoundOpeningModel) error {
	for _, existing := range r.openings {
		if existing.RoomCode == model.RoomCode && existing.RoundIndex == model.RoundIndex {
			return nil
		}
	}
	r.openings = append(r.openings, model)
	return nil
}

func (r *recordingRoomRepository) GetRoundOpening(roomCode string, roundIndex int) (store.RoundOpeningModel, error) {
	for _, model := range r.openings {
		if model.RoomCode == roomCode && model.RoundIndex == roundIndex {
			return model, nil
		}
	}
	return store.RoundOpeningModel{}, fmt.Errorf("round log not found")
}

func (r *recordingRoomRepository) AppendRoundAction(model store.RoundActionLogModel) error {
	r.actions = append(r.actions, model)
	return nil
}

func (r *recordingRoomRepository) ListRoundActions(roomCode string, roundIndex int) ([]store.RoundActionLogModel, error) {
	actions := make([]store.RoundActionLogModel, 0)
	for _, model := range r.actions {
		if model.RoomCode == roomCode && model.RoundIndex == roundIndex {
			actions = append(actions, model)
		}
	}
	return actions, nil
}

func (r *recordingRoomRepository) MaxRoundActionSeq(roomCode string, roundIndex int) (int, error) {
	maxSeq := 0
	for _, model := range r.actions {
		if model.RoomCode == roomCode && model.RoundIndex == roundIndex && model.Seq > maxSeq {
			maxSeq = model.Seq
		}
	}
	return maxSeq, nil
}

type recordingRoomBroadcaster struct {
	eventTypes []string
	effects    []domain.TableEffect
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

func (r *recordingRoomBroadcaster) PublishTableSnapshotForRoom(_ *domain.Room, _ *domain.RoundState, _ map[int]int) {
	r.eventTypes = append(r.eventTypes, "table.snapshot")
}

func (r *recordingRoomBroadcaster) PublishTableSnapshotWithTimeoutForRoom(_ *domain.Room, _ *domain.RoundState, _ map[int]int, _ runtime.TimeoutSnapshot) {
	r.eventTypes = append(r.eventTypes, "table.snapshot")
}

func (r *recordingRoomBroadcaster) PublishRoomDismissed(_ string) {
	r.eventTypes = append(r.eventTypes, "room.dismissed")
}

func (r *recordingRoomBroadcaster) PublishContinueVote(_ string, _ *domain.ContinueVote) {
	r.eventTypes = append(r.eventTypes, "room.continue_vote")
}

func (r *recordingRoomBroadcaster) PublishTableEffect(_ string, effect domain.TableEffect) {
	r.eventTypes = append(r.eventTypes, "table.effect")
	r.effects = append(r.effects, effect)
}
