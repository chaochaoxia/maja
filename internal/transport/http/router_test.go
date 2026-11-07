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
	savedRooms      []store.RoomModel
	deletedRoomCode string
}

func (r *recordingRouterRepository) SaveRoom(model store.RoomModel) error {
	for i := range r.savedRooms {
		if r.savedRooms[i].RoomCode == model.RoomCode {
			model.ID = r.savedRooms[i].ID
			r.savedRooms[i] = model
			return nil
		}
	}
	r.savedRooms = append(r.savedRooms, model)
	return nil
}

func (r *recordingRouterRepository) ListRooms() ([]store.RoomModel, error) {
	rooms := make([]store.RoomModel, 0, len(r.savedRooms))
	for _, model := range r.savedRooms {
		if model.DeletedAt.Valid {
			continue
		}
		rooms = append(rooms, model)
	}
	return rooms, nil
}

func (r *recordingRouterRepository) DeleteRoom(roomCode string) error {
	r.deletedRoomCode = roomCode
	for i := range r.savedRooms {
		if r.savedRooms[i].RoomCode == roomCode {
			r.savedRooms[i].DeletedAt.Valid = true
			return nil
		}
	}
	return nil
}

func (r *recordingRouterRepository) SaveRoomRuntime(store.RoomRuntimeModel) error {
	return nil
}

func (r *recordingRouterRepository) GetRoomRuntime(string) (store.RoomRuntimeModel, error) {
	return store.RoomRuntimeModel{}, nil
}

func (r *recordingRouterRepository) DeleteRoomRuntime(string) error {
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

func (r *recordingRouterRepository) SaveSession(store.SessionModel) error {
	return nil
}

func (r *recordingRouterRepository) ListSessions() ([]store.SessionModel, error) {
	return nil, nil
}

func (r *recordingRouterRepository) SaveRoundOpening(store.RoundOpeningModel) error { return nil }
func (r *recordingRouterRepository) GetRoundOpening(string, int) (store.RoundOpeningModel, error) {
	return store.RoundOpeningModel{}, nil
}
func (r *recordingRouterRepository) AppendRoundAction(store.RoundActionLogModel) error { return nil }
func (r *recordingRouterRepository) ListRoundActions(string, int) ([]store.RoundActionLogModel, error) {
	return nil, nil
}
func (r *recordingRouterRepository) MaxRoundActionSeq(string, int) (int, error) { return 0, nil }
