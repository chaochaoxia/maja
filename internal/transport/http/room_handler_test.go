package http

import (
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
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

func TestStartRoomStartsMatchAndReturnsPlayingRoom(t *testing.T) {
    router := NewRouter(newTestDeps(nil))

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
