package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"maja/internal/domain"
	"maja/internal/service"
)

func TestCreateRoomReturnsRoomCodeAndPlayerToken(t *testing.T) {
	router := NewRouter(newTestDeps(nil))
	req := httptest.NewRequest(http.MethodPost, "/api/rooms", strings.NewReader(`{"nickname":"阿杰","totalRounds":8}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "roomCode") {
		t.Fatalf("expected roomCode in response, got %s", body)
	}
	if !strings.Contains(body, "playerToken") {
		t.Fatalf("expected playerToken in response, got %s", body)
	}
}

func TestJoinRoomReturnsJoinedSeatInfo(t *testing.T) {
	router := NewRouter(newTestDeps(nil))

	createReq := httptest.NewRequest(http.MethodPost, "/api/rooms", strings.NewReader(`{"nickname":"阿杰","totalRounds":8}`))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, createReq)

	joinReq := httptest.NewRequest(http.MethodPost, "/api/rooms/join", strings.NewReader(`{"roomCode":"824613","nickname":"阿强"}`))
	joinReq.Header.Set("Content-Type", "application/json")
	joinRec := httptest.NewRecorder()
	router.ServeHTTP(joinRec, joinReq)

	if joinRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", joinRec.Code)
	}
	if !strings.Contains(joinRec.Body.String(), "阿强") {
		t.Fatalf("expected nickname 阿强 in response, got %s", joinRec.Body.String())
	}
}

func TestJoinRoomRejectsPlayingRoom(t *testing.T) {
	deps := newTestDeps(nil)
	router := NewRouter(deps)

	createReq := httptest.NewRequest(http.MethodPost, "/api/rooms", strings.NewReader(`{"nickname":"阿杰","totalRounds":8}`))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, createReq)

	joinBodies := []string{
		`{"roomCode":"824613","nickname":"阿强"}`,
		`{"roomCode":"824613","nickname":"阿明"}`,
		`{"roomCode":"824613","nickname":"阿红"}`,
	}
	for _, body := range joinBodies {
		joinReq := httptest.NewRequest(http.MethodPost, "/api/rooms/join", strings.NewReader(body))
		joinReq.Header.Set("Content-Type", "application/json")
		joinRec := httptest.NewRecorder()
		router.ServeHTTP(joinRec, joinReq)
		if joinRec.Code != http.StatusOK {
			t.Fatalf("expected join 200, got %d", joinRec.Code)
		}
	}

	startReq := httptest.NewRequest(http.MethodPost, "/api/rooms/824613/start", nil)
	startReq.Header.Set("Authorization", "Bearer token-p_001")
	startRec := httptest.NewRecorder()
	router.ServeHTTP(startRec, startReq)
	if startRec.Code != http.StatusOK {
		t.Fatalf("expected start 200, got %d", startRec.Code)
	}

	joinReq := httptest.NewRequest(http.MethodPost, "/api/rooms/join", strings.NewReader(`{"roomCode":"824613","nickname":"路人"}`))
	joinReq.Header.Set("Content-Type", "application/json")
	joinRec := httptest.NewRecorder()
	router.ServeHTTP(joinRec, joinReq)

	if joinRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", joinRec.Code)
	}
	if !strings.Contains(joinRec.Body.String(), "room already started") {
		t.Fatalf("expected room already started error, got %s", joinRec.Body.String())
	}
}

func TestJoinRoomRejectsFinishedRoom(t *testing.T) {
	deps := newTestDeps(nil)
	router := NewRouter(deps)

	ownerReq := httptest.NewRequest(http.MethodPost, "/api/rooms", strings.NewReader(`{"nickname":"阿杰","totalRounds":1}`))
	ownerReq.Header.Set("Content-Type", "application/json")
	ownerRec := httptest.NewRecorder()
	router.ServeHTTP(ownerRec, ownerReq)

	joinBodies := []string{
		`{"roomCode":"824613","nickname":"阿强"}`,
		`{"roomCode":"824613","nickname":"阿明"}`,
		`{"roomCode":"824613","nickname":"阿红"}`,
	}
	for _, body := range joinBodies {
		joinReq := httptest.NewRequest(http.MethodPost, "/api/rooms/join", strings.NewReader(body))
		joinReq.Header.Set("Content-Type", "application/json")
		joinRec := httptest.NewRecorder()
		router.ServeHTTP(joinRec, joinReq)
		if joinRec.Code != http.StatusOK {
			t.Fatalf("expected join 200, got %d", joinRec.Code)
		}
	}

	roomService, ok := deps.RoomService.(*service.RoomService)
	if !ok {
		t.Fatal("expected concrete RoomService")
	}
	_, err := roomService.StartMatchByToken("824613", "token-p_001")
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}
	currentRound, err := roomService.GetCurrentRound("824613")
	if err != nil {
		t.Fatalf("unexpected get current round error: %v", err)
	}
	currentRound.Phase = domain.RoundPhaseSettling
	currentRound.Result = &domain.RoundResult{WinnerSeats: []int{0}}
	_, err = roomService.StartNextRoundByToken("824613", "token-p_001")
	if err != nil {
		t.Fatalf("unexpected finish match error: %v", err)
	}

	joinReq := httptest.NewRequest(http.MethodPost, "/api/rooms/join", strings.NewReader(`{"roomCode":"824613","nickname":"路人"}`))
	joinReq.Header.Set("Content-Type", "application/json")
	joinRec := httptest.NewRecorder()
	router.ServeHTTP(joinRec, joinReq)

	if joinRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", joinRec.Code)
	}
	if !strings.Contains(joinRec.Body.String(), "room already finished") {
		t.Fatalf("expected room already finished error, got %s", joinRec.Body.String())
	}
}

func TestGetRoomReturnsRoomSnapshot(t *testing.T) {
	router := NewRouter(newTestDeps(nil))

	createReq := httptest.NewRequest(http.MethodPost, "/api/rooms", strings.NewReader(`{"nickname":"阿杰","totalRounds":8}`))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, createReq)

	getReq := httptest.NewRequest(http.MethodGet, "/api/rooms/824613", nil)
	getRec := httptest.NewRecorder()
	router.ServeHTTP(getRec, getReq)

	if getRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", getRec.Code)
	}
	if !strings.Contains(getRec.Body.String(), "824613") {
		t.Fatalf("expected room code in response, got %s", getRec.Body.String())
	}
}

func TestLeaveRoomReturnsUpdatedRoom(t *testing.T) {
	router := NewRouter(newTestDeps(nil))

	createReq := httptest.NewRequest(http.MethodPost, "/api/rooms", strings.NewReader(`{"nickname":"阿杰","totalRounds":8}`))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, createReq)

	joinReq := httptest.NewRequest(http.MethodPost, "/api/rooms/join", strings.NewReader(`{"roomCode":"824613","nickname":"阿强"}`))
	joinReq.Header.Set("Content-Type", "application/json")
	joinRec := httptest.NewRecorder()
	router.ServeHTTP(joinRec, joinReq)

	leaveReq := httptest.NewRequest(http.MethodPost, "/api/rooms/824613/leave", nil)
	leaveReq.Header.Set("Authorization", "Bearer token-p_002")
	leaveRec := httptest.NewRecorder()
	router.ServeHTTP(leaveRec, leaveReq)

	if leaveRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", leaveRec.Code)
	}
	body := leaveRec.Body.String()
	if !strings.Contains(body, `"seatIndex":1`) {
		t.Fatalf("expected seat 1 in response, got %s", body)
	}
	if strings.Contains(body, `"playerId":"p_002"`) {
		t.Fatalf("expected player p_002 removed from response, got %s", body)
	}
}

func TestLeaveRoomRequiresToken(t *testing.T) {
	router := NewRouter(newTestDeps(nil))

	req := httptest.NewRequest(http.MethodPost, "/api/rooms/824613/leave", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "missing token") {
		t.Fatalf("expected missing token error, got %s", rec.Body.String())
	}
}

func TestDismissRoomReturnsNoContent(t *testing.T) {
	router := NewRouter(newTestDeps(nil))

	createReq := httptest.NewRequest(http.MethodPost, "/api/rooms", strings.NewReader(`{"nickname":"阿杰","totalRounds":8}`))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, createReq)

	dismissReq := httptest.NewRequest(http.MethodPost, "/api/rooms/824613/dismiss", nil)
	dismissReq.Header.Set("Authorization", "Bearer token-p_001")
	dismissRec := httptest.NewRecorder()
	router.ServeHTTP(dismissRec, dismissReq)

	if dismissRec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", dismissRec.Code)
	}
	if dismissRec.Body.Len() != 0 {
		t.Fatalf("expected empty body, got %s", dismissRec.Body.String())
	}
}

func TestDismissRoomRequiresToken(t *testing.T) {
	router := NewRouter(newTestDeps(nil))

	req := httptest.NewRequest(http.MethodPost, "/api/rooms/824613/dismiss", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "missing token") {
		t.Fatalf("expected missing token error, got %s", rec.Body.String())
	}
}

func TestDismissRoomRejectsNonOwner(t *testing.T) {
	router := NewRouter(newTestDeps(nil))

	createReq := httptest.NewRequest(http.MethodPost, "/api/rooms", strings.NewReader(`{"nickname":"阿杰","totalRounds":8}`))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, createReq)

	joinReq := httptest.NewRequest(http.MethodPost, "/api/rooms/join", strings.NewReader(`{"roomCode":"824613","nickname":"阿强"}`))
	joinReq.Header.Set("Content-Type", "application/json")
	joinRec := httptest.NewRecorder()
	router.ServeHTTP(joinRec, joinReq)

	dismissReq := httptest.NewRequest(http.MethodPost, "/api/rooms/824613/dismiss", nil)
	dismissReq.Header.Set("Authorization", "Bearer token-p_002")
	dismissRec := httptest.NewRecorder()
	router.ServeHTTP(dismissRec, dismissReq)

	if dismissRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", dismissRec.Code)
	}
}

func TestStartRoomStartsMatchAndReturnsPlayingRoom(t *testing.T) {
	router := NewRouter(newTestDeps(nil))

	ownerReq := httptest.NewRequest(http.MethodPost, "/api/rooms", strings.NewReader(`{"nickname":"阿杰","totalRounds":8}`))
	ownerReq.Header.Set("Content-Type", "application/json")
	ownerRec := httptest.NewRecorder()
	router.ServeHTTP(ownerRec, ownerReq)

	joinReq := httptest.NewRequest(http.MethodPost, "/api/rooms/join", strings.NewReader(`{"roomCode":"824613","nickname":"阿强"}`))
	joinReq.Header.Set("Content-Type", "application/json")
	joinRec := httptest.NewRecorder()
	router.ServeHTTP(joinRec, joinReq)
	if joinRec.Code != http.StatusOK {
		t.Fatalf("expected join 200, got %d", joinRec.Code)
	}

	startReq := httptest.NewRequest(http.MethodPost, "/api/rooms/824613/start", nil)
	startReq.Header.Set("Authorization", "Bearer token-p_001")
	startRec := httptest.NewRecorder()
	router.ServeHTTP(startRec, startReq)

	if startRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", startRec.Code)
	}
	body := startRec.Body.String()
	if !strings.Contains(body, `"status":"playing"`) {
		t.Fatalf("expected playing status in response, got %s", body)
	}
	if !strings.Contains(body, `"currentRound":1`) {
		t.Fatalf("expected currentRound 1 in response, got %s", body)
	}
}

func TestStartNextRoundReturnsUpdatedRoom(t *testing.T) {
	deps := newTestDeps(nil)
	router := NewRouter(deps)

	ownerReq := httptest.NewRequest(http.MethodPost, "/api/rooms", strings.NewReader(`{"nickname":"阿杰","totalRounds":8}`))
	ownerReq.Header.Set("Content-Type", "application/json")
	ownerRec := httptest.NewRecorder()
	router.ServeHTTP(ownerRec, ownerReq)

	joinBodies := []string{
		`{"roomCode":"824613","nickname":"阿强"}`,
		`{"roomCode":"824613","nickname":"阿明"}`,
		`{"roomCode":"824613","nickname":"阿红"}`,
	}
	for _, body := range joinBodies {
		joinReq := httptest.NewRequest(http.MethodPost, "/api/rooms/join", strings.NewReader(body))
		joinReq.Header.Set("Content-Type", "application/json")
		joinRec := httptest.NewRecorder()
		router.ServeHTTP(joinRec, joinReq)
		if joinRec.Code != http.StatusOK {
			t.Fatalf("expected join 200, got %d", joinRec.Code)
		}
	}

	roomService, ok := deps.RoomService.(*service.RoomService)
	if !ok {
		t.Fatal("expected concrete RoomService")
	}

	_, err := roomService.StartMatchByToken("824613", "token-p_001")
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}

	round, err := roomService.GetCurrentRound("824613")
	if err != nil {
		t.Fatalf("unexpected get current round error: %v", err)
	}
	round.Phase = domain.RoundPhaseSettling
	round.Result = &domain.RoundResult{WinnerSeats: []int{2}}

	nextReq := httptest.NewRequest(http.MethodPost, "/api/rooms/824613/rounds/next", nil)
	nextReq.Header.Set("Authorization", "Bearer token-p_001")
	nextRec := httptest.NewRecorder()
	router.ServeHTTP(nextRec, nextReq)

	if nextRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", nextRec.Code)
	}
	body := nextRec.Body.String()
	if !strings.Contains(body, `"status":"playing"`) {
		t.Fatalf("expected playing status in response, got %s", body)
	}
	if !strings.Contains(body, `"currentRound":2`) {
		t.Fatalf("expected currentRound 2 in response, got %s", body)
	}
}

func TestStartNextRoundRequiresToken(t *testing.T) {
	router := NewRouter(newTestDeps(nil))

	req := httptest.NewRequest(http.MethodPost, "/api/rooms/824613/rounds/next", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "missing token") {
		t.Fatalf("expected missing token error, got %s", rec.Body.String())
	}
}

func TestStartNextRoundRejectsNonOwner(t *testing.T) {
	deps := newTestDeps(nil)
	router := NewRouter(deps)

	ownerReq := httptest.NewRequest(http.MethodPost, "/api/rooms", strings.NewReader(`{"nickname":"阿杰","totalRounds":8}`))
	ownerReq.Header.Set("Content-Type", "application/json")
	ownerRec := httptest.NewRecorder()
	router.ServeHTTP(ownerRec, ownerReq)

	joinBodies := []string{
		`{"roomCode":"824613","nickname":"阿强"}`,
		`{"roomCode":"824613","nickname":"阿明"}`,
		`{"roomCode":"824613","nickname":"阿红"}`,
	}
	for _, body := range joinBodies {
		joinReq := httptest.NewRequest(http.MethodPost, "/api/rooms/join", strings.NewReader(body))
		joinReq.Header.Set("Content-Type", "application/json")
		joinRec := httptest.NewRecorder()
		router.ServeHTTP(joinRec, joinReq)
		if joinRec.Code != http.StatusOK {
			t.Fatalf("expected join 200, got %d", joinRec.Code)
		}
	}

	roomService, ok := deps.RoomService.(*service.RoomService)
	if !ok {
		t.Fatal("expected concrete RoomService")
	}

	_, err := roomService.StartMatchByToken("824613", "token-p_001")
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}

	round, err := roomService.GetCurrentRound("824613")
	if err != nil {
		t.Fatalf("unexpected get current round error: %v", err)
	}
	round.Phase = domain.RoundPhaseSettling
	round.Result = &domain.RoundResult{WinnerSeats: []int{2}}

	nextReq := httptest.NewRequest(http.MethodPost, "/api/rooms/824613/rounds/next", nil)
	nextReq.Header.Set("Authorization", "Bearer token-p_002")
	nextRec := httptest.NewRecorder()
	router.ServeHTTP(nextRec, nextReq)

	if nextRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", nextRec.Code)
	}
}

func TestStartNextRoundReturnsFinishedRoomWhenMatchEnds(t *testing.T) {
	deps := newTestDeps(nil)
	router := NewRouter(deps)

	ownerReq := httptest.NewRequest(http.MethodPost, "/api/rooms", strings.NewReader(`{"nickname":"阿杰","totalRounds":1}`))
	ownerReq.Header.Set("Content-Type", "application/json")
	ownerRec := httptest.NewRecorder()
	router.ServeHTTP(ownerRec, ownerReq)

	joinBodies := []string{
		`{"roomCode":"824613","nickname":"阿强"}`,
		`{"roomCode":"824613","nickname":"阿明"}`,
		`{"roomCode":"824613","nickname":"阿红"}`,
	}
	for _, body := range joinBodies {
		joinReq := httptest.NewRequest(http.MethodPost, "/api/rooms/join", strings.NewReader(body))
		joinReq.Header.Set("Content-Type", "application/json")
		joinRec := httptest.NewRecorder()
		router.ServeHTTP(joinRec, joinReq)
		if joinRec.Code != http.StatusOK {
			t.Fatalf("expected join 200, got %d", joinRec.Code)
		}
	}

	roomService, ok := deps.RoomService.(*service.RoomService)
	if !ok {
		t.Fatal("expected concrete RoomService")
	}

	_, err := roomService.StartMatchByToken("824613", "token-p_001")
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}

	round, err := roomService.GetCurrentRound("824613")
	if err != nil {
		t.Fatalf("unexpected get current round error: %v", err)
	}
	round.Phase = domain.RoundPhaseSettling
	round.Result = &domain.RoundResult{
		WinnerSeats:             []int{1},
		WinType:                 "discard_hu",
		SourceSeat:              3,
		PaymentType:             "dianpao",
		ScoreDeltas:             map[int]int{1: 6, 3: -6},
		HuScoreDeltas:           map[int]int{1: 6, 3: -6},
		GangScoreDeltas:         map[int]int{},
		FollowDealerScoreDeltas: map[int]int{},
	}

	nextReq := httptest.NewRequest(http.MethodPost, "/api/rooms/824613/rounds/next", nil)
	nextReq.Header.Set("Authorization", "Bearer token-p_001")
	nextRec := httptest.NewRecorder()
	router.ServeHTTP(nextRec, nextReq)

	if nextRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", nextRec.Code)
	}
	body := nextRec.Body.String()
	if !strings.Contains(body, `"status":"finished"`) {
		t.Fatalf("expected finished status in response, got %s", body)
	}
	if !strings.Contains(body, `"currentRound":1`) {
		t.Fatalf("expected currentRound 1 in response, got %s", body)
	}
}

func TestGetRoomSummaryReturnsMatchSummaryAfterMatchEnds(t *testing.T) {
	deps := newTestDeps(nil)
	router := NewRouter(deps)

	ownerReq := httptest.NewRequest(http.MethodPost, "/api/rooms", strings.NewReader(`{"nickname":"阿杰","totalRounds":1}`))
	ownerReq.Header.Set("Content-Type", "application/json")
	ownerRec := httptest.NewRecorder()
	router.ServeHTTP(ownerRec, ownerReq)

	joinBodies := []string{
		`{"roomCode":"824613","nickname":"阿强"}`,
		`{"roomCode":"824613","nickname":"阿明"}`,
		`{"roomCode":"824613","nickname":"阿红"}`,
	}
	for _, body := range joinBodies {
		joinReq := httptest.NewRequest(http.MethodPost, "/api/rooms/join", strings.NewReader(body))
		joinReq.Header.Set("Content-Type", "application/json")
		joinRec := httptest.NewRecorder()
		router.ServeHTTP(joinRec, joinReq)
		if joinRec.Code != http.StatusOK {
			t.Fatalf("expected join 200, got %d", joinRec.Code)
		}
	}

	roomService, ok := deps.RoomService.(*service.RoomService)
	if !ok {
		t.Fatal("expected concrete RoomService")
	}

	_, err := roomService.StartMatchByToken("824613", "token-p_001")
	if err != nil {
		t.Fatalf("unexpected start match error: %v", err)
	}

	round, err := roomService.GetCurrentRound("824613")
	if err != nil {
		t.Fatalf("unexpected get current round error: %v", err)
	}
	round.Phase = domain.RoundPhaseSettling
	round.Result = &domain.RoundResult{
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

	finishReq := httptest.NewRequest(http.MethodPost, "/api/rooms/824613/rounds/next", nil)
	finishReq.Header.Set("Authorization", "Bearer token-p_001")
	finishRec := httptest.NewRecorder()
	router.ServeHTTP(finishRec, finishReq)
	if finishRec.Code != http.StatusOK {
		t.Fatalf("expected finish 200, got %d", finishRec.Code)
	}

	summaryReq := httptest.NewRequest(http.MethodGet, "/api/rooms/824613/summary", nil)
	summaryRec := httptest.NewRecorder()
	router.ServeHTTP(summaryRec, summaryReq)

	if summaryRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", summaryRec.Code)
	}
	summaryBody := summaryRec.Body.String()
	if !strings.Contains(summaryBody, `"rankings"`) {
		t.Fatalf("expected rankings in response, got %s", summaryBody)
	}
	if !strings.Contains(summaryBody, `"nickname":"阿杰"`) {
		t.Fatalf("expected 阿杰 in summary, got %s", summaryBody)
	}
	if !strings.Contains(summaryBody, `"score":12`) {
		t.Fatalf("expected score 12 in summary, got %s", summaryBody)
	}
	if !strings.Contains(summaryBody, `"zimoCount":1`) {
		t.Fatalf("expected zimoCount 1 in summary, got %s", summaryBody)
	}
}
