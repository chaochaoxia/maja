package ws

import (
	"bytes"
	"encoding/json"
	"errors"
	"maja/internal/domain"
	"maja/internal/runtime"
	"maja/internal/service"
	"maja/internal/store"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

func TestRoomSnapshotEventNameIsStable(t *testing.T) {
	if EventRoomSnapshot != "room.snapshot" {
		t.Fatalf("expected room.snapshot, got %s", EventRoomSnapshot)
	}
}

func TestHubPublishesRoomSnapshotEvent(t *testing.T) {
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", Status: domain.RoomStatusWaiting}

	hub.PublishRoomSnapshot(room)

	events := hub.SnapshotEvents()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].Type != EventRoomSnapshot {
		t.Fatalf("expected room.snapshot, got %s", events[0].Type)
	}
}

func TestHubPublishesMatchStartedEvent(t *testing.T) {
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", Status: domain.RoomStatusPlaying, CurrentRound: 1}

	hub.PublishMatchStarted(room)

	events := hub.SnapshotEvents()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].Type != EventMatchStarted {
		t.Fatalf("expected room.match_started, got %s", events[0].Type)
	}
}

func TestHubPublishesTableSnapshotEvent(t *testing.T) {
	hub := NewHub()
	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseActing
	round.RemainingTileCount = 83

	hub.PublishTableSnapshot("824613", 8, round)

	events := hub.SnapshotEvents()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].Type != EventTableSnapshot {
		t.Fatalf("expected table.snapshot, got %s", events[0].Type)
	}
}

func TestTableSnapshotJSONUsesEmptyArraysForActionLists(t *testing.T) {
	sessions := service.NewSessionService()
	rooms := service.NewRoomService(sessions, nil, NewHub())
	room, _, token, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, joinedPlayerID, _, err := rooms.JoinRoom(room.RoomCode, "林叔")
	if err != nil {
		t.Fatalf("unexpected join room error: %v", err)
	}
	round, err := rooms.StartMatchByToken(room.RoomCode, token)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	snapshot, ok := BuildTableSnapshot(room, round, joinedPlayerID, runtime.TimeoutSnapshot{})
	if !ok {
		t.Fatal("expected table snapshot")
	}
	payload, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("unexpected marshal error: %v", err)
	}
	if bytes.Contains(payload, []byte(`"selfActions":null`)) {
		t.Fatalf("expected selfActions to serialize as array, got %s", string(payload))
	}
}

func TestTableSnapshotUsesFrontendMappableTileLabels(t *testing.T) {
	sessions := service.NewSessionService()
	rooms := service.NewRoomService(sessions, nil, NewHub())
	room, ownerPlayerID, token, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, err = rooms.JoinRoom(room.RoomCode, "林叔")
	if err != nil {
		t.Fatalf("unexpected join room error: %v", err)
	}
	round, err := rooms.StartMatchByToken(room.RoomCode, token)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	snapshot, ok := BuildTableSnapshot(room, round, ownerPlayerID, runtime.TimeoutSnapshot{})
	if !ok {
		t.Fatal("expected table snapshot")
	}
	if len(snapshot.HandTiles) == 0 {
		t.Fatal("expected hand tiles in snapshot")
	}
	for _, tile := range snapshot.HandTiles {
		if tile == "T" {
			t.Fatalf("expected frontend-mappable tile label, got placeholder %q", tile)
		}
	}
}

func TestTableSnapshotUsesRealTileFacesForMelds(t *testing.T) {
	sessions := service.NewSessionService()
	rooms := service.NewRoomService(sessions, nil, NewHub())
	room, _, token, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, joinedPlayerID, _, err := rooms.JoinRoom(room.RoomCode, "林叔")
	if err != nil {
		t.Fatalf("unexpected join room error: %v", err)
	}
	round, err := rooms.StartMatchByToken(room.RoomCode, token)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	round.Hands[1].Melds = [][]domain.Tile{{"5T", "5T", "5T"}, {"东", "东", "东", "东"}}

	snapshot, ok := BuildTableSnapshot(room, round, joinedPlayerID, runtime.TimeoutSnapshot{})
	if !ok {
		t.Fatal("expected table snapshot")
	}
	payload, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("unexpected marshal error: %v", err)
	}
	if !bytes.Contains(payload, []byte(`"melds":[["5条","5条","5条"],["东","东","东","东"]]`)) {
		t.Fatalf("expected real meld tile faces, got %s", string(payload))
	}
}

func TestTableSnapshotExposesHuActionsForDiscardResponse(t *testing.T) {
	sessions := service.NewSessionService()
	rooms := service.NewRoomService(sessions, nil, NewHub())
	room, _, token, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, joinedPlayerID, _, err := rooms.JoinRoom(room.RoomCode, "林叔")
	if err != nil {
		t.Fatalf("unexpected join room error: %v", err)
	}
	round, err := rooms.StartMatchByToken(room.RoomCode, token)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	round.Phase = domain.RoundPhaseResponding
	round.ReactionWindow = &domain.ReactionWindow{
		WindowID:        "rw-1",
		SourceSeatIndex: 0,
		Tile:            domain.Tile("6T"),
		CandidateActionsBySeat: map[int][]domain.ActionType{
			1: {domain.ActionHu},
		},
		ResponsesBySeat: map[int]domain.ActionType{},
	}
	round.Hands[1] = domain.HandState{
		ConcealedTiles: []domain.Tile{"3W", "3W", "5B", "5B", "5B", "4T", "5T"},
		Melds:          [][]domain.Tile{{"1W", "1W", "1W"}, {"2T", "2T", "2T"}},
	}

	snapshot, ok := BuildTableSnapshot(room, round, joinedPlayerID, runtime.TimeoutSnapshot{})
	if !ok {
		t.Fatal("expected table snapshot")
	}
	foundHu := false
	foundPass := false
	for _, action := range snapshot.SelfActions {
		if action.Type == string(domain.ActionHu) {
			foundHu = true
		}
		if action.Type == string(domain.ActionPass) {
			foundPass = true
		}
	}
	if !foundHu || !foundPass {
		t.Fatalf("expected hu and pass actions, got %+v", snapshot.SelfActions)
	}
}

func TestTableSnapshotDoesNotExposeHuForInvalidDiscardResponse(t *testing.T) {
	sessions := service.NewSessionService()
	rooms := service.NewRoomService(sessions, nil, NewHub())
	room, _, token, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, joinedPlayerID, _, err := rooms.JoinRoom(room.RoomCode, "林叔")
	if err != nil {
		t.Fatalf("unexpected join room error: %v", err)
	}
	round, err := rooms.StartMatchByToken(room.RoomCode, token)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	round.Phase = domain.RoundPhaseResponding
	round.ReactionWindow = &domain.ReactionWindow{
		WindowID:        "rw-1",
		SourceSeatIndex: 0,
		Tile:            domain.Tile("5T"),
		CandidateActionsBySeat: map[int][]domain.ActionType{
			1: {domain.ActionHu},
		},
		ResponsesBySeat: map[int]domain.ActionType{},
	}
	round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"5T"}}

	snapshot, ok := BuildTableSnapshot(room, round, joinedPlayerID, runtime.TimeoutSnapshot{})
	if !ok {
		t.Fatal("expected table snapshot")
	}
	for _, action := range snapshot.SelfActions {
		if action.Type == string(domain.ActionHu) {
			t.Fatalf("expected invalid discard response hand to omit hu, got %+v", snapshot.SelfActions)
		}
	}
}

func TestTableSnapshotExposesHuActionForSelfDraw(t *testing.T) {
	sessions := service.NewSessionService()
	rooms := service.NewRoomService(sessions, nil, NewHub())
	room, ownerPlayerID, token, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, err = rooms.JoinRoom(room.RoomCode, "林叔")
	if err != nil {
		t.Fatalf("unexpected join room error: %v", err)
	}
	round, err := rooms.StartMatchByToken(room.RoomCode, token)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 0
	round.LatestDraw = domain.Tile("4T")
	round.Hands[0] = domain.HandState{
		ConcealedTiles: []domain.Tile{"3W", "3W", "3W", "4T", "4T", "5B", "5B", "5B"},
		Melds:          [][]domain.Tile{{"1W", "1W", "1W"}, {"2T", "2T", "2T"}},
		LatestDraw:     domain.Tile("4T"),
	}

	snapshot, ok := BuildTableSnapshot(room, round, ownerPlayerID, runtime.TimeoutSnapshot{})
	if !ok {
		t.Fatal("expected table snapshot")
	}
	foundHu := false
	for _, action := range snapshot.SelfActions {
		if action.Type == string(domain.ActionHu) {
			foundHu = true
		}
	}
	if !foundHu {
		t.Fatalf("expected self draw hu action, got %+v", snapshot.SelfActions)
	}
}

func TestTableSnapshotDoesNotExposeHuForInvalidSelfDraw(t *testing.T) {
	sessions := service.NewSessionService()
	rooms := service.NewRoomService(sessions, nil, NewHub())
	room, ownerPlayerID, token, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, err = rooms.JoinRoom(room.RoomCode, "林叔")
	if err != nil {
		t.Fatalf("unexpected join room error: %v", err)
	}
	round, err := rooms.StartMatchByToken(room.RoomCode, token)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 0
	round.LatestDraw = domain.Tile("2W")
	round.Hands[0] = domain.HandState{ConcealedTiles: []domain.Tile{"2W"}, LatestDraw: domain.Tile("2W")}

	snapshot, ok := BuildTableSnapshot(room, round, ownerPlayerID, runtime.TimeoutSnapshot{})
	if !ok {
		t.Fatal("expected table snapshot")
	}
	for _, action := range snapshot.SelfActions {
		if action.Type == string(domain.ActionHu) {
			t.Fatalf("expected invalid self draw hand to omit hu, got %+v", snapshot.SelfActions)
		}
	}
}

func TestTableSnapshotExposesAnKongActionWhenPlayerHasFourMatchingTiles(t *testing.T) {
	sessions := service.NewSessionService()
	rooms := service.NewRoomService(sessions, nil, NewHub())
	room, ownerPlayerID, token, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	_, _, _, err = rooms.JoinRoom(room.RoomCode, "林叔")
	if err != nil {
		t.Fatalf("unexpected join room error: %v", err)
	}
	round, err := rooms.StartMatchByToken(room.RoomCode, token)
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 0
	round.LatestDraw = domain.Tile("3W")
	round.Hands[0] = domain.HandState{
		ConcealedTiles: []domain.Tile{"3W", "3W", "3W", "3W", "1W"},
		LatestDraw:     domain.Tile("3W"),
	}

	snapshot, ok := BuildTableSnapshot(room, round, ownerPlayerID, runtime.TimeoutSnapshot{})
	if !ok {
		t.Fatal("expected table snapshot")
	}
	foundAnKong := false
	for _, action := range snapshot.SelfActions {
		if action.Type == string(domain.ActionAnKong) && action.Tile == "3W" {
			foundAnKong = true
		}
	}
	if !foundAnKong {
		t.Fatalf("expected an_kong action for 3W, got %+v", snapshot.SelfActions)
	}
}

