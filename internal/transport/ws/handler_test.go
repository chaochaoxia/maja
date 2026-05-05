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
    if snapshot.RoomCode != "824613" {
        t.Fatalf("expected room code 824613, got %s", snapshot.RoomCode)
    }
    if snapshot.RoundIndex != 1 {
        t.Fatalf("expected round index 1, got %d", snapshot.RoundIndex)
    }
    if snapshot.TotalRounds != 8 {
        t.Fatalf("expected total rounds 8, got %d", snapshot.TotalRounds)
    }
    if snapshot.RemainingTiles != 83 {
        t.Fatalf("expected remaining tiles 83, got %d", snapshot.RemainingTiles)
    }
    if snapshot.Phase != domain.RoundPhaseActing {
        t.Fatalf("expected phase acting, got %s", snapshot.Phase)
    }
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

    if err := conn.WriteJSON(Event{Type: "player.action", Data: map[string]any{
        "action": "discard",
        "tile":   "5T",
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
    if round.LatestDiscard != domain.Tile("5T") {
        t.Fatalf("expected latest discard 5T, got %s", round.LatestDiscard)
    }
    if round.ReactionWindow == nil {
        t.Fatal("expected reaction window to be created")
    }
}

type stubRoomQuery struct {
    room  *domain.Room
    round *domain.RoundState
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

type domainErr string

func (e domainErr) Error() string {
    return string(e)
}
