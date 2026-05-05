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
}