func TestHubPublishesTableSnapshotTimeoutMetadata(t *testing.T) {
	hub := NewHub()
	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseActing
	round.RemainingTileCount = 83

	hub.PublishTableSnapshotWithTimeout("824613", 8, round, runtime.TimeoutSnapshot{
		DeadlineAt:     time.Date(2026, 5, 6, 12, 0, 0, 0, time.UTC),
		TimeoutSeconds: 15,
		TimeoutAction:  runtime.TimeoutActionAutoDiscard,
		Version:        1,
	})

	event, ok := hub.LatestTableSnapshot("824613")
	if !ok {
		t.Fatal("expected latest table snapshot")
	}
	payload, err := json.Marshal(event.Data)
	if err != nil {
		t.Fatalf("unexpected marshal event data error: %v", err)
	}
	var snapshot TableSnapshot
	if err := json.Unmarshal(payload, &snapshot); err != nil {
		t.Fatalf("unexpected unmarshal table snapshot error: %v", err)
	}
	if snapshot.TimeoutSeconds != 15 {
		t.Fatalf("expected timeout seconds 15, got %d", snapshot.TimeoutSeconds)
	}
	if snapshot.TimeoutAction != TimeoutActionAutoDiscard {
		t.Fatalf("expected timeout action auto_discard, got %s", snapshot.TimeoutAction)
	}
	if snapshot.DeadlineAt != "2026-05-06T12:00:00Z" {
		t.Fatalf("expected deadline 2026-05-06T12:00:00Z, got %s", snapshot.DeadlineAt)
	}
}

func TestHubReturnsLatestMatchSummaryByRoomCode(t *testing.T) {
	hub := NewHub()
	hub.PublishMatchSummary("111111", domain.MatchSummary{Rankings: []domain.PlayerRanking{{Nickname: "甲", Score: 4}}})
	hub.PublishMatchSummary("222222", domain.MatchSummary{Rankings: []domain.PlayerRanking{{Nickname: "乙", Score: 8}}})

	event, ok := hub.LatestMatchSummary("111111")
	if !ok {
		t.Fatal("expected match summary for room 111111")
	}
	if event.Type != EventMatchSummary {
		t.Fatalf("expected match.summary, got %s", event.Type)
	}
	payload, err := json.Marshal(event.Data)
	if err != nil {
		t.Fatalf("unexpected marshal event data error: %v", err)
	}
	var replay MatchSummarySnapshot
	if err := json.Unmarshal(payload, &replay); err != nil {
		t.Fatalf("unexpected unmarshal match summary error: %v", err)
	}
	if replay.RoomCode != "111111" {
		t.Fatalf("expected roomCode 111111, got %s", replay.RoomCode)
	}
	if len(replay.Summary.Rankings) != 1 || replay.Summary.Rankings[0].Nickname != "甲" {
		t.Fatalf("expected room 111111 summary for 甲, got %+v", replay.Summary.Rankings)
	}
}

func TestHandlerConnectsAndSendsInitialRoomSnapshot(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_001")
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusWaiting}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}

	handler := NewHandler(&stubRoomQuery{room: room}, sessions, NewHub())
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	var event Event
	if err := conn.ReadJSON(&event); err != nil {
		t.Fatalf("unexpected read json error: %v", err)
	}
	if event.Type != EventRoomSnapshot {
		t.Fatalf("expected room.snapshot, got %s", event.Type)
	}

	payload, err := json.Marshal(event.Data)
	if err != nil {
		t.Fatalf("unexpected marshal event data error: %v", err)
	}
	var snapshot domain.Room
	if err := json.Unmarshal(payload, &snapshot); err != nil {
		t.Fatalf("unexpected unmarshal room snapshot error: %v", err)
	}
	if snapshot.RoomCode != "824613" {
		t.Fatalf("expected room code 824613, got %s", snapshot.RoomCode)
	}
}

