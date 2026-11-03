package store

import (
	"fmt"
	"os"
	"testing"
	"time"
)

func TestRoomModelTableFieldsExist(t *testing.T) {
	model := RoomModel{}
	if model.RoomCode != "" {
		t.Fatalf("expected zero-value room code, got %s", model.RoomCode)
	}
	if !model.CreatedAt.IsZero() {
		t.Fatalf("expected zero-value CreatedAt, got %v", model.CreatedAt)
	}
	if !model.UpdatedAt.IsZero() {
		t.Fatalf("expected zero-value UpdatedAt, got %v", model.UpdatedAt)
	}
	if model.DeletedAt.Valid {
		t.Fatalf("expected zero-value DeletedAt, got %+v", model.DeletedAt)
	}
}

func TestQuoteDatabaseName(t *testing.T) {
	quoted, err := quoteDatabaseName("maja")
	if err != nil || quoted != "`maja`" {
		t.Fatalf("expected quoted maja, got %s %v", quoted, err)
	}
	if _, err := quoteDatabaseName("maja;drop"); err == nil {
		t.Fatal("expected unsafe database name to be rejected")
	}
}

func TestOpenMySQLAutoMigratesAndSavesRoom(t *testing.T) {
	dsn := os.Getenv("MAJA_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("MAJA_TEST_MYSQL_DSN is not set")
	}

	repo, err := OpenMySQL(dsn)
	if err != nil {
		t.Fatalf("unexpected open mysql error: %v", err)
	}

	roomCode := fmt.Sprintf("it_room_%d", time.Now().UnixNano())
	err = repo.SaveRoom(RoomModel{
		RoomCode:    roomCode,
		TotalRounds: 8,
		Status:      "waiting",
	})
	if err != nil {
		t.Fatalf("unexpected save room error: %v", err)
	}

	rooms, err := repo.ListRooms()
	if err != nil {
		t.Fatalf("unexpected list rooms error: %v", err)
	}
	found := false
	for _, model := range rooms {
		if model.RoomCode != roomCode {
			continue
		}
		found = true
		if model.CreatedAt.IsZero() {
			t.Fatal("expected CreatedAt to be set")
		}
		if model.UpdatedAt.IsZero() {
			t.Fatal("expected UpdatedAt to be set")
		}
		break
	}
	if !found {
		t.Fatalf("expected room %s in list results", roomCode)
	}

	if err := repo.DeleteRoom(roomCode); err != nil {
		t.Fatalf("unexpected delete room error: %v", err)
	}
	rooms, err = repo.ListRooms()
	if err != nil {
		t.Fatalf("unexpected second list rooms error: %v", err)
	}
	for _, model := range rooms {
		if model.RoomCode == roomCode {
			t.Fatalf("expected soft-deleted room %s to be filtered from default list", roomCode)
		}
	}

	err = repo.SaveRoom(RoomModel{
		RoomCode:    roomCode,
		TotalRounds: 8,
		Status:      "waiting",
	})
	if err == nil {
		t.Fatalf("expected soft-deleted room code %s to remain unavailable for reuse", roomCode)
	}
}

