package http

import (
	"encoding/json"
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

func TestGetActiveRoomRestoresLoggedInUserAndGuestSession(t *testing.T) {
	deps := newTestDeps(nil)
	router := NewRouter(deps)

	// 1. Registered user creates a solo playing room and queries /api/rooms/active with X-Auth-Token only
	_, authToken, err := deps.AuthService.Register(service.RegisterInput{
		Username:        "rejoin_vip",
		Password:        "pass1234",
		ConfirmPassword: "pass1234",
		Nickname:        "重连雀神",
	})
	if err != nil {
		t.Fatalf("unexpected register error: %v", err)
	}

	soloReq := httptest.NewRequest(http.MethodPost, "/api/rooms/solo", strings.NewReader(`{"nickname":"重连雀神","totalRounds":8,"ruleSet":"hongzhong"}`))
	soloReq.Header.Set("Content-Type", "application/json")
	soloReq.Header.Set("X-Auth-Token", authToken)
	soloRec := httptest.NewRecorder()
	router.ServeHTTP(soloRec, soloReq)
	if soloRec.Code != http.StatusCreated {
		t.Fatalf("expected solo 201, got %d: %s", soloRec.Code, soloRec.Body.String())
	}

	activeReq := httptest.NewRequest(http.MethodGet, "/api/rooms/active", nil)
	activeReq.Header.Set("X-Auth-Token", authToken)
	activeRec := httptest.NewRecorder()
	router.ServeHTTP(activeRec, activeReq)
	if activeRec.Code != http.StatusOK {
		t.Fatalf("expected active 200, got %d: %s", activeRec.Code, activeRec.Body.String())
	}
	var authActiveResp struct {
		ActiveRoom *service.ActiveRoomInfo `json:"activeRoom"`
	}
	if err := json.Unmarshal(activeRec.Body.Bytes(), &authActiveResp); err != nil {
		t.Fatalf("decode active room failed: %v", err)
	}
	if authActiveResp.ActiveRoom == nil || authActiveResp.ActiveRoom.Status != domain.RoomStatusPlaying || authActiveResp.ActiveRoom.RuleSet != domain.RuleSetHongzhong || authActiveResp.ActiveRoom.PlayerToken == "" {
		t.Fatalf("expected active playing hongzhong room for auth user, got %+v", authActiveResp.ActiveRoom)
	}

	// 2. Guest creates a waiting room and queries /api/rooms/active with roomCode + X-Player-Token
	deps.RoomService.(*service.RoomService).SetRoomCodeGenerator(func() string { return "661122" })
	guestCreateReq := httptest.NewRequest(http.MethodPost, "/api/rooms", strings.NewReader(`{"nickname":"游客小李","totalRounds":4}`))
	guestCreateReq.Header.Set("Content-Type", "application/json")
	guestCreateRec := httptest.NewRecorder()
	router.ServeHTTP(guestCreateRec, guestCreateReq)
	if guestCreateRec.Code != http.StatusCreated {
		t.Fatalf("expected guest create 201, got %d", guestCreateRec.Code)
	}
	var guestCreated struct {
		Room        domain.Room `json:"room"`
		PlayerID    string      `json:"playerId"`
		PlayerToken string      `json:"playerToken"`
	}
	if err := json.Unmarshal(guestCreateRec.Body.Bytes(), &guestCreated); err != nil {
		t.Fatalf("decode guest room failed: %v", err)
	}

	guestActiveReq := httptest.NewRequest(http.MethodGet, "/api/rooms/active?roomCode="+guestCreated.Room.RoomCode, nil)
	guestActiveReq.Header.Set("X-Player-Token", guestCreated.PlayerToken)
	guestActiveRec := httptest.NewRecorder()
	router.ServeHTTP(guestActiveRec, guestActiveReq)
	if guestActiveRec.Code != http.StatusOK {
		t.Fatalf("expected guest active 200, got %d", guestActiveRec.Code)
	}
	var guestActiveResp struct {
		ActiveRoom *service.ActiveRoomInfo `json:"activeRoom"`
	}
	if err := json.Unmarshal(guestActiveRec.Body.Bytes(), &guestActiveResp); err != nil {
		t.Fatalf("decode guest active failed: %v", err)
	}
	if guestActiveResp.ActiveRoom == nil || guestActiveResp.ActiveRoom.RoomCode != guestCreated.Room.RoomCode || guestActiveResp.ActiveRoom.Status != domain.RoomStatusWaiting {
		t.Fatalf("expected waiting room for guest, got %+v", guestActiveResp.ActiveRoom)
	}

	// 3. Dismissing guest room clears activeRoom
	dismissReq := httptest.NewRequest(http.MethodPost, "/api/rooms/"+guestCreated.Room.RoomCode+"/dismiss", nil)
	dismissReq.Header.Set("Authorization", "Bearer "+guestCreated.PlayerToken)
	dismissRec := httptest.NewRecorder()
	router.ServeHTTP(dismissRec, dismissReq)
	if dismissRec.Code != http.StatusNoContent {
		t.Fatalf("expected dismiss 204, got %d", dismissRec.Code)
	}

	afterDismissReq := httptest.NewRequest(http.MethodGet, "/api/rooms/active?roomCode="+guestCreated.Room.RoomCode, nil)
	afterDismissReq.Header.Set("X-Player-Token", guestCreated.PlayerToken)
	afterDismissRec := httptest.NewRecorder()
	router.ServeHTTP(afterDismissRec, afterDismissReq)
	if !strings.Contains(afterDismissRec.Body.String(), `"activeRoom":null`) {
		t.Fatalf("expected null activeRoom after dismiss, got %s", afterDismissRec.Body.String())
	}
}

func TestRoomPasswordProtectionAndOnlineRoomListing(t *testing.T) {
	deps := newTestDeps(nil)
	router := NewRouter(deps)

	// 1. Create a password-protected hongzhong room
	deps.RoomService.(*service.RoomService).SetRoomCodeGenerator(func() string { return "881122" })
	createLockedReq := httptest.NewRequest(
		http.MethodPost,
		"/api/rooms",
		strings.NewReader(`{"nickname":"加密房主","totalRounds":8,"ruleSet":"hongzhong","password":"6688"}`),
	)
	createLockedReq.Header.Set("Content-Type", "application/json")
	createLockedRec := httptest.NewRecorder()
	router.ServeHTTP(createLockedRec, createLockedReq)
	if createLockedRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for locked room, got %d: %s", createLockedRec.Code, createLockedRec.Body.String())
	}
	if !strings.Contains(createLockedRec.Body.String(), `"hasPassword":true`) {
		t.Fatalf("expected hasPassword:true in create response, got %s", createLockedRec.Body.String())
	}
	if strings.Contains(createLockedRec.Body.String(), "6688") || strings.Contains(createLockedRec.Body.String(), "passwordHash") {
		t.Fatalf("password or hash must never leak in response: %s", createLockedRec.Body.String())
	}

	// 2. Create a public classic room
	deps.RoomService.(*service.RoomService).SetRoomCodeGenerator(func() string { return "881133" })
	createOpenReq := httptest.NewRequest(
		http.MethodPost,
		"/api/rooms",
		strings.NewReader(`{"nickname":"公开房主","totalRounds":4,"ruleSet":"classic"}`),
	)
	createOpenReq.Header.Set("Content-Type", "application/json")
	createOpenRec := httptest.NewRecorder()
	router.ServeHTTP(createOpenRec, createOpenReq)
	if createOpenRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for open room, got %d", createOpenRec.Code)
	}

	// 3. List online rooms with search and ruleSet filter
	listReq := httptest.NewRequest(http.MethodGet, "/api/rooms/online?q=加密&ruleSet=hongzhong", nil)
	listRec := httptest.NewRecorder()
	router.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for online rooms, got %d", listRec.Code)
	}
	var listResp struct {
		Rooms []service.OnlineRoomItem `json:"rooms"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("decode online rooms failed: %v", err)
	}
	if len(listResp.Rooms) != 1 || listResp.Rooms[0].RoomCode != "881122" || !listResp.Rooms[0].HasPassword {
		t.Fatalf("expected 1 locked hongzhong room 881122, got %+v", listResp.Rooms)
	}

	// 4. Joining locked room without password -> 403 PASSWORD_REQUIRED
	noPwReq := httptest.NewRequest(http.MethodPost, "/api/rooms/join", strings.NewReader(`{"roomCode":"881122","nickname":"路人甲"}`))
	noPwReq.Header.Set("Content-Type", "application/json")
	noPwRec := httptest.NewRecorder()
	router.ServeHTTP(noPwRec, noPwReq)
	if noPwRec.Code != http.StatusForbidden || !strings.Contains(noPwRec.Body.String(), "PASSWORD_REQUIRED") {
		t.Fatalf("expected 403 PASSWORD_REQUIRED, got %d: %s", noPwRec.Code, noPwRec.Body.String())
	}

	// 5. Joining locked room with wrong password -> 403 INVALID_PASSWORD
	wrongPwReq := httptest.NewRequest(http.MethodPost, "/api/rooms/join", strings.NewReader(`{"roomCode":"881122","nickname":"路人甲","password":"0000"}`))
	wrongPwReq.Header.Set("Content-Type", "application/json")
	wrongPwRec := httptest.NewRecorder()
	router.ServeHTTP(wrongPwRec, wrongPwReq)
	if wrongPwRec.Code != http.StatusForbidden || !strings.Contains(wrongPwRec.Body.String(), "INVALID_PASSWORD") {
		t.Fatalf("expected 403 INVALID_PASSWORD, got %d: %s", wrongPwRec.Code, wrongPwRec.Body.String())
	}

	// 6. Joining locked room with correct password -> 200 OK
	okPwReq := httptest.NewRequest(http.MethodPost, "/api/rooms/join", strings.NewReader(`{"roomCode":"881122","nickname":"路人甲","password":"6688"}`))
	okPwReq.Header.Set("Content-Type", "application/json")
	okPwRec := httptest.NewRecorder()
	router.ServeHTTP(okPwRec, okPwReq)
	if okPwRec.Code != http.StatusOK {
		t.Fatalf("expected 200 with correct password, got %d: %s", okPwRec.Code, okPwRec.Body.String())
	}
}
