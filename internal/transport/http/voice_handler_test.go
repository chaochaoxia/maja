package http

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"testing"
)

func buildVoiceUploadRequest(t *testing.T, url string, filename string, contentType string, content []byte, durationMs string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	_ = writer.WriteField("scope", "table")
	if durationMs != "" {
		_ = writer.WriteField("durationMs", durationMs)
	}
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", `form-data; name="file"; filename="`+filename+`"`)
	h.Set("Content-Type", contentType)
	part, err := writer.CreatePart(h)
	if err != nil {
		t.Fatalf("create multipart part failed: %v", err)
	}
	_, _ = part.Write(content)
	_ = writer.Close()

	req := httptest.NewRequest(http.MethodPost, url, &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

func TestVoiceUploadRequiresAuthAndServesUploadedClip(t *testing.T) {
	t.Setenv("MAJA_VOICE_DIR", t.TempDir())
	router := NewRouter(newTestDeps(nil))

	// 1. Guest (unauthenticated) must be rejected with 401
	guestReq := buildVoiceUploadRequest(t, "/api/voice/upload", "clip.webm", "audio/webm", []byte("fake-webm-bytes"), "2600")
	guestRec := httptest.NewRecorder()
	router.ServeHTTP(guestRec, guestReq)
	if guestRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for guest voice upload, got %d body=%s", guestRec.Code, guestRec.Body.String())
	}

	// 2. Register a real user and obtain authToken
	regBody, _ := json.Marshal(map[string]any{
		"username":        "voiceuser01",
		"password":        "pass1234",
		"confirmPassword": "pass1234",
		"nickname":        "语音测试员",
	})
	regRec := httptest.NewRecorder()
	regReq := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(regBody))
	regReq.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(regRec, regReq)
	if regRec.Code != http.StatusCreated {
		t.Fatalf("register failed: %d %s", regRec.Code, regRec.Body.String())
	}
	var regResp struct {
		AuthToken string `json:"authToken"`
	}
	_ = json.Unmarshal(regRec.Body.Bytes(), &regResp)

	// 3. Authenticated upload succeeds and file can be fetched back
	payload := []byte("OggS-fake-voice-payload-123456")
	upReq := buildVoiceUploadRequest(t, "/api/voice/upload", "clip.webm", "audio/webm", payload, "3400")
	upReq.Header.Set("X-Auth-Token", regResp.AuthToken)
	upRec := httptest.NewRecorder()
	router.ServeHTTP(upRec, upReq)
	if upRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on voice upload, got %d body=%s", upRec.Code, upRec.Body.String())
	}

	var upResp struct {
		AudioURL   string `json:"audioUrl"`
		DurationMs int    `json:"durationMs"`
	}
	if err := json.Unmarshal(upRec.Body.Bytes(), &upResp); err != nil {
		t.Fatalf("unmarshal upload resp failed: %v", err)
	}
	if upResp.AudioURL == "" || upResp.DurationMs != 3400 {
		t.Fatalf("unexpected upload response: %+v", upResp)
	}

	getRec := httptest.NewRecorder()
	getReq := httptest.NewRequest(http.MethodGet, upResp.AudioURL, nil)
	router.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("expected 200 fetching uploaded voice, got %d", getRec.Code)
	}
	if !bytes.Equal(getRec.Body.Bytes(), payload) {
		t.Fatalf("fetched voice payload mismatch")
	}
}
