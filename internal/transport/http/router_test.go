package http

import (
	"maja/internal/store"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthRoute(t *testing.T) {
	router := NewRouter(nil)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Body.String() != "ok" {
		t.Fatalf("expected ok, got %q", rec.Body.String())
	}
}

func TestNewRouterRegistersWebSocketRoomRoute(t *testing.T) {
	router := NewRouter(nil)
	req := httptest.NewRequest(http.MethodGet, "/ws/rooms/824613", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code == http.StatusNotFound {
		t.Fatal("expected websocket room route to be registered")
	}
}

func TestNewTestDepsInjectsRepositoryIntoRoomService(t *testing.T) {
	repo := &recordingRouterRepository{}
	deps := newTestDeps(repo)

	_, _, _, err := deps.RoomService.CreateRoom("阿杰", 8)
	if err != nil {
		t.Fatalf("unexpected create room error: %v", err)
	}
	if len(repo.savedRooms) != 1 {
		t.Fatalf("expected repository to save 1 room, got %d", len(repo.savedRooms))
	}
}

type recordingRouterRepository struct {
	savedRooms []store.RoomModel
}

func (r *recordingRouterRepository) SaveRoom(model store.RoomModel) error {
	r.savedRooms = append(r.savedRooms, model)
	return nil
}

func (r *recordingRouterRepository) SaveRoundResult(store.RoundResultModel) error {
	return nil
}

func (r *recordingRouterRepository) ListRoundResults(string) ([]store.RoundResultModel, error) {
	return nil, nil
}

func (r *recordingRouterRepository) SaveMatchSummary(store.MatchSummaryModel) error {
	return nil
}

func (r *recordingRouterRepository) GetMatchSummary(string) (store.MatchSummaryModel, error) {
	return store.MatchSummaryModel{}, nil
}
