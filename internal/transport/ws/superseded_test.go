package ws

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"maja/internal/service"
)

func TestHandlerSupersedesOldConnectionForSamePlayerWithoutMarkingOffline(t *testing.T) {
	gin.SetMode(gin.TestMode)
	sessions := service.NewSessionService(nil)
	hub := NewHub()
	roomService := service.NewRoomService(sessions, nil, hub)
	roomService.SetRoomCodeGenerator(func() string { return "778899" })

	room, playerID, token, err := roomService.CreateRoom("阿强", 4)
	if err != nil {
		t.Fatalf("create room: %v", err)
	}

	handler := NewHandler(roomService, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)
	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/" + room.RoomCode + "?token=" + token

	conn1, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial conn1: %v", err)
	}
	defer conn1.Close()

	// Drain initial snapshot on conn1
	var initEvt Event
	if err := conn1.ReadJSON(&initEvt); err != nil {
		t.Fatalf("read initial snapshot on conn1: %v", err)
	}

	// Second connection with same player token must supersede conn1 with close code 4009
	conn2, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial conn2: %v", err)
	}
	defer conn2.Close()

	if err := conn2.ReadJSON(&initEvt); err != nil {
		t.Fatalf("read initial snapshot on conn2: %v", err)
	}

	_ = conn1.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, _, readErr := conn1.ReadMessage()
	if !websocket.IsCloseError(readErr, CloseCodeSuperseded) {
		t.Fatalf("expected close code %d on superseded conn1, got %v", CloseCodeSuperseded, readErr)
	}

	// Give conn1 defer cleanup a brief moment and verify seat stays online
	time.Sleep(40 * time.Millisecond)
	updated, err := roomService.GetRoom(room.RoomCode)
	if err != nil {
		t.Fatalf("get room: %v", err)
	}
	for _, seat := range updated.Seats {
		if seat.PlayerID == playerID && !seat.Online {
			t.Fatalf("expected seat %s to remain online after old connection was superseded", playerID)
		}
	}
	if !hub.HasPlayerInRoom(room.RoomCode, playerID) {
		t.Fatalf("expected hub to still track active conn2 for player %s", playerID)
	}
}