func TestHandlerConnectsAndReplaysCurrentTableSnapshotForPlayingRoom(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_001")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusPlaying, CurrentRound: 1, TotalRounds: 8}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}

	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseActing
	round.RemainingTileCount = 83
	hub.PublishTableSnapshot("824613", 8, round)

	handler := NewHandler(&stubRoomQuery{room: room}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	assertNextTableSnapshot(t, conn, "824613", 1, 8, 83, domain.RoundPhaseActing)
}

func TestHandlerConnectsAndLoadsCurrentTableSnapshotForPlayingRoomWithoutHubCache(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_001")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusPlaying, CurrentRound: 1, TotalRounds: 8}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}

	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseActing
	round.RemainingTileCount = 83

	handler := NewHandler(&stubRoomQuery{room: room, round: round}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	assertNextTableSnapshot(t, conn, "824613", 1, 8, 83, domain.RoundPhaseActing)
}

func TestHandlerConnectsAndLoadsCurrentTableSnapshotWithTimeoutMetadata(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_001")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusPlaying, CurrentRound: 1, TotalRounds: 8}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}

	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseActing
	round.RemainingTileCount = 83
	hub.PublishTableSnapshotWithTimeout("824613", 8, round, runtime.TimeoutSnapshot{
		DeadlineAt:     time.Date(2026, 5, 6, 12, 0, 0, 0, time.UTC),
		TimeoutSeconds: 15,
		TimeoutAction:  runtime.TimeoutActionAutoDiscard,
		Version:        1,
	})

	handler := NewHandler(&stubRoomQuery{room: room}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	assertNextTableSnapshotWithTimeout(t, conn, "824613", 1, 8, 83, domain.RoundPhaseActing, "2026-05-06T12:00:00Z", 15, TimeoutActionAutoDiscard)
}

func TestHandlerLoadsFallbackTableSnapshotWithTimeoutMetadataWithoutHubCache(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_001")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusPlaying, CurrentRound: 1, TotalRounds: 8}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}

	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseActing
	round.RemainingTileCount = 83

	handler := NewHandler(&stubRoomQuery{
		room:  room,
		round: round,
		timeout: runtime.TimeoutSnapshot{
			DeadlineAt:     time.Date(2026, 5, 6, 12, 0, 0, 0, time.UTC),
			TimeoutSeconds: 15,
			TimeoutAction:  runtime.TimeoutActionAutoDiscard,
			Version:        1,
		},
	}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	assertNextTableSnapshotWithTimeout(t, conn, "824613", 1, 8, 83, domain.RoundPhaseActing, "2026-05-06T12:00:00Z", 15, TimeoutActionAutoDiscard)
}

func TestHandlerConnectsAndReplaysMatchSummaryForFinishedRoom(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_001")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusFinished, CurrentRound: 1, TotalRounds: 1}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}
	hub.PublishMatchSummary("824613", domain.MatchSummary{Rankings: []domain.PlayerRanking{{Nickname: "阿杰", Score: 12, Rank: 1}}})

	handler := NewHandler(&stubRoomQuery{room: room}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	assertNextMatchSummary(t, conn, "824613", "阿杰", 12)
}

func TestHandlerConnectsAndLoadsMatchSummaryForFinishedRoomWithoutHubCache(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_001")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusFinished, CurrentRound: 1, TotalRounds: 1}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}

	handler := NewHandler(&stubRoomQuery{
		room:    room,
		summary: domain.MatchSummary{Rankings: []domain.PlayerRanking{{Nickname: "阿杰", Score: 12, Rank: 1}}},
	}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	assertNextMatchSummary(t, conn, "824613", "阿杰", 12)
}

func TestConnectedClientReceivesHubBroadcast(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_001")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusWaiting}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}

	handler := NewHandler(&stubRoomQuery{room: room}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	room.Status = domain.RoomStatusPlaying
	room.CurrentRound = 1
	hub.PublishMatchStarted(room)

	var followup Event
	if err := conn.ReadJSON(&followup); err != nil {
		t.Fatalf("unexpected read followup event error: %v", err)
	}
	if followup.Type != EventMatchStarted {
		t.Fatalf("expected followup room.match_started, got %s", followup.Type)
	}
}

func TestHubSubscribeTracksRoomScopedClientsAndUnsubscribeRemovesClient(t *testing.T) {
	hub := NewHub()
	roomAClient := &Client{}
	roomBClient := &Client{}

	hub.Subscribe("111111", roomAClient)
	hub.Subscribe("222222", roomBClient)

	if got := len(hub.clientsByRoom["111111"]); got != 1 {
		t.Fatalf("expected room 111111 to have 1 client, got %d", got)
	}
	if got := len(hub.clientsByRoom["222222"]); got != 1 {
		t.Fatalf("expected room 222222 to have 1 client, got %d", got)
	}
	if roomCode, ok := hub.clientRooms[roomAClient]; !ok || roomCode != "111111" {
		t.Fatalf("expected roomAClient to be tracked in room 111111, got %q", roomCode)
	}

	hub.Unsubscribe(roomAClient)

	if _, ok := hub.clientRooms[roomAClient]; ok {
		t.Fatal("expected roomAClient to be removed from clientRooms")
	}
	if got := len(hub.clientsByRoom["111111"]); got != 0 {
		t.Fatalf("expected room 111111 to have 0 clients after unsubscribe, got %d", got)
	}
	if got := len(hub.clientsByRoom["222222"]); got != 1 {
		t.Fatalf("expected room 222222 to remain at 1 client, got %d", got)
	}
}

func TestConnectedClientReceivesOnlySameRoomBroadcast(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	hub := NewHub()
	rooms := service.NewRoomService(sessions, nil, hub)

	roomA, _, tokenA, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room A error: %v", err)
	}
	roomB, _, tokenB, err := rooms.CreateRoom("阿强", 8)
	if err != nil {
		t.Fatalf("unexpected create room B error: %v", err)
	}

	handler := NewHandler(rooms, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	connA, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/ws/rooms/"+roomA.RoomCode+"?token="+tokenA, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial room A error: %v", err)
	}
	defer connA.Close()

	connB, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/ws/rooms/"+roomB.RoomCode+"?token="+tokenB, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial room B error: %v", err)
	}
	defer connB.Close()

	readInitialRoomSnapshot(t, connA, roomA.RoomCode)
	readInitialRoomSnapshot(t, connB, roomB.RoomCode)

	roomA.Status = domain.RoomStatusPlaying
	roomA.CurrentRound = 1
	hub.PublishMatchStarted(roomA)

	var eventA Event
	if err := connA.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline room A error: %v", err)
	}
	if err := connA.ReadJSON(&eventA); err != nil {
		t.Fatalf("unexpected read room A followup error: %v", err)
	}
	if eventA.Type != EventMatchStarted {
		t.Fatalf("expected room A followup room.match_started, got %s", eventA.Type)
	}

	assertNoEventWithin(t, connB, 200*time.Millisecond)
}

func TestHandlerReconnectsWithPersistedTokenAndReplaysTableSnapshotAfterRestore(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	repo := &recordingWSRepository{}
	originalSessions := service.NewSessionService(repo)
	hub := NewHub()
	originalRooms := service.NewRoomService(originalSessions, repo, hub)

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
	persistedRound, persistedTimeout, err := originalRooms.ApplyPlayerAction(room.RoomCode, ownerPlayerID, service.PlayerActionInput{
		Action: domain.ActionDiscard,
		Tile:   startedRound.Hands[0].ConcealedTiles[0],
	})
	if err != nil {
		t.Fatalf("unexpected apply player action error: %v", err)
	}

	restoredSessions := service.NewSessionService(repo)
	restoredRooms := service.NewRoomService(restoredSessions, repo, hub)
	if err := restoredRooms.RestoreFromRepository(); err != nil {
		t.Fatalf("unexpected restore from repository error: %v", err)
	}

	handler := NewHandler(restoredRooms, restoredSessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/ws/rooms/"+room.RoomCode+"?token="+ownerToken, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	initialRoom := readInitialRoomSnapshot(t, conn, room.RoomCode)
	assertSeatOnlineState(t, initialRoom, ownerPlayerID, true)
	assertNextTableSnapshotWithTimeout(t, conn, room.RoomCode, persistedRound.RoundIndex, room.TotalRounds, persistedRound.RemainingTileCount, persistedRound.Phase, persistedTimeout.DeadlineAt.UTC().Format(time.RFC3339), persistedTimeout.TimeoutSeconds, TimeoutAction(persistedTimeout.TimeoutAction))
}

func TestHandlerConnectMarksSeatOnlineBeforeInitialSnapshot(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	hub := NewHub()
	rooms := service.NewRoomService(sessions, nil, hub)

	room, ownerPlayerID, ownerToken, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	room.Seats[0].Online = false

	_, _, watcherToken, err := rooms.JoinRoom(room.RoomCode, "阿强")
	if err != nil {
		t.Fatalf("unexpected join room error: %v", err)
	}

	handler := NewHandler(rooms, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	watcherConn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/ws/rooms/"+room.RoomCode+"?token="+watcherToken, nil)
	if err != nil {
		t.Fatalf("unexpected watcher websocket dial error: %v", err)
	}
	defer watcherConn.Close()

	watcherInitialRoom := readInitialRoomSnapshot(t, watcherConn, room.RoomCode)
	if watcherInitialRoom.Seats[0].Online {
		t.Fatal("expected owner seat to be offline before reconnect")
	}

	roomsRoom, err := rooms.GetRoom(room.RoomCode)
	if err != nil {
		t.Fatalf("unexpected get room error: %v", err)
	}
	roomsRoom.Seats[0].Online = false
	roomsRoom.Seats[1].Online = true

	ownerConn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/ws/rooms/"+room.RoomCode+"?token="+ownerToken, nil)
	if err != nil {
		t.Fatalf("unexpected owner websocket dial error: %v", err)
	}
	defer ownerConn.Close()

	ownerInitialRoom := readInitialRoomSnapshot(t, ownerConn, room.RoomCode)
	assertSeatOnlineState(t, ownerInitialRoom, ownerPlayerID, true)

	watcherFollowupRoom := readNextRoomSnapshot(t, watcherConn, room.RoomCode)
	assertSeatOnlineState(t, watcherFollowupRoom, ownerPlayerID, true)
}

func TestHandlerDisconnectMarksSeatOfflineAndUnsubscribesClient(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	hub := NewHub()
	rooms := service.NewRoomService(sessions, nil, hub)

	room, ownerPlayerID, ownerToken, err := rooms.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	room.Seats[0].Online = false
	_, _, watcherToken, err := rooms.JoinRoom(room.RoomCode, "阿强")
	if err != nil {
		t.Fatalf("unexpected join room error: %v", err)
	}

	handler := NewHandler(rooms, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	watcherConn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/ws/rooms/"+room.RoomCode+"?token="+watcherToken, nil)
	if err != nil {
		t.Fatalf("unexpected watcher websocket dial error: %v", err)
	}
	defer watcherConn.Close()

	readInitialRoomSnapshot(t, watcherConn, room.RoomCode)

	ownerConn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/ws/rooms/"+room.RoomCode+"?token="+ownerToken, nil)
	if err != nil {
		t.Fatalf("unexpected owner websocket dial error: %v", err)
	}

	readInitialRoomSnapshot(t, ownerConn, room.RoomCode)
	readNextRoomSnapshot(t, watcherConn, room.RoomCode)

	if got := len(hub.clientsByRoom[room.RoomCode]); got != 2 {
		t.Fatalf("expected 2 subscribed clients before close, got %d", got)
	}

	_ = ownerConn.Close()

	offlineRoom := readNextRoomSnapshot(t, watcherConn, room.RoomCode)
	assertSeatOnlineState(t, offlineRoom, ownerPlayerID, false)

	waitForCondition(t, time.Second, func() bool {
		hub.mu.Lock()
		defer hub.mu.Unlock()
		return len(hub.clientsByRoom[room.RoomCode]) == 1 && len(hub.clientRooms) == 1
	})
}

func TestHandlerRejectsStaleReactionAction(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_002")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusPlaying, CurrentRound: 1, TotalRounds: 8}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}
	room.Seats[1] = domain.Seat{SeatIndex: 1, PlayerID: "p_002", Nickname: "阿强", Online: true}

	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseResponding
	round.ReactionWindow = &domain.ReactionWindow{
		WindowID:               "rw-current",
		SourceSeatIndex:        0,
		CandidateActionsBySeat: map[int][]domain.ActionType{1: {domain.ActionPong}},
		ResponsesBySeat:        map[int]domain.ActionType{},
	}
	hub.PublishTableSnapshot(room.RoomCode, room.TotalRounds, round)

	handler := NewHandler(&stubRoomQuery{room: room, round: round}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	var replay Event
	if err := conn.ReadJSON(&replay); err != nil {
		t.Fatalf("unexpected read replay event error: %v", err)
	}
	if replay.Type != EventTableSnapshot {
		t.Fatalf("expected replay table.snapshot, got %s", replay.Type)
	}

	if err := conn.WriteJSON(Event{Type: "player.action", Data: map[string]any{
		"action":           "pong",
		"reactionWindowId": "rw-old",
	}}); err != nil {
		t.Fatalf("unexpected write action error: %v", err)
	}

	var rejected Event
	if err := conn.ReadJSON(&rejected); err != nil {
		t.Fatalf("unexpected read rejected event error: %v", err)
	}
	if rejected.Type != EventActionRejected {
		t.Fatalf("expected action.rejected, got %s", rejected.Type)
	}

	payload, err := json.Marshal(rejected.Data)
	if err != nil {
		t.Fatalf("unexpected marshal rejected data error: %v", err)
	}
	var reason ActionRejected
	if err := json.Unmarshal(payload, &reason); err != nil {
		t.Fatalf("unexpected unmarshal rejected data error: %v", err)
	}
	if reason.Reason != "stale_action" {
		t.Fatalf("expected stale_action, got %s", reason.Reason)
	}
	if reason.Message != "当前操作已失效" {
		t.Fatalf("expected rejection message 当前操作已失效, got %s", reason.Message)
	}
}

func TestHandlerRejectsActionWhenRoomNotPlaying(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_001")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusWaiting, TotalRounds: 8}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}

	handler := NewHandler(&stubRoomQuery{room: room}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	if err := conn.WriteJSON(Event{Type: "player.action", Data: map[string]any{
		"action": "discard",
		"tile":   "5T",
	}}); err != nil {
		t.Fatalf("unexpected write action error: %v", err)
	}

	var rejected Event
	if err := conn.ReadJSON(&rejected); err != nil {
		t.Fatalf("unexpected read rejected event error: %v", err)
	}
	if rejected.Type != EventActionRejected {
		t.Fatalf("expected action.rejected, got %s", rejected.Type)
	}

	payload, err := json.Marshal(rejected.Data)
	if err != nil {
		t.Fatalf("unexpected marshal rejected data error: %v", err)
	}
	var reason ActionRejected
	if err := json.Unmarshal(payload, &reason); err != nil {
		t.Fatalf("unexpected unmarshal rejected data error: %v", err)
	}
	if reason.Reason != "room_not_playing" {
		t.Fatalf("expected room_not_playing, got %s", reason.Reason)
	}
	if reason.Message != "房间尚未开局" {
		t.Fatalf("expected rejection message 房间尚未开局, got %s", reason.Message)
	}
}

func TestHandlerRejectsReactionActionOutsideRespondingPhase(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_002")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusPlaying, CurrentRound: 1, TotalRounds: 8}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}
	room.Seats[1] = domain.Seat{SeatIndex: 1, PlayerID: "p_002", Nickname: "阿强", Online: true}

	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseActing
	round.ReactionWindow = &domain.ReactionWindow{
		WindowID:               "rw-current",
		SourceSeatIndex:        0,
		CandidateActionsBySeat: map[int][]domain.ActionType{1: {domain.ActionPong}},
		ResponsesBySeat:        map[int]domain.ActionType{},
	}
	hub.PublishTableSnapshot(room.RoomCode, room.TotalRounds, round)

	handler := NewHandler(&stubRoomQuery{room: room, round: round}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	var replay Event
	if err := conn.ReadJSON(&replay); err != nil {
		t.Fatalf("unexpected read replay event error: %v", err)
	}
	if replay.Type != EventTableSnapshot {
		t.Fatalf("expected replay table.snapshot, got %s", replay.Type)
	}

	if err := conn.WriteJSON(Event{Type: "player.action", Data: map[string]any{
		"action":           "pong",
		"reactionWindowId": "rw-current",
	}}); err != nil {
		t.Fatalf("unexpected write action error: %v", err)
	}

	var rejected Event
	if err := conn.ReadJSON(&rejected); err != nil {
		t.Fatalf("unexpected read rejected event error: %v", err)
	}
	if rejected.Type != EventActionRejected {
		t.Fatalf("expected action.rejected, got %s", rejected.Type)
	}

	payload, err := json.Marshal(rejected.Data)
	if err != nil {
		t.Fatalf("unexpected marshal rejected data error: %v", err)
	}
	var reason ActionRejected
	if err := json.Unmarshal(payload, &reason); err != nil {
		t.Fatalf("unexpected unmarshal rejected data error: %v", err)
	}
	if reason.Reason != "invalid_phase" {
		t.Fatalf("expected invalid_phase, got %s", reason.Reason)
	}
	if reason.Message != "当前不在响应阶段" {
		t.Fatalf("expected rejection message 当前不在响应阶段, got %s", reason.Message)
	}
}

func TestHandlerRejectsDiscardWhenNotYourTurn(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_002")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusPlaying, CurrentRound: 1, TotalRounds: 8}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}
	room.Seats[1] = domain.Seat{SeatIndex: 1, PlayerID: "p_002", Nickname: "阿强", Online: true}

	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 0

	handler := NewHandler(&stubRoomQuery{room: room, round: round}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	assertNextTableSnapshot(t, conn, "824613", 1, 8, 0, domain.RoundPhaseActing)

	if err := conn.WriteJSON(Event{Type: "player.action", Data: map[string]any{
		"action": "discard",
		"tile":   "5T",
	}}); err != nil {
		t.Fatalf("unexpected write action error: %v", err)
	}

	var rejected Event
	if err := conn.ReadJSON(&rejected); err != nil {
		t.Fatalf("unexpected read rejected event error: %v", err)
	}
	if rejected.Type != EventActionRejected {
		t.Fatalf("expected action.rejected, got %s", rejected.Type)
	}

	payload, err := json.Marshal(rejected.Data)
	if err != nil {
		t.Fatalf("unexpected marshal rejected data error: %v", err)
	}
	var reason ActionRejected
	if err := json.Unmarshal(payload, &reason); err != nil {
		t.Fatalf("unexpected unmarshal rejected data error: %v", err)
	}
	if reason.Reason != "not_your_turn" {
		t.Fatalf("expected not_your_turn, got %s", reason.Reason)
	}
	if reason.Message != "当前还没轮到你出牌" {
		t.Fatalf("expected rejection message 当前还没轮到你出牌, got %s", reason.Message)
	}
}

func TestHandlerRejectsUnknownPlayerAction(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_001")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusPlaying, CurrentRound: 1, TotalRounds: 8}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}

	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 0

	handler := NewHandler(&stubRoomQuery{room: room, round: round}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	assertNextTableSnapshot(t, conn, "824613", 1, 8, 0, domain.RoundPhaseActing)

	if err := conn.WriteJSON(Event{Type: "player.action", Data: map[string]any{
		"action": "dance",
	}}); err != nil {
		t.Fatalf("unexpected write action error: %v", err)
	}

	var rejected Event
	if err := conn.ReadJSON(&rejected); err != nil {
		t.Fatalf("unexpected read rejected event error: %v", err)
	}
	if rejected.Type != EventActionRejected {
		t.Fatalf("expected action.rejected, got %s", rejected.Type)
	}

	payload, err := json.Marshal(rejected.Data)
	if err != nil {
		t.Fatalf("unexpected marshal rejected data error: %v", err)
	}
	var reason ActionRejected
	if err := json.Unmarshal(payload, &reason); err != nil {
		t.Fatalf("unexpected unmarshal rejected data error: %v", err)
	}
	if reason.Reason != "illegal_action" {
		t.Fatalf("expected illegal_action, got %s", reason.Reason)
	}
	if reason.Message != "当前动作不合法" {
		t.Fatalf("expected rejection message 当前动作不合法, got %s", reason.Message)
	}
}

func TestHandlerAppliesDiscardAndBroadcastsTableSnapshot(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_001")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusPlaying, CurrentRound: 1, TotalRounds: 8}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}
	room.Seats[1] = domain.Seat{SeatIndex: 1, PlayerID: "p_002", Nickname: "阿强", Online: true}

	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 0
	round.Hands[0] = domain.HandState{ConcealedTiles: []domain.Tile{"5T"}}
	round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "1W"}}

	handler := NewHandler(&stubRoomQuery{room: room, round: round}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	assertNextTableSnapshot(t, conn, "824613", 1, 8, 0, domain.RoundPhaseActing)

	if err := conn.WriteJSON(Event{Type: "player.action", Data: map[string]any{
		"action": "discard",
		"tile":   "5T",
	}}); err != nil {
		t.Fatalf("unexpected write action error: %v", err)
	}

	assertNextTableSnapshot(t, conn, "824613", 1, 8, 0, domain.RoundPhaseResponding)
	if round.LatestDiscard != domain.Tile("5T") {
		t.Fatalf("expected latest discard 5T, got %s", round.LatestDiscard)
	}
	if got := len(round.Hands[0].ConcealedTiles); got != 0 {
		t.Fatalf("expected 0 concealed tiles left, got %d", got)
	}
	if got := len(round.Hands[0].DiscardedTiles); got != 1 {
		t.Fatalf("expected 1 discarded tile, got %d", got)
	}
	if round.Hands[0].DiscardedTiles[0] != domain.Tile("5T") {
		t.Fatalf("expected discarded tile 5T, got %s", round.Hands[0].DiscardedTiles[0])
	}
	if round.ReactionWindow == nil {
		t.Fatal("expected reaction window to be created")
	}
}

func TestHandlerAppliesDiscardViaRoomServiceAndBroadcastsTimeoutMetadata(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	hub := NewHub()
	rooms := service.NewRoomService(sessions, nil, hub)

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
	round.Hands[0] = domain.HandState{ConcealedTiles: []domain.Tile{"5T"}}
	round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "1W"}}
	remainingTiles := round.RemainingTileCount

	handler := NewHandler(rooms, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/" + room.RoomCode + "?token=" + ownerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	assertNextTableSnapshotWithTimeout(t, conn, room.RoomCode, 1, 8, remainingTiles, domain.RoundPhaseActing, "", 30, TimeoutActionAutoDiscard)

	if err := conn.WriteJSON(Event{Type: "player.action", Data: map[string]any{
		"action": "discard",
		"tile":   "5T",
	}}); err != nil {
		t.Fatalf("unexpected write action error: %v", err)
	}

	assertNextTableSnapshotWithTimeout(t, conn, room.RoomCode, 1, 8, remainingTiles, domain.RoundPhaseResponding, "", 10, TimeoutActionAutoPass)
}

func TestHandlerAppliesPongAndBroadcastsTableSnapshot(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_002")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusPlaying, CurrentRound: 1, TotalRounds: 8}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}
	room.Seats[1] = domain.Seat{SeatIndex: 1, PlayerID: "p_002", Nickname: "阿强", Online: true}

	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseResponding
	round.CurrentTurnSeatIndex = 0
	round.LatestDiscard = domain.Tile("5T")
	round.Hands[0] = domain.HandState{DiscardedTiles: []domain.Tile{"5T"}}
	round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "2W"}}
	round.ReactionWindow = &domain.ReactionWindow{
		WindowID:        "rw-current",
		SourceSeatIndex: 0,
		Tile:            domain.Tile("5T"),
		CandidateActionsBySeat: map[int][]domain.ActionType{
			1: {domain.ActionPong},
		},
		ResponsesBySeat: map[int]domain.ActionType{},
	}
	hub.PublishTableSnapshot(room.RoomCode, room.TotalRounds, round)

	handler := NewHandler(&stubRoomQuery{room: room, round: round}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	var replay Event
	if err := conn.ReadJSON(&replay); err != nil {
		t.Fatalf("unexpected read replay event error: %v", err)
	}
	if replay.Type != EventTableSnapshot {
		t.Fatalf("expected replay table.snapshot, got %s", replay.Type)
	}

	if err := conn.WriteJSON(Event{Type: "player.action", Data: map[string]any{
		"action":           "pong",
		"reactionWindowId": "rw-current",
	}}); err != nil {
		t.Fatalf("unexpected write action error: %v", err)
	}

	var followup Event
	if err := conn.ReadJSON(&followup); err != nil {
		t.Fatalf("unexpected read followup event error: %v", err)
	}
	if followup.Type != EventTableSnapshot {
		t.Fatalf("expected table.snapshot, got %s", followup.Type)
	}

	payload, err := json.Marshal(followup.Data)
	if err != nil {
		t.Fatalf("unexpected marshal followup data error: %v", err)
	}
	var snapshot TableSnapshot
	if err := json.Unmarshal(payload, &snapshot); err != nil {
		t.Fatalf("unexpected unmarshal table snapshot error: %v", err)
	}
	if snapshot.Phase != domain.RoundPhaseActing {
		t.Fatalf("expected phase acting, got %s", snapshot.Phase)
	}
	if round.CurrentTurnSeatIndex != 1 {
		t.Fatalf("expected current turn seat 1, got %d", round.CurrentTurnSeatIndex)
	}
	if round.ReactionWindow == nil || !round.ReactionWindow.Resolved {
		t.Fatal("expected reaction window to be resolved")
	}
	if got := len(round.Hands[1].ConcealedTiles); got != 1 {
		t.Fatalf("expected 1 concealed tile left, got %d", got)
	}
	if round.Hands[1].ConcealedTiles[0] != domain.Tile("2W") {
		t.Fatalf("expected concealed tile 2W, got %s", round.Hands[1].ConcealedTiles[0])
	}
	if got := len(round.Hands[1].Melds); got != 1 {
		t.Fatalf("expected 1 meld, got %d", got)
	}
	if got := round.Hands[1].Melds[0]; len(got) != 3 || got[0] != domain.Tile("5T") || got[1] != domain.Tile("5T") || got[2] != domain.Tile("5T") {
		t.Fatalf("expected pong meld [5T 5T 5T], got %+v", got)
	}
	if got := len(round.Hands[0].DiscardedTiles); got != 0 {
		t.Fatalf("expected source discard pile to be empty after pong, got %d", got)
	}
}

func TestHandlerAppliesMingKongAndBroadcastsTableSnapshot(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_002")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusPlaying, CurrentRound: 1, TotalRounds: 8}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}
	room.Seats[1] = domain.Seat{SeatIndex: 1, PlayerID: "p_002", Nickname: "阿强", Online: true}

	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseResponding
	round.CurrentTurnSeatIndex = 0
	round.LatestDiscard = domain.Tile("5T")
	round.Wall = []domain.Tile{"9W"}
	round.RemainingTileCount = 1
	round.Hands[0] = domain.HandState{DiscardedTiles: []domain.Tile{"5T"}}
	round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "5T", "2W"}}
	round.ReactionWindow = &domain.ReactionWindow{
		WindowID:        "rw-current",
		SourceSeatIndex: 0,
		Tile:            domain.Tile("5T"),
		CandidateActionsBySeat: map[int][]domain.ActionType{
			1: {domain.ActionMingKong},
		},
		ResponsesBySeat: map[int]domain.ActionType{},
	}
	hub.PublishTableSnapshot(room.RoomCode, room.TotalRounds, round)

	handler := NewHandler(&stubRoomQuery{room: room, round: round}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	var replay Event
	if err := conn.ReadJSON(&replay); err != nil {
		t.Fatalf("unexpected read replay event error: %v", err)
	}
	if replay.Type != EventTableSnapshot {
		t.Fatalf("expected replay table.snapshot, got %s", replay.Type)
	}

	if err := conn.WriteJSON(Event{Type: "player.action", Data: map[string]any{
		"action":           "ming_kong",
		"reactionWindowId": "rw-current",
	}}); err != nil {
		t.Fatalf("unexpected write action error: %v", err)
	}

	var followup Event
	if err := conn.ReadJSON(&followup); err != nil {
		t.Fatalf("unexpected read followup event error: %v", err)
	}
	if followup.Type != EventTableSnapshot {
		t.Fatalf("expected table.snapshot, got %s", followup.Type)
	}

	payload, err := json.Marshal(followup.Data)
	if err != nil {
		t.Fatalf("unexpected marshal followup data error: %v", err)
	}
	var snapshot TableSnapshot
	if err := json.Unmarshal(payload, &snapshot); err != nil {
		t.Fatalf("unexpected unmarshal table snapshot error: %v", err)
	}
	if snapshot.Phase != domain.RoundPhaseActing {
		t.Fatalf("expected phase acting, got %s", snapshot.Phase)
	}
	if round.CurrentTurnSeatIndex != 1 {
		t.Fatalf("expected current turn seat 1, got %d", round.CurrentTurnSeatIndex)
	}
	if round.ReactionWindow == nil || !round.ReactionWindow.Resolved {
		t.Fatal("expected reaction window to be resolved")
	}
	if got := len(round.Hands[0].DiscardedTiles); got != 0 {
		t.Fatalf("expected source discard pile to be empty after ming_kong, got %d", got)
	}
	if got := len(round.Hands[1].ConcealedTiles); got != 2 {
		t.Fatalf("expected concealed tiles plus supplement draw, got %d", got)
	}
	if round.Hands[1].ConcealedTiles[0] != domain.Tile("2W") || round.Hands[1].LatestDraw != domain.Tile("9W") {
		t.Fatalf("expected 2W plus drawn 9W, got %+v", round.Hands[1])
	}
	if got := len(round.Hands[1].Melds); got != 1 {
		t.Fatalf("expected 1 meld, got %d", got)
	}
	if got := round.Hands[1].Melds[0]; len(got) != 4 || got[0] != domain.Tile("5T") || got[1] != domain.Tile("5T") || got[2] != domain.Tile("5T") || got[3] != domain.Tile("5T") {
		t.Fatalf("expected ming_kong meld [5T 5T 5T 5T], got %+v", got)
	}
}

func TestHandlerAppliesAnKongAndBroadcastsTableSnapshot(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_002")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusPlaying, CurrentRound: 1, TotalRounds: 8}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}
	room.Seats[1] = domain.Seat{SeatIndex: 1, PlayerID: "p_002", Nickname: "阿强", Online: true}

	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 1
	round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "5T", "5T", "2W"}, LatestDraw: domain.Tile("5T")}

	handler := NewHandler(&stubRoomQuery{room: room, round: round}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	assertNextTableSnapshot(t, conn, "824613", 1, 8, 0, domain.RoundPhaseActing)

	if err := conn.WriteJSON(Event{Type: "player.action", Data: map[string]any{
		"action": "an_kong",
		"tile":   "5T",
	}}); err != nil {
		t.Fatalf("unexpected write action error: %v", err)
	}

	assertNextTableSnapshot(t, conn, "824613", 1, 8, 0, domain.RoundPhaseActing)
	if round.CurrentTurnSeatIndex != 1 {
		t.Fatalf("expected current turn seat 1, got %d", round.CurrentTurnSeatIndex)
	}
	if got := len(round.Hands[1].ConcealedTiles); got != 1 {
		t.Fatalf("expected 1 concealed tile left, got %d", got)
	}
	if round.Hands[1].ConcealedTiles[0] != domain.Tile("2W") {
		t.Fatalf("expected concealed tile 2W, got %s", round.Hands[1].ConcealedTiles[0])
	}
	if got := len(round.Hands[1].Melds); got != 1 {
		t.Fatalf("expected 1 meld, got %d", got)
	}
	if got := round.Hands[1].Melds[0]; len(got) != 4 || got[0] != domain.Tile("5T") || got[1] != domain.Tile("5T") || got[2] != domain.Tile("5T") || got[3] != domain.Tile("5T") {
		t.Fatalf("expected an_kong meld [5T 5T 5T 5T], got %+v", got)
	}
	if round.PendingGangScoreDeltas[1] != 6 {
		t.Fatalf("expected seat 1 gang delta +6, got %d", round.PendingGangScoreDeltas[1])
	}
}

func TestHandlerAppliesBuKongAndBroadcastsTableSnapshot(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_002")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusPlaying, CurrentRound: 1, TotalRounds: 8}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}
	room.Seats[1] = domain.Seat{SeatIndex: 1, PlayerID: "p_002", Nickname: "阿强", Online: true}

	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 1
	round.Hands[1] = domain.HandState{
		ConcealedTiles: []domain.Tile{"5T", "2W"},
		Melds:          [][]domain.Tile{{"5T", "5T", "5T"}},
		LatestDraw:     domain.Tile("5T"),
	}

	handler := NewHandler(&stubRoomQuery{room: room, round: round}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	assertNextTableSnapshot(t, conn, "824613", 1, 8, 0, domain.RoundPhaseActing)

	if err := conn.WriteJSON(Event{Type: "player.action", Data: map[string]any{
		"action": "bu_kong",
		"tile":   "5T",
	}}); err != nil {
		t.Fatalf("unexpected write action error: %v", err)
	}

	assertNextTableSnapshot(t, conn, "824613", 1, 8, 0, domain.RoundPhaseActing)
	if round.CurrentTurnSeatIndex != 1 {
		t.Fatalf("expected current turn seat 1, got %d", round.CurrentTurnSeatIndex)
	}
	if got := len(round.Hands[1].ConcealedTiles); got != 1 {
		t.Fatalf("expected 1 concealed tile left, got %d", got)
	}
	if round.Hands[1].ConcealedTiles[0] != domain.Tile("2W") {
		t.Fatalf("expected concealed tile 2W, got %s", round.Hands[1].ConcealedTiles[0])
	}
	if got := len(round.Hands[1].Melds); got != 1 {
		t.Fatalf("expected 1 meld, got %d", got)
	}
	if got := round.Hands[1].Melds[0]; len(got) != 4 || got[0] != domain.Tile("5T") || got[1] != domain.Tile("5T") || got[2] != domain.Tile("5T") || got[3] != domain.Tile("5T") {
		t.Fatalf("expected bu_kong meld [5T 5T 5T 5T], got %+v", got)
	}
	if round.PendingGangScoreDeltas[1] != 3 {
		t.Fatalf("expected seat 1 gang delta +3, got %d", round.PendingGangScoreDeltas[1])
	}
}

func TestHandlerAppliesPassAndBroadcastsTableSnapshot(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_002")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusPlaying, CurrentRound: 1, TotalRounds: 8}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}
	room.Seats[1] = domain.Seat{SeatIndex: 1, PlayerID: "p_002", Nickname: "阿强", Online: true}
	room.Seats[2] = domain.Seat{SeatIndex: 2, PlayerID: "p_003", Nickname: "阿明", Online: true}

	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseResponding
	round.CurrentTurnSeatIndex = 0
	round.ReactionWindow = &domain.ReactionWindow{
		WindowID:        "rw-current",
		SourceSeatIndex: 0,
		CandidateActionsBySeat: map[int][]domain.ActionType{
			1: {domain.ActionPass},
			2: {domain.ActionPass},
		},
		ResponsesBySeat: map[int]domain.ActionType{},
	}
	hub.PublishTableSnapshot(room.RoomCode, room.TotalRounds, round)

	handler := NewHandler(&stubRoomQuery{room: room, round: round}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	var replay Event
	if err := conn.ReadJSON(&replay); err != nil {
		t.Fatalf("unexpected read replay event error: %v", err)
	}
	if replay.Type != EventTableSnapshot {
		t.Fatalf("expected replay table.snapshot, got %s", replay.Type)
	}

	if err := conn.WriteJSON(Event{Type: "player.action", Data: map[string]any{
		"action":           "pass",
		"reactionWindowId": "rw-current",
	}}); err != nil {
		t.Fatalf("unexpected write action error: %v", err)
	}

	var followup Event
	if err := conn.ReadJSON(&followup); err != nil {
		t.Fatalf("unexpected read followup event error: %v", err)
	}
	if followup.Type != EventTableSnapshot {
		t.Fatalf("expected table.snapshot, got %s", followup.Type)
	}

	payload, err := json.Marshal(followup.Data)
	if err != nil {
		t.Fatalf("unexpected marshal followup data error: %v", err)
	}
	var snapshot TableSnapshot
	if err := json.Unmarshal(payload, &snapshot); err != nil {
		t.Fatalf("unexpected unmarshal table snapshot error: %v", err)
	}
	if snapshot.Phase != domain.RoundPhaseResponding {
		t.Fatalf("expected phase responding, got %s", snapshot.Phase)
	}
	if round.CurrentTurnSeatIndex != 0 {
		t.Fatalf("expected current turn seat 0, got %d", round.CurrentTurnSeatIndex)
	}
	if round.ReactionWindow == nil {
		t.Fatal("expected reaction window to remain available")
	}
	if got := round.ReactionWindow.ResponsesBySeat[1]; got != domain.ActionPass {
		t.Fatalf("expected seat 1 response pass, got %s", got)
	}
}

func TestHandlerAppliesPassAndBroadcastsResolvedTableSnapshotWhenAllCandidatesPass(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_004")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusPlaying, CurrentRound: 1, TotalRounds: 8}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}
	room.Seats[1] = domain.Seat{SeatIndex: 1, PlayerID: "p_002", Nickname: "阿强", Online: true}
	room.Seats[2] = domain.Seat{SeatIndex: 2, PlayerID: "p_003", Nickname: "阿明", Online: true}
	room.Seats[3] = domain.Seat{SeatIndex: 3, PlayerID: "p_004", Nickname: "阿红", Online: true}

	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseResponding
	round.CurrentTurnSeatIndex = 0
	round.Wall = []domain.Tile{"3W", "8T"}
	round.RemainingTileCount = 2
	round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"1W", "2W"}}
	round.ReactionWindow = &domain.ReactionWindow{
		WindowID:        "rw-current",
		SourceSeatIndex: 0,
		CandidateActionsBySeat: map[int][]domain.ActionType{
			1: {domain.ActionPass},
			2: {domain.ActionPass},
			3: {domain.ActionPass},
		},
		ResponsesBySeat: map[int]domain.ActionType{
			1: domain.ActionPass,
			2: domain.ActionPass,
		},
	}
	hub.PublishTableSnapshot(room.RoomCode, room.TotalRounds, round)

	handler := NewHandler(&stubRoomQuery{room: room, round: round}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	var replay Event
	if err := conn.ReadJSON(&replay); err != nil {
		t.Fatalf("unexpected read replay event error: %v", err)
	}
	if replay.Type != EventTableSnapshot {
		t.Fatalf("expected replay table.snapshot, got %s", replay.Type)
	}

	if err := conn.WriteJSON(Event{Type: "player.action", Data: map[string]any{
		"action":           "pass",
		"reactionWindowId": "rw-current",
	}}); err != nil {
		t.Fatalf("unexpected write action error: %v", err)
	}

	var followup Event
	if err := conn.ReadJSON(&followup); err != nil {
		t.Fatalf("unexpected read followup event error: %v", err)
	}
	if followup.Type != EventTableSnapshot {
		t.Fatalf("expected table.snapshot, got %s", followup.Type)
	}

	payload, err := json.Marshal(followup.Data)
	if err != nil {
		t.Fatalf("unexpected marshal followup data error: %v", err)
	}
	var snapshot TableSnapshot
	if err := json.Unmarshal(payload, &snapshot); err != nil {
		t.Fatalf("unexpected unmarshal table snapshot error: %v", err)
	}
	if snapshot.Phase != domain.RoundPhaseActing {
		t.Fatalf("expected phase acting, got %s", snapshot.Phase)
	}
	if round.CurrentTurnSeatIndex != 1 {
		t.Fatalf("expected current turn seat 1, got %d", round.CurrentTurnSeatIndex)
	}
	if round.ReactionWindow == nil || !round.ReactionWindow.Resolved {
		t.Fatal("expected reaction window to be resolved")
	}
}

func TestHandlerRejectsHuWhenNotCandidateAction(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_001")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_004", Status: domain.RoomStatusPlaying, CurrentRound: 1, TotalRounds: 8}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true}
	room.Seats[3] = domain.Seat{SeatIndex: 3, PlayerID: "p_004", Nickname: "阿红", Online: true, Owner: true}

	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseResponding
	round.CurrentTurnSeatIndex = 3
	round.ReactionWindow = &domain.ReactionWindow{
		WindowID:        "rw-current",
		SourceSeatIndex: 3,
		CandidateActionsBySeat: map[int][]domain.ActionType{
			0: {domain.ActionPass},
		},
		ResponsesBySeat: map[int]domain.ActionType{},
	}
	hub.PublishTableSnapshot(room.RoomCode, room.TotalRounds, round)

	handler := NewHandler(&stubRoomQuery{room: room, round: round}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	var replay Event
	if err := conn.ReadJSON(&replay); err != nil {
		t.Fatalf("unexpected read replay event error: %v", err)
	}
	if replay.Type != EventTableSnapshot {
		t.Fatalf("expected replay table.snapshot, got %s", replay.Type)
	}

	if err := conn.WriteJSON(Event{Type: "player.action", Data: map[string]any{
		"action":           "hu",
		"reactionWindowId": "rw-current",
	}}); err != nil {
		t.Fatalf("unexpected write action error: %v", err)
	}

	var followup Event
	if err := conn.ReadJSON(&followup); err != nil {
		t.Fatalf("unexpected read followup event error: %v", err)
	}
	if followup.Type != EventActionRejected {
		t.Fatalf("expected action.rejected, got %s", followup.Type)
	}

	payload, err := json.Marshal(followup.Data)
	if err != nil {
		t.Fatalf("unexpected marshal rejected data error: %v", err)
	}
	var rejected ActionRejected
	if err := json.Unmarshal(payload, &rejected); err != nil {
		t.Fatalf("unexpected unmarshal rejected action error: %v", err)
	}
	if rejected.Reason != "illegal_action" {
		t.Fatalf("expected illegal_action, got %s", rejected.Reason)
	}
	if round.Result != nil {
		t.Fatal("expected round result to remain nil")
	}
	if _, ok := round.ReactionWindow.ResponsesBySeat[0]; ok {
		t.Fatal("expected hu response to be rejected")
	}
}

func TestHandlerAppliesHuAndBroadcastsTableSnapshot(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_001")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_004", Status: domain.RoomStatusPlaying, CurrentRound: 1, TotalRounds: 8}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true}
	room.Seats[3] = domain.Seat{SeatIndex: 3, PlayerID: "p_004", Nickname: "阿红", Online: true, Owner: true}

	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseResponding
	round.CurrentTurnSeatIndex = 3
	round.Hands[3] = domain.HandState{DiscardedTiles: []domain.Tile{"5T"}}
	round.ReactionWindow = &domain.ReactionWindow{
		WindowID:        "rw-current",
		SourceSeatIndex: 3,
		Tile:            domain.Tile("5T"),
		CandidateActionsBySeat: map[int][]domain.ActionType{
			0: {domain.ActionHu},
		},
		ResponsesBySeat: map[int]domain.ActionType{},
	}
	hub.PublishTableSnapshot(room.RoomCode, room.TotalRounds, round)

	handler := NewHandler(&stubRoomQuery{room: room, round: round}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	var replay Event
	if err := conn.ReadJSON(&replay); err != nil {
		t.Fatalf("unexpected read replay event error: %v", err)
	}
	if replay.Type != EventTableSnapshot {
		t.Fatalf("expected replay table.snapshot, got %s", replay.Type)
	}

	if err := conn.WriteJSON(Event{Type: "player.action", Data: map[string]any{
		"action":           "hu",
		"reactionWindowId": "rw-current",
	}}); err != nil {
		t.Fatalf("unexpected write action error: %v", err)
	}

	var followup Event
	if err := conn.ReadJSON(&followup); err != nil {
		t.Fatalf("unexpected read followup event error: %v", err)
	}
	if followup.Type != EventTableSnapshot {
		t.Fatalf("expected table.snapshot, got %s", followup.Type)
	}

	payload, err := json.Marshal(followup.Data)
	if err != nil {
		t.Fatalf("unexpected marshal followup data error: %v", err)
	}
	var snapshot TableSnapshot
	if err := json.Unmarshal(payload, &snapshot); err != nil {
		t.Fatalf("unexpected unmarshal table snapshot error: %v", err)
	}
	if snapshot.Phase != domain.RoundPhaseSettling {
		t.Fatalf("expected phase settling, got %s", snapshot.Phase)
	}
	if round.Result == nil {
		t.Fatal("expected round result to be created")
	}
	if len(round.Result.WinnerSeats) != 1 || round.Result.WinnerSeats[0] != 0 {
		t.Fatalf("expected winner seat 0, got %+v", round.Result.WinnerSeats)
	}
	if round.Result.WinType != "discard_hu" {
		t.Fatalf("expected win type discard_hu, got %s", round.Result.WinType)
	}
	if round.Result.SourceSeat != 3 {
		t.Fatalf("expected source seat 3, got %d", round.Result.SourceSeat)
	}
	if round.Result.ScoreDeltas[0] != 6 {
		t.Fatalf("expected winner delta +6, got %d", round.Result.ScoreDeltas[0])
	}
	if round.Result.ScoreDeltas[3] != -6 {
		t.Fatalf("expected source seat delta -6, got %d", round.Result.ScoreDeltas[3])
	}
	if got := len(round.Hands[3].DiscardedTiles); got != 0 {
		t.Fatalf("expected source discard pile to be empty after hu, got %d", got)
	}
	if round.ReactionWindow != nil {
		t.Fatal("expected reaction window to be cleared after hu settlement")
	}
}

func TestHandlerAppliesMultiHuAndBroadcastsTableSnapshot(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_001")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_004", Status: domain.RoomStatusPlaying, CurrentRound: 1, TotalRounds: 8}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true}
	room.Seats[2] = domain.Seat{SeatIndex: 2, PlayerID: "p_003", Nickname: "阿明", Online: true}
	room.Seats[3] = domain.Seat{SeatIndex: 3, PlayerID: "p_004", Nickname: "阿红", Online: true, Owner: true}

	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseResponding
	round.CurrentTurnSeatIndex = 3
	round.Hands[3] = domain.HandState{DiscardedTiles: []domain.Tile{"5T"}}
	round.ReactionWindow = &domain.ReactionWindow{
		WindowID:        "rw-current",
		SourceSeatIndex: 3,
		Tile:            domain.Tile("5T"),
		CandidateActionsBySeat: map[int][]domain.ActionType{
			0: {domain.ActionHu},
			2: {domain.ActionHu},
		},
		ResponsesBySeat: map[int]domain.ActionType{
			2: domain.ActionHu,
		},
	}
	hub.PublishTableSnapshot(room.RoomCode, room.TotalRounds, round)

	handler := NewHandler(&stubRoomQuery{room: room, round: round}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	var replay Event
	if err := conn.ReadJSON(&replay); err != nil {
		t.Fatalf("unexpected read replay event error: %v", err)
	}
	if replay.Type != EventTableSnapshot {
		t.Fatalf("expected replay table.snapshot, got %s", replay.Type)
	}

	if err := conn.WriteJSON(Event{Type: "player.action", Data: map[string]any{
		"action":           "hu",
		"reactionWindowId": "rw-current",
	}}); err != nil {
		t.Fatalf("unexpected write action error: %v", err)
	}

	var followup Event
	if err := conn.ReadJSON(&followup); err != nil {
		t.Fatalf("unexpected read followup event error: %v", err)
	}
	if followup.Type != EventTableSnapshot {
		t.Fatalf("expected table.snapshot, got %s", followup.Type)
	}

	payload, err := json.Marshal(followup.Data)
	if err != nil {
		t.Fatalf("unexpected marshal followup data error: %v", err)
	}
	var snapshot TableSnapshot
	if err := json.Unmarshal(payload, &snapshot); err != nil {
		t.Fatalf("unexpected unmarshal table snapshot error: %v", err)
	}
	if snapshot.Phase != domain.RoundPhaseSettling {
		t.Fatalf("expected phase settling, got %s", snapshot.Phase)
	}
	if round.Result == nil {
		t.Fatal("expected round result to be created")
	}
	if len(round.Result.WinnerSeats) != 2 {
		t.Fatalf("expected 2 winners, got %d", len(round.Result.WinnerSeats))
	}
	if round.Result.WinType != "discard_hu" {
		t.Fatalf("expected win type discard_hu, got %s", round.Result.WinType)
	}
	if round.Result.SourceSeat != 3 {
		t.Fatalf("expected source seat 3, got %d", round.Result.SourceSeat)
	}
	if round.Result.ScoreDeltas[0] != 6 || round.Result.ScoreDeltas[2] != 6 {
		t.Fatalf("expected winners +6/+6, got %#v", round.Result.ScoreDeltas)
	}
	if round.Result.ScoreDeltas[3] != -12 {
		t.Fatalf("expected source seat delta -12, got %d", round.Result.ScoreDeltas[3])
	}
	if got := len(round.Hands[3].DiscardedTiles); got != 0 {
		t.Fatalf("expected source discard pile to be empty after multi hu, got %d", got)
	}
}

func TestHandlerAppliesQiangBuGangHuAndBroadcastsTableSnapshot(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_003")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusPlaying, CurrentRound: 1, TotalRounds: 8}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}
	room.Seats[1] = domain.Seat{SeatIndex: 1, PlayerID: "p_002", Nickname: "阿强", Online: true}
	room.Seats[2] = domain.Seat{SeatIndex: 2, PlayerID: "p_003", Nickname: "阿明", Online: true}

	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseResponding
	round.CurrentTurnSeatIndex = 1
	round.Hands[1] = domain.HandState{Melds: [][]domain.Tile{{"5T", "5T", "5T", "5T"}}}
	round.PendingGangScoreDeltas = map[int]int{0: -1, 1: 3, 2: -1, 3: -1}
	round.ReactionWindow = &domain.ReactionWindow{
		WindowID:        "rw-bu-kong",
		SourceSeatIndex: 1,
		Tile:            domain.Tile("5T"),
		CandidateActionsBySeat: map[int][]domain.ActionType{
			2: {domain.ActionHu},
		},
		ResponsesBySeat: map[int]domain.ActionType{},
	}
	hub.PublishTableSnapshot(room.RoomCode, room.TotalRounds, round)

	handler := NewHandler(&stubRoomQuery{room: room, round: round}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	var replay Event
	if err := conn.ReadJSON(&replay); err != nil {
		t.Fatalf("unexpected read replay event error: %v", err)
	}
	if replay.Type != EventTableSnapshot {
		t.Fatalf("expected replay table.snapshot, got %s", replay.Type)
	}

	if err := conn.WriteJSON(Event{Type: "player.action", Data: map[string]any{
		"action":           "hu",
		"reactionWindowId": "rw-bu-kong",
	}}); err != nil {
		t.Fatalf("unexpected write action error: %v", err)
	}

	var followup Event
	if err := conn.ReadJSON(&followup); err != nil {
		t.Fatalf("unexpected read followup event error: %v", err)
	}
	if followup.Type != EventTableSnapshot {
		t.Fatalf("expected table.snapshot, got %s", followup.Type)
	}

	payload, err := json.Marshal(followup.Data)
	if err != nil {
		t.Fatalf("unexpected marshal followup data error: %v", err)
	}
	var snapshot TableSnapshot
	if err := json.Unmarshal(payload, &snapshot); err != nil {
		t.Fatalf("unexpected unmarshal table snapshot error: %v", err)
	}
	if snapshot.Phase != domain.RoundPhaseSettling {
		t.Fatalf("expected phase settling, got %s", snapshot.Phase)
	}
	if round.Result == nil {
		t.Fatal("expected round result to be created")
	}
	if round.Result.PaymentType != "qiang_bugang" {
		t.Fatalf("expected payment type qiang_bugang, got %s", round.Result.PaymentType)
	}
	if round.Result.ScoreDeltas[2] != 18 {
		t.Fatalf("expected winner delta +18, got %d", round.Result.ScoreDeltas[2])
	}
	if round.Result.ScoreDeltas[1] != -18 {
		t.Fatalf("expected source seat delta -18, got %d", round.Result.ScoreDeltas[1])
	}
	if len(round.Result.GangScoreDeltas) != 0 {
		t.Fatalf("expected no gang score deltas, got %#v", round.Result.GangScoreDeltas)
	}
	if got := len(round.Hands[1].Melds); got != 1 || len(round.Hands[1].Melds[0]) != 3 {
		t.Fatalf("expected source meld to revert to pong, got %+v", round.Hands[1].Melds)
	}
}

func TestHandlerAppliesGangShangHuaHuAndBroadcastsTableSnapshot(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_002")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusPlaying, CurrentRound: 1, TotalRounds: 8}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}
	room.Seats[1] = domain.Seat{SeatIndex: 1, PlayerID: "p_002", Nickname: "阿强", Online: true}

	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 1
	round.LatestDraw = domain.Tile("4T")
	round.Hands[1] = domain.HandState{
		ConcealedTiles: []domain.Tile{"3W", "3W", "3W", "4T", "4T", "5B", "5B", "5B"},
		Melds:          [][]domain.Tile{{"1W", "1W", "1W"}, {"2T", "2T", "2T"}},
		LatestDraw:     domain.Tile("4T"),
	}
	round.PendingGangScoreDeltas = map[int]int{0: -1, 1: 3, 2: -1, 3: -1}
	round.GangContextActive = true
	round.GangContextSeat = 1
	round.GangContextDiscarded = false

	handler := NewHandler(&stubRoomQuery{room: room, round: round}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	assertNextTableSnapshot(t, conn, "824613", 1, 8, 0, domain.RoundPhaseActing)

	if err := conn.WriteJSON(Event{Type: "player.action", Data: map[string]any{
		"action": "hu",
	}}); err != nil {
		t.Fatalf("unexpected write action error: %v", err)
	}

	assertNextTableSnapshot(t, conn, "824613", 1, 8, 0, domain.RoundPhaseSettling)
	if round.Result == nil {
		t.Fatal("expected round result to be created")
	}
	if round.Result.WinType != "self_draw_hu" {
		t.Fatalf("expected win type self_draw_hu, got %s", round.Result.WinType)
	}
	if round.Result.PaymentType != "zimo" {
		t.Fatalf("expected payment type zimo, got %s", round.Result.PaymentType)
	}
	if round.Result.AppliedMultiplier != 2 {
		t.Fatalf("expected multiplier 2, got %d", round.Result.AppliedMultiplier)
	}
	if round.Result.AppliedMultiplierReason != "gang_shang_hua" {
		t.Fatalf("expected reason gang_shang_hua, got %s", round.Result.AppliedMultiplierReason)
	}
	if round.Result.ScoreDeltas[1] != 39 {
		t.Fatalf("expected total score +39, got %d", round.Result.ScoreDeltas[1])
	}
}

func TestHandlerAppliesGangHouDianPaoHuAndBroadcastsTableSnapshot(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_003")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusPlaying, CurrentRound: 1, TotalRounds: 8}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}
	room.Seats[1] = domain.Seat{SeatIndex: 1, PlayerID: "p_002", Nickname: "阿强", Online: true}
	room.Seats[2] = domain.Seat{SeatIndex: 2, PlayerID: "p_003", Nickname: "阿明", Online: true}

	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseResponding
	round.CurrentTurnSeatIndex = 1
	round.PendingGangScoreDeltas = map[int]int{0: -1, 1: 3, 2: -1, 3: -1}
	round.GangContextActive = true
	round.GangContextSeat = 1
	round.GangContextDiscarded = true
	round.ReactionWindow = &domain.ReactionWindow{
		WindowID:        "rw-1",
		SourceSeatIndex: 1,
		Tile:            domain.Tile("2W"),
		CandidateActionsBySeat: map[int][]domain.ActionType{
			2: {domain.ActionHu},
		},
		ResponsesBySeat: map[int]domain.ActionType{},
	}
	hub.PublishTableSnapshot(room.RoomCode, room.TotalRounds, round)

	handler := NewHandler(&stubRoomQuery{room: room, round: round}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	var replay Event
	if err := conn.ReadJSON(&replay); err != nil {
		t.Fatalf("unexpected read replay event error: %v", err)
	}
	if replay.Type != EventTableSnapshot {
		t.Fatalf("expected replay table.snapshot, got %s", replay.Type)
	}

	if err := conn.WriteJSON(Event{Type: "player.action", Data: map[string]any{
		"action":           "hu",
		"reactionWindowId": "rw-1",
	}}); err != nil {
		t.Fatalf("unexpected write action error: %v", err)
	}

	assertNextTableSnapshot(t, conn, "824613", 1, 8, 0, domain.RoundPhaseSettling)
	if round.Result == nil {
		t.Fatal("expected round result to be created")
	}
	if round.Result.AppliedMultiplier != 2 {
		t.Fatalf("expected multiplier 2, got %d", round.Result.AppliedMultiplier)
	}
	if round.Result.AppliedMultiplierReason != "gang_hou_dian_pao" {
		t.Fatalf("expected reason gang_hou_dian_pao, got %s", round.Result.AppliedMultiplierReason)
	}
	if round.Result.ScoreDeltas[2] != 11 {
		t.Fatalf("expected total score +11, got %d", round.Result.ScoreDeltas[2])
	}
	if round.Result.ScoreDeltas[1] != -9 {
		t.Fatalf("expected source total score -9, got %d", round.Result.ScoreDeltas[1])
	}
}

func TestConnectedClientReceivesMatchSummaryBroadcast(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	playerToken := sessions.Issue("p_001")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusFinished, CurrentRound: 1, TotalRounds: 1}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}

	handler := NewHandler(&stubRoomQuery{room: room}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + playerToken
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("unexpected websocket dial error: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set deadline error: %v", err)
	}

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if initial.Type != EventRoomSnapshot {
		t.Fatalf("expected initial room.snapshot, got %s", initial.Type)
	}

	hub.PublishMatchSummary("824613", domain.MatchSummary{Rankings: []domain.PlayerRanking{{Nickname: "阿杰", Score: 12, Rank: 1}}})

	var followup Event
	if err := conn.ReadJSON(&followup); err != nil {
		t.Fatalf("unexpected read followup event error: %v", err)
	}
	if followup.Type != EventMatchSummary {
		t.Fatalf("expected match.summary, got %s", followup.Type)
	}

	payload, err := json.Marshal(followup.Data)
	if err != nil {
		t.Fatalf("unexpected marshal summary data error: %v", err)
	}
	var replay MatchSummarySnapshot
	if err := json.Unmarshal(payload, &replay); err != nil {
		t.Fatalf("unexpected unmarshal match summary replay error: %v", err)
	}
	if replay.RoomCode != "824613" {
		t.Fatalf("expected roomCode 824613, got %s", replay.RoomCode)
	}
	if len(replay.Summary.Rankings) != 1 {
		t.Fatalf("expected 1 ranking, got %d", len(replay.Summary.Rankings))
	}
	if replay.Summary.Rankings[0].Nickname != "阿杰" || replay.Summary.Rankings[0].Score != 12 {
		t.Fatalf("expected 阿杰 score 12, got %+v", replay.Summary.Rankings[0])
	}
}

func assertNextTableSnapshot(t *testing.T, conn *websocket.Conn, expectedRoomCode string, expectedRoundIndex int, expectedTotalRounds int, expectedRemainingTiles int, expectedPhase domain.RoundPhase) {
	t.Helper()

	assertNextTableSnapshotWithTimeout(t, conn, expectedRoomCode, expectedRoundIndex, expectedTotalRounds, expectedRemainingTiles, expectedPhase, "", 0, TimeoutActionNone)
}

func assertNextTableSnapshotWithTimeout(t *testing.T, conn *websocket.Conn, expectedRoomCode string, expectedRoundIndex int, expectedTotalRounds int, expectedRemainingTiles int, expectedPhase domain.RoundPhase, expectedDeadlineAt string, expectedTimeoutSeconds int, expectedTimeoutAction TimeoutAction) {
	t.Helper()

	var followup Event
	if err := conn.ReadJSON(&followup); err != nil {
		t.Fatalf("unexpected read followup event error: %v", err)
	}
	if followup.Type != EventTableSnapshot {
		t.Fatalf("expected followup table.snapshot, got %s", followup.Type)
	}

	payload, err := json.Marshal(followup.Data)
	if err != nil {
		t.Fatalf("unexpected marshal followup data error: %v", err)
	}
	var snapshot TableSnapshot
	if err := json.Unmarshal(payload, &snapshot); err != nil {
		t.Fatalf("unexpected unmarshal table snapshot error: %v", err)
	}
	if snapshot.RoomCode != expectedRoomCode {
		t.Fatalf("expected room code %s, got %s", expectedRoomCode, snapshot.RoomCode)
	}
	if snapshot.RoundIndex != expectedRoundIndex {
		t.Fatalf("expected round index %d, got %d", expectedRoundIndex, snapshot.RoundIndex)
	}
	if snapshot.TotalRounds != expectedTotalRounds {
		t.Fatalf("expected total rounds %d, got %d", expectedTotalRounds, snapshot.TotalRounds)
	}
	if snapshot.RemainingTiles != expectedRemainingTiles {
		t.Fatalf("expected remaining tiles %d, got %d", expectedRemainingTiles, snapshot.RemainingTiles)
	}
	if snapshot.Phase != expectedPhase {
		t.Fatalf("expected phase %s, got %s", expectedPhase, snapshot.Phase)
	}
	if expectedDeadlineAt == "" {
		if expectedTimeoutSeconds > 0 && snapshot.DeadlineAt == "" {
			t.Fatal("expected non-empty deadline")
		}
	} else if snapshot.DeadlineAt != expectedDeadlineAt {
		t.Fatalf("expected deadline %s, got %s", expectedDeadlineAt, snapshot.DeadlineAt)
	}
	if snapshot.TimeoutSeconds != expectedTimeoutSeconds {
		t.Fatalf("expected timeout seconds %d, got %d", expectedTimeoutSeconds, snapshot.TimeoutSeconds)
	}
	if snapshot.TimeoutAction != expectedTimeoutAction {
		t.Fatalf("expected timeout action %s, got %s", expectedTimeoutAction, snapshot.TimeoutAction)
	}
}

func assertNextMatchSummary(t *testing.T, conn *websocket.Conn, expectedRoomCode string, expectedNickname string, expectedScore int) {
	t.Helper()

	var followup Event
	if err := conn.ReadJSON(&followup); err != nil {
		t.Fatalf("unexpected read followup event error: %v", err)
	}
	if followup.Type != EventMatchSummary {
		t.Fatalf("expected followup match.summary, got %s", followup.Type)
	}

	payload, err := json.Marshal(followup.Data)
	if err != nil {
		t.Fatalf("unexpected marshal followup data error: %v", err)
	}
	var replay MatchSummarySnapshot
	if err := json.Unmarshal(payload, &replay); err != nil {
		t.Fatalf("unexpected unmarshal match summary error: %v", err)
	}
	if replay.RoomCode != expectedRoomCode {
		t.Fatalf("expected roomCode %s, got %s", expectedRoomCode, replay.RoomCode)
	}
	if len(replay.Summary.Rankings) != 1 {
		t.Fatalf("expected 1 ranking, got %d", len(replay.Summary.Rankings))
	}
	if replay.Summary.Rankings[0].Nickname != expectedNickname || replay.Summary.Rankings[0].Score != expectedScore {
		t.Fatalf("expected %s score %d, got %+v", expectedNickname, expectedScore, replay.Summary.Rankings[0])
	}
}

func readInitialRoomSnapshot(t *testing.T, conn *websocket.Conn, expectedRoomCode string) domain.Room {
	t.Helper()
	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set initial deadline error: %v", err)
	}
	var event Event
	if err := conn.ReadJSON(&event); err != nil {
		t.Fatalf("unexpected read initial event error: %v", err)
	}
	if event.Type != EventRoomSnapshot {
		t.Fatalf("expected room.snapshot, got %s", event.Type)
	}
	return decodeRoomSnapshot(t, event, expectedRoomCode)
}

func readNextRoomSnapshot(t *testing.T, conn *websocket.Conn, expectedRoomCode string) domain.Room {
	t.Helper()
	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("unexpected set room snapshot deadline error: %v", err)
	}
	var event Event
	if err := conn.ReadJSON(&event); err != nil {
		t.Fatalf("unexpected read room snapshot event error: %v", err)
	}
	if event.Type != EventRoomSnapshot {
		t.Fatalf("expected followup room.snapshot, got %s", event.Type)
	}
	return decodeRoomSnapshot(t, event, expectedRoomCode)
}

func decodeRoomSnapshot(t *testing.T, event Event, expectedRoomCode string) domain.Room {
	t.Helper()
	payload, err := json.Marshal(event.Data)
	if err != nil {
		t.Fatalf("unexpected marshal room snapshot error: %v", err)
	}
	var room domain.Room
	if err := json.Unmarshal(payload, &room); err != nil {
		t.Fatalf("unexpected unmarshal room snapshot error: %v", err)
	}
	if room.RoomCode != expectedRoomCode {
		t.Fatalf("expected room code %s, got %s", expectedRoomCode, room.RoomCode)
	}
	return room
}

func assertSeatOnlineState(t *testing.T, room domain.Room, playerID string, expectedOnline bool) {
	t.Helper()
	for _, seat := range room.Seats {
		if seat.PlayerID != playerID {
			continue
		}
		if seat.Online != expectedOnline {
			t.Fatalf("expected player %s online=%t, got %t", playerID, expectedOnline, seat.Online)
		}
		return
	}
	t.Fatalf("expected player %s to exist in room snapshot", playerID)
}

func assertNoEventWithin(t *testing.T, conn *websocket.Conn, duration time.Duration) {
	t.Helper()
	if err := conn.SetReadDeadline(time.Now().Add(duration)); err != nil {
		t.Fatalf("unexpected set no-event deadline error: %v", err)
	}
	var event Event
	if err := conn.ReadJSON(&event); err == nil {
		t.Fatalf("expected no event, got %s", event.Type)
	} else if !isTimeoutError(err) {
		t.Fatalf("expected timeout while waiting for no event, got %v", err)
	}
}

func waitForCondition(t *testing.T, timeout time.Duration, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition not satisfied before timeout")
}

func isTimeoutError(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "i/o timeout")
}

type recordingWSRepository struct {
	savedRooms          []store.RoomModel
	deletedRoomCode     string
	runtimeByRoom       map[string]store.RoomRuntimeModel
	savedRoundResults   []store.RoundResultModel
	savedMatchSummaries []store.MatchSummaryModel
	sessions            []store.SessionModel
}

func (r *recordingWSRepository) SaveRoom(model store.RoomModel) error {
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

func (r *recordingWSRepository) ListRooms() ([]store.RoomModel, error) {
	rooms := make([]store.RoomModel, 0, len(r.savedRooms))
	for _, model := range r.savedRooms {
		if model.DeletedAt.Valid {
			continue
		}
		rooms = append(rooms, model)
	}
	return rooms, nil
}

func (r *recordingWSRepository) DeleteRoom(roomCode string) error {
	r.deletedRoomCode = roomCode
	for i := range r.savedRooms {
		if r.savedRooms[i].RoomCode == roomCode {
			r.savedRooms[i].DeletedAt.Valid = true
			return nil
		}
	}
	return nil
}

func (r *recordingWSRepository) SaveRoomRuntime(model store.RoomRuntimeModel) error {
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

func (r *recordingWSRepository) GetRoomRuntime(roomCode string) (store.RoomRuntimeModel, error) {
	if r.runtimeByRoom == nil {
		return store.RoomRuntimeModel{}, errors.New("room runtime not found")
	}
	model, ok := r.runtimeByRoom[roomCode]
	if !ok || model.DeletedAt.Valid {
		return store.RoomRuntimeModel{}, errors.New("room runtime not found")
	}
	return model, nil
}

func (r *recordingWSRepository) DeleteRoomRuntime(roomCode string) error {
	if r.runtimeByRoom != nil {
		model, ok := r.runtimeByRoom[roomCode]
		if ok {
			model.DeletedAt.Valid = true
			r.runtimeByRoom[roomCode] = model
		}
	}
	return nil
}

func (r *recordingWSRepository) SaveRoundResult(model store.RoundResultModel) error {
	r.savedRoundResults = append(r.savedRoundResults, model)
	return nil
}

func (r *recordingWSRepository) ListRoundResults(roomCode string) ([]store.RoundResultModel, error) {
	results := make([]store.RoundResultModel, 0, len(r.savedRoundResults))
	for _, model := range r.savedRoundResults {
		if model.RoomCode == roomCode {
			results = append(results, model)
		}
	}
	return results, nil
}

func (r *recordingWSRepository) SaveMatchSummary(model store.MatchSummaryModel) error {
	r.savedMatchSummaries = append(r.savedMatchSummaries, model)
	return nil
}

func (r *recordingWSRepository) GetMatchSummary(roomCode string) (store.MatchSummaryModel, error) {
	for i := len(r.savedMatchSummaries) - 1; i >= 0; i-- {
		if r.savedMatchSummaries[i].RoomCode == roomCode {
			return r.savedMatchSummaries[i], nil
		}
	}
	return store.MatchSummaryModel{}, errors.New("match summary not found")
}

func (r *recordingWSRepository) SaveSession(model store.SessionModel) error {
	for i := range r.sessions {
		if r.sessions[i].Token == model.Token {
			r.sessions[i] = model
			return nil
		}
	}
	r.sessions = append(r.sessions, model)
	return nil
}

func (r *recordingWSRepository) ListSessions() ([]store.SessionModel, error) {
	return append([]store.SessionModel(nil), r.sessions...), nil
}

func (r *recordingWSRepository) SaveRoundOpening(store.RoundOpeningModel) error { return nil }
func (r *recordingWSRepository) GetRoundOpening(string, int) (store.RoundOpeningModel, error) {
	return store.RoundOpeningModel{}, errors.New("round log not found")
}
func (r *recordingWSRepository) AppendRoundAction(store.RoundActionLogModel) error { return nil }
func (r *recordingWSRepository) ListRoundActions(string, int) ([]store.RoundActionLogModel, error) {
	return nil, nil
}
func (r *recordingWSRepository) MaxRoundActionSeq(string, int) (int, error) { return 0, nil }

type stubRoomQuery struct {
	room    *domain.Room
	round   *domain.RoundState
	timeout runtime.TimeoutSnapshot
	summary domain.MatchSummary
}

func (s *stubRoomQuery) GetRoom(roomCode string) (*domain.Room, error) {
	if s.room == nil || s.room.RoomCode != roomCode {
		return nil, domainErr("room not found")
	}
	return s.room, nil
}

func (s *stubRoomQuery) GetCurrentRound(roomCode string) (*domain.RoundState, error) {
	if s.room == nil || s.room.RoomCode != roomCode {
		return nil, domainErr("room not found")
	}
	if s.room.Status != domain.RoomStatusPlaying {
		return nil, domainErr("room not playing")
	}
	if s.round == nil {
		return nil, domainErr("round not found")
	}
	return s.round, nil
}

func (s *stubRoomQuery) GetRoundTimeout(roomCode string) runtime.TimeoutSnapshot {
	if s.room == nil || s.room.RoomCode != roomCode || s.room.Status != domain.RoomStatusPlaying {
		return runtime.TimeoutSnapshot{}
	}
	return s.timeout
}

func (s *stubRoomQuery) GetMatchSummary(roomCode string) (domain.MatchSummary, error) {
	if s.room == nil || s.room.RoomCode != roomCode {
		return domain.MatchSummary{}, domainErr("room not found")
	}
	if len(s.summary.Rankings) == 0 {
		return domain.MatchSummary{}, domainErr("match summary not found")
	}
	return s.summary, nil
}

type domainErr string

func (e domainErr) Error() string {
	return string(e)
}
