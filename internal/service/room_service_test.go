package service

import (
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

type recordingRoomRepository struct {
    savedRooms []store.RoomModel
}

func (r *recordingRoomRepository) SaveRoom(model store.RoomModel) error {
    r.savedRooms = append(r.savedRooms, model)
    return nil
}

func (r *recordingRoomRepository) SaveRoundResult(store.RoundResultModel) error {
    return nil
}

func (r *recordingRoomRepository) SaveMatchSummary(store.MatchSummaryModel) error {
    return nil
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

func (r *recordingRoomBroadcaster) PublishTableSnapshot(_ string, _ int, _ *domain.RoundState) {
    r.eventTypes = append(r.eventTypes, "table.snapshot")
}