func TestOpenMySQLAutoMigratesAndSavesRoomRuntime(t *testing.T) {
	dsn := os.Getenv("MAJA_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("MAJA_TEST_MYSQL_DSN is not set")
	}

	repo, err := OpenMySQL(dsn)
	if err != nil {
		t.Fatalf("unexpected open mysql error: %v", err)
	}

	deadline := time.Now().UTC().Add(30 * time.Second).Truncate(time.Second)
	roomCode := fmt.Sprintf("it_runtime_%d", time.Now().UnixNano())
	err = repo.SaveRoomRuntime(RoomRuntimeModel{
		RoomCode:          roomCode,
		RoundJSON:         []byte(`{"roundIndex":1}`),
		TimeoutDeadlineAt: &deadline,
		TimeoutSeconds:    15,
		TimeoutAction:     "auto_discard",
		TimeoutVersion:    1,
	})
	if err != nil {
		t.Fatalf("unexpected save room runtime error: %v", err)
	}

	runtimeModel, err := repo.GetRoomRuntime(roomCode)
	if err != nil {
		t.Fatalf("unexpected get room runtime error: %v", err)
	}
	if runtimeModel.CreatedAt.IsZero() {
		t.Fatal("expected runtime CreatedAt to be set")
	}
	if runtimeModel.UpdatedAt.IsZero() {
		t.Fatal("expected runtime UpdatedAt to be set")
	}
	if runtimeModel.TimeoutDeadlineAt == nil || !runtimeModel.TimeoutDeadlineAt.Equal(deadline) {
		t.Fatalf("expected timeout deadline %v, got %v", deadline, runtimeModel.TimeoutDeadlineAt)
	}
	if runtimeModel.TimeoutSeconds != 15 {
		t.Fatalf("expected timeout seconds 15, got %d", runtimeModel.TimeoutSeconds)
	}
	if runtimeModel.TimeoutAction != "auto_discard" {
		t.Fatalf("expected timeout action auto_discard, got %s", runtimeModel.TimeoutAction)
	}

	if err := repo.DeleteRoomRuntime(roomCode); err != nil {
		t.Fatalf("unexpected delete room runtime error: %v", err)
	}
	if _, err := repo.GetRoomRuntime(roomCode); err == nil {
		t.Fatalf("expected soft-deleted runtime %s to be filtered from default get", roomCode)
	}

	err = repo.SaveRoomRuntime(RoomRuntimeModel{
		RoomCode:       roomCode,
		RoundJSON:      []byte(`{"roundIndex":2}`),
		TimeoutSeconds: 10,
		TimeoutAction:  "auto_pass",
		TimeoutVersion: 2,
	})
	if err == nil {
		t.Fatalf("expected soft-deleted runtime room code %s to remain unavailable for reuse", roomCode)
	}
}

func TestOpenMySQLAutoMigratesAndSavesSession(t *testing.T) {
	dsn := os.Getenv("MAJA_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("MAJA_TEST_MYSQL_DSN is not set")
	}

	repo, err := OpenMySQL(dsn)
	if err != nil {
		t.Fatalf("unexpected open mysql error: %v", err)
	}

	token := fmt.Sprintf("it_token_%d", time.Now().UnixNano())
	err = repo.SaveSession(SessionModel{
		Token:    token,
		PlayerID: "p_001",
	})
	if err != nil {
		t.Fatalf("unexpected save session error: %v", err)
	}

	sessions, err := repo.ListSessions()
	if err != nil {
		t.Fatalf("unexpected list sessions error: %v", err)
	}
	var created SessionModel
	found := false
	for _, model := range sessions {
		if model.Token != token {
			continue
		}
		created = model
		found = true
		break
	}
	if !found {
		t.Fatalf("expected session %s in list results", token)
	}
	if created.CreatedAt.IsZero() {
		t.Fatal("expected session CreatedAt to be set")
	}
	if created.UpdatedAt.IsZero() {
		t.Fatal("expected session UpdatedAt to be set")
	}
	if created.PlayerID != "p_001" {
		t.Fatalf("expected player id p_001, got %s", created.PlayerID)
	}

	err = repo.SaveSession(SessionModel{
		Token:    token,
		PlayerID: "p_002",
	})
	if err != nil {
		t.Fatalf("unexpected update session error: %v", err)
	}

	sessions, err = repo.ListSessions()
	if err != nil {
		t.Fatalf("unexpected second list sessions error: %v", err)
	}
	matchCount := 0
	for _, model := range sessions {
		if model.Token != token {
			continue
		}
		matchCount++
		if model.PlayerID != "p_002" {
			t.Fatalf("expected updated player id p_002, got %s", model.PlayerID)
		}
		if model.CreatedAt.IsZero() {
			t.Fatal("expected updated session CreatedAt to stay set")
		}
		if model.UpdatedAt.IsZero() {
			t.Fatal("expected updated session UpdatedAt to stay set")
		}
		if model.ID != created.ID {
			t.Fatalf("expected session update to reuse id %d, got %d", created.ID, model.ID)
		}
	}
	if matchCount != 1 {
		t.Fatalf("expected exactly 1 session record for token %s, got %d", token, matchCount)
	}
}
