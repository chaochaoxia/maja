package ws

import (
	"encoding/json"
	"maja/internal/domain"
	"maja/internal/service"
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
	round.LatestDraw = domain.Tile("2W")
	round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"2W"}, LatestDraw: domain.Tile("2W")}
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

type stubRoomQuery struct {
	room    *domain.Room
	round   *domain.RoundState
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
