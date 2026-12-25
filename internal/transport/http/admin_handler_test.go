package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"maja/internal/domain"
	"maja/internal/service"
)

func setupAdminTestRouter(t *testing.T) (*service.AuthService, *service.RoomService, http.Handler, string, string, string) {
	t.Helper()
	deps := newTestDeps(nil)
	authSvc := deps.AuthService.(*service.AuthService)
	roomSvc := deps.RoomService.(*service.RoomService)
	router := NewRouter(deps)

	adminUser, adminToken, err := authSvc.Register(service.RegisterInput{
		Username:        "boss_admin",
		Password:        "secret123",
		ConfirmPassword: "secret123",
		Nickname:        "超管",
	})
	if err != nil {
		t.Fatalf("register admin: %v", err)
	}
	if _, err := authSvc.SetUserRole(adminUser.UserID, domain.UserRoleAdmin); err != nil {
		t.Fatalf("promote admin: %v", err)
	}

	normalUser, playerToken, err := authSvc.Register(service.RegisterInput{
		Username:        "player_one",
		Password:        "secret123",
		ConfirmPassword: "secret123",
		Nickname:        "路人甲",
	})
	if err != nil {
		t.Fatalf("register normal user: %v", err)
	}

	return authSvc, roomSvc, router, adminToken, playerToken, normalUser.UserID
}

func TestAdminEndpointsEnforceRoleAndSupportUserRoomAndReplayManagement(t *testing.T) {
	authSvc, roomSvc, router, adminToken, playerToken, normalUserID := setupAdminTestRouter(t)

	// 1. Non-admin gets 403, unauthenticated gets 401
	unauthReq := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	unauthRec := httptest.NewRecorder()
	router.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated admin request, got %d", unauthRec.Code)
	}

	playerReq := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	playerReq.Header.Set("X-Auth-Token", playerToken)
	playerRec := httptest.NewRecorder()
	router.ServeHTTP(playerRec, playerReq)
	if playerRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin user, got %d", playerRec.Code)
	}

	// 2. Create a normal 2-player match so we have both an active room AND a recorded round opening for replay
	soloRoom, ownerID, _, err := roomSvc.CreateRoom("路人甲", 4)
	if err != nil {
		t.Fatalf("create room: %v", err)
	}
	if _, _, _, err := roomSvc.JoinRoom(soloRoom.RoomCode, "路人乙"); err != nil {
		t.Fatalf("join room: %v", err)
	}
	if err := roomSvc.StartMatch(soloRoom.RoomCode, ownerID); err != nil {
		t.Fatalf("start match: %v", err)
	}

	// 3. Overview works for admin
	ovReq := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	ovReq.Header.Set("X-Auth-Token", adminToken)
	ovRec := httptest.NewRecorder()
	router.ServeHTTP(ovRec, ovReq)
	if ovRec.Code != http.StatusOK {
		t.Fatalf("expected 200 overview, got %d: %s", ovRec.Code, ovRec.Body.String())
	}
	var ovPayload struct {
		Overview service.AdminOverview `json:"overview"`
	}
	if err := json.Unmarshal(ovRec.Body.Bytes(), &ovPayload); err != nil {
		t.Fatalf("decode overview: %v", err)
	}
	if ovPayload.Overview.TotalUsers < 2 || ovPayload.Overview.ActiveRooms < 1 || ovPayload.Overview.RecordedRounds < 1 {
		t.Fatalf("unexpected overview counts: %+v", ovPayload.Overview)
	}

	// 4. Replays list & God-view round replay work
	replaysReq := httptest.NewRequest(http.MethodGet, "/api/admin/replays", nil)
	replaysReq.Header.Set("X-Auth-Token", adminToken)
	replaysRec := httptest.NewRecorder()
	router.ServeHTTP(replaysRec, replaysReq)
	if replaysRec.Code != http.StatusOK {
		t.Fatalf("expected 200 replays list, got %d", replaysRec.Code)
	}

	replayReq := httptest.NewRequest(http.MethodGet, "/api/admin/replays/"+soloRoom.RoomCode+"/1", nil)
	replayReq.Header.Set("X-Auth-Token", adminToken)
	replayRec := httptest.NewRecorder()
	router.ServeHTTP(replayRec, replayReq)
	if replayRec.Code != http.StatusOK {
		t.Fatalf("expected 200 round replay, got %d: %s", replayRec.Code, replayRec.Body.String())
	}
	var replayPayload struct {
		Replay service.AdminRoundReplay `json:"replay"`
	}
	if err := json.Unmarshal(replayRec.Body.Bytes(), &replayPayload); err != nil {
		t.Fatalf("decode replay: %v", err)
	}
	if replayPayload.Replay.TotalFrames < 1 || len(replayPayload.Replay.Frames) < 1 {
		t.Fatalf("expected at least opening frame in replay, got %+v", replayPayload.Replay)
	}
	if len(replayPayload.Replay.Frames[0].Seats) != 4 {
		t.Fatalf("expected 4 seats in god-view frame, got %d", len(replayPayload.Replay.Frames[0].Seats))
	}

	// 5. Clear password & dismiss room
	clearPwReq := httptest.NewRequest(http.MethodPost, "/api/admin/rooms/"+soloRoom.RoomCode+"/clear-password", nil)
	clearPwReq.Header.Set("X-Auth-Token", adminToken)
	clearPwRec := httptest.NewRecorder()
	router.ServeHTTP(clearPwRec, clearPwReq)
	if clearPwRec.Code != http.StatusOK {
		t.Fatalf("expected 200 clear password, got %d", clearPwRec.Code)
	}

	dismissReq := httptest.NewRequest(http.MethodPost, "/api/admin/rooms/"+soloRoom.RoomCode+"/dismiss", nil)
	dismissReq.Header.Set("X-Auth-Token", adminToken)
	dismissRec := httptest.NewRecorder()
	router.ServeHTTP(dismissRec, dismissReq)
	if dismissRec.Code != http.StatusOK {
		t.Fatalf("expected 200 dismiss room, got %d", dismissRec.Code)
	}

	// 6. Admin bans normal user -> existing token becomes invalid and login is rejected
	banBody, _ := json.Marshal(map[string]any{"banned": true, "exp": 500})
	banReq := httptest.NewRequest(http.MethodPatch, "/api/admin/users/"+normalUserID, bytes.NewReader(banBody))
	banReq.Header.Set("X-Auth-Token", adminToken)
	banReq.Header.Set("Content-Type", "application/json")
	banRec := httptest.NewRecorder()
	router.ServeHTTP(banRec, banReq)
	if banRec.Code != http.StatusOK {
		t.Fatalf("expected 200 ban user, got %d: %s", banRec.Code, banRec.Body.String())
	}

	if _, ok := authSvc.Authenticate(playerToken); ok {
		t.Fatalf("expected banned user token to be invalidated")
	}
	if _, _, err := authSvc.Login("player_one", "secret123"); err == nil || err.Error() != "account is banned" {
		t.Fatalf("expected account is banned error on login, got %v", err)
	}
}
