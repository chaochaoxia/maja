package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthRegisterLoginAndCreateRoomAutoFillsUserProfile(t *testing.T) {
	router := NewRouter(nil)

	// 1. Register user
	regBody, _ := json.Marshal(map[string]any{
		"username":        "dongfeng_vip",
		"password":        "pass1234",
		"confirmPassword": "pass1234",
		"nickname":        "雀神小李",
		"avatar":          "avatar-3",
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(regBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on register, got %d body=%s", rec.Code, rec.Body.String())
	}

	var regResp struct {
		AuthToken string `json:"authToken"`
		User      struct {
			UserID   string `json:"userId"`
			Nickname string `json:"nickname"`
			Avatar   string `json:"avatar"`
			Level    int    `json:"level"`
			Title    string `json:"title"`
		} `json:"user"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &regResp); err != nil {
		t.Fatalf("unmarshal register response: %v", err)
	}
	if regResp.AuthToken == "" || regResp.User.Level != 1 || regResp.User.Title != "纯血大冤种" {
		t.Fatalf("unexpected register response: %+v", regResp)
	}

	// 2. Create room with X-Auth-Token and empty nickname/avatar -> auto-fills logged-in user profile!
	createBody, _ := json.Marshal(map[string]any{
		"totalRounds": 8,
	})
	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/api/rooms", bytes.NewReader(createBody))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("X-Auth-Token", regResp.AuthToken)
	router.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create room, got %d body=%s", rec2.Code, rec2.Body.String())
	}

	var roomResp struct {
		Room struct {
			Seats []struct {
				UserID   string `json:"userId"`
				Nickname string `json:"nickname"`
				Avatar   string `json:"avatar"`
				Level    int    `json:"level"`
				Title    string `json:"title"`
			} `json:"seats"`
		} `json:"room"`
	}
	if err := json.Unmarshal(rec2.Body.Bytes(), &roomResp); err != nil {
		t.Fatalf("unmarshal room response: %v", err)
	}
	seat0 := roomResp.Room.Seats[0]
	if seat0.UserID != regResp.User.UserID || seat0.Nickname != "雀神小李" || seat0.Avatar != "avatar-3" || seat0.Level != 1 || seat0.Title != "纯血大冤种" {
		t.Fatalf("expected seat 0 to inherit logged-in profile, got %+v", seat0)
	}

	// 3. Change password via PUT /api/account/password
	pwBody, _ := json.Marshal(map[string]any{
		"oldPassword":     "pass1234",
		"newPassword":     "newpass888",
		"confirmPassword": "newpass888",
	})
	rec3 := httptest.NewRecorder()
	req3 := httptest.NewRequest(http.MethodPut, "/api/account/password", bytes.NewReader(pwBody))
	req3.Header.Set("Content-Type", "application/json")
	req3.Header.Set("X-Auth-Token", regResp.AuthToken)
	router.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusOK {
		t.Fatalf("expected 200 on change password, got %d body=%s", rec3.Code, rec3.Body.String())
	}
}

func TestRouterAllowsTauriCORSPreflight(t *testing.T) {
	router := NewRouter(newTestDeps(nil))

	for _, origin := range []string{"tauri://localhost", "http://tauri.localhost"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodOptions, "/api/auth/login", nil)
		req.Header.Set("Origin", origin)
		req.Header.Set("Access-Control-Request-Method", http.MethodPost)
		req.Header.Set("Access-Control-Request-Headers", "Content-Type, X-Auth-Token")
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("origin=%s expected 204 on CORS preflight, got %d", origin, rec.Code)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != origin {
			t.Fatalf("expected Access-Control-Allow-Origin %s, got %q", origin, got)
		}
		if got := rec.Header().Get("Access-Control-Allow-Headers"); got == "" {
			t.Fatalf("origin=%s expected Access-Control-Allow-Headers to be set", origin)
		}
	}
}
