package ws

import (
	"encoding/json"
	"maja/internal/domain"
	"maja/internal/service"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

func TestHandlerBroadcastsPlayerChatToRoom(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	token1 := sessions.Issue("p_001")
	token2 := sessions.Issue("p_002")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusPlaying}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}
	room.Seats[1] = domain.Seat{SeatIndex: 1, PlayerID: "p_002", Nickname: "林叔", Online: true}

	handler := NewHandler(&stubRoomQuery{room: room}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	dial := func(token string) *websocket.Conn {
		wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + token
		conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
		if err != nil {
			t.Fatalf("dial error: %v", err)
		}
		var initial Event
		if err := conn.ReadJSON(&initial); err != nil {
			t.Fatalf("read initial snapshot error: %v", err)
		}
		return conn
	}

	conn1 := dial(token1)
	defer conn1.Close()
	conn2 := dial(token2)
	defer conn2.Close()

	// Empty message should be ignored and not broadcast
	if err := conn1.WriteJSON(Event{Type: EventPlayerChat, Data: PlayerChat{Text: "   "}}); err != nil {
		t.Fatalf("write empty chat error: %v", err)
	}
	if err := conn1.WriteJSON(Event{Type: EventPlayerChat, Data: PlayerChat{Text: "碰走我的亮牌了！", Quick: true}}); err != nil {
		t.Fatalf("write chat error: %v", err)
	}

	for _, conn := range []*websocket.Conn{conn1, conn2} {
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		var ev Event
		if err := conn.ReadJSON(&ev); err != nil {
			t.Fatalf("read chat event error: %v", err)
		}
		if ev.Type != EventTableChat {
			t.Fatalf("expected %s, got %s", EventTableChat, ev.Type)
		}
		raw, _ := json.Marshal(ev.Data)
		var msg TableChatMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			t.Fatalf("unmarshal chat error: %v", err)
		}
		if msg.Nickname != "阿杰" || msg.SeatIndex != 0 {
			t.Fatalf("unexpected sender: %+v", msg)
		}
		if msg.Text != "碰走我的亮牌了！" || !msg.Quick {
			t.Fatalf("unexpected chat content: %+v", msg)
		}
	}
}

func TestHandlerTruncatesOverlongChatText(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)

	sessions := service.NewSessionService()
	token := sessions.Issue("p_001")
	hub := NewHub()
	room := &domain.Room{RoomCode: "824613", OwnerPlayerID: "p_001", Status: domain.RoomStatusPlaying}
	room.Seats[0] = domain.Seat{SeatIndex: 0, PlayerID: "p_001", Nickname: "阿杰", Online: true, Owner: true}

	handler := NewHandler(&stubRoomQuery{room: room}, sessions, hub)
	router := gin.New()
	router.GET("/ws/rooms/:roomCode", handler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/824613?token=" + token
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial error: %v", err)
	}
	defer conn.Close()

	var initial Event
	if err := conn.ReadJSON(&initial); err != nil {
		t.Fatalf("read initial error: %v", err)
	}

	longText := strings.Repeat("碰", 80)
	if err := conn.WriteJSON(Event{Type: EventPlayerChat, Data: PlayerChat{Text: longText}}); err != nil {
		t.Fatalf("write long chat error: %v", err)
	}

	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	var ev Event
	if err := conn.ReadJSON(&ev); err != nil {
		t.Fatalf("read chat event error: %v", err)
	}
	raw, _ := json.Marshal(ev.Data)
	var msg TableChatMessage
	_ = json.Unmarshal(raw, &msg)
	if len([]rune(msg.Text)) != maxChatRunes {
		t.Fatalf("expected truncated length %d, got %d", maxChatRunes, len([]rune(msg.Text)))
	}
}
