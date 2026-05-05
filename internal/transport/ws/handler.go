package ws

import (
    "encoding/json"
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/gorilla/websocket"
    "maja/internal/domain"
    "maja/internal/engine"
    "maja/internal/service"
)

// roomQuery 约束 WebSocket 连接入口依赖的最小查房能力。
type roomQuery interface {
    GetRoom(roomCode string) (*domain.Room, error)
    GetCurrentRound(roomCode string) (*domain.RoundState, error)
}

// Handler 表示 WebSocket 连接入口的占位骨架。
type Handler struct {
    rooms    roomQuery
    sessions *service.SessionService
    hub      *Hub
    games    *service.GameService
    engine   *engine.Engine
    upgrader websocket.Upgrader
}

// actionRejectError 表示可直接映射到协议拒绝事件的错误。
type actionRejectError struct {
    Reason  string
    Message string
}

func (e actionRejectError) Error() string {
    return e.Reason
}

// NewHandler 创建新的 WebSocket 连接处理器。
func NewHandler(rooms roomQuery, sessions *service.SessionService, hub *Hub) *Handler {
    return &Handler{
        rooms:    rooms,
        sessions: sessions,
        hub:      hub,
        games:    service.NewGameService(nil, nil),
        engine:   engine.New(),
        upgrader: websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }},
    }
}

// Handle 处理单个房间的 WebSocket 连接并立即发送房间快照。
func (h *Handler) Handle(c *gin.Context) {
    token := c.Query("token")
    if token == "" {
        c.Status(http.StatusUnauthorized)
        return
    }
    playerID, ok := h.sessions.RestorePlayerID(token)
    if !ok {
        c.Status(http.StatusUnauthorized)
        return
    }

    room, err := h.rooms.GetRoom(c.Param("roomCode"))
    if err != nil {
        c.Status(http.StatusNotFound)
        return
    }

    conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
    if err != nil {
        return
    }

    client := NewClient(conn)
    h.hub.Subscribe(client)
    if err := client.Send(Event{Type: EventRoomSnapshot, Data: room}); err != nil {
        _ = conn.Close()
        return
    }
    if snapshot, ok := h.hub.LatestTableSnapshot(room.RoomCode); ok {
        if err := client.Send(snapshot); err != nil {
            _ = conn.Close()
            return
        }
    }

    go h.handleIncoming(room.RoomCode, playerID, client)
}

func (h *Handler) handleIncoming(roomCode string, playerID string, client *Client) {
    for {
        var event Event
        if err := client.Read(&event); err != nil {
            _ = client.conn.Close()
            return
        }
        if event.Type != EventPlayerAction {
            continue
        }
        if err := h.handlePlayerAction(roomCode, playerID, client, event.Data); err != nil {
            rejected := ActionRejected{
                Reason:  "illegal_action",
                Message: "当前动作不合法",
            }
            if reject, ok := err.(actionRejectError); ok {
                rejected.Reason = reject.Reason
                rejected.Message = reject.Message
            }
            _ = client.Send(Event{Type: EventActionRejected, Data: rejected})
        }
    }
}

func (h *Handler) handlePlayerAction(roomCode string, playerID string, client *Client, data any) error {
    payload, err := json.Marshal(data)
    if err != nil {
        return err
    }

    var action PlayerAction
    if err := json.Unmarshal(payload, &action); err != nil {
        return err
    }

    round, err := h.rooms.GetCurrentRound(roomCode)
    if err != nil {
        return mapActionError(err)
    }

    seatIndex := -1
    room, err := h.rooms.GetRoom(roomCode)
    if err != nil {
        return err
    }
    for _, seat := range room.Seats {
        if seat.PlayerID == playerID {
            seatIndex = seat.SeatIndex
            break
        }
    }
    if seatIndex == -1 {
        return actionRejectError{Reason: "illegal_action", Message: "当前动作不合法"}
    }

    switch action.Action {
    case string(domain.ActionPong):
        if round.Phase != domain.RoundPhaseResponding {
            return actionRejectError{Reason: "invalid_phase", Message: "当前不在响应阶段"}
        }
        if err := h.games.ValidateReactionWindow(round, action.ReactionWindowID); err != nil {
            return mapActionError(err)
        }
        return nil
    case string(domain.ActionDiscard):
        if action.Tile == "" {
            return actionRejectError{Reason: "illegal_action", Message: "当前动作不合法"}
        }
        if round.Phase != domain.RoundPhaseActing {
            return actionRejectError{Reason: "invalid_phase", Message: "当前不在出牌阶段"}
        }
        if err := h.engine.ApplyDiscard(round, seatIndex, domain.Tile(action.Tile)); err != nil {
            return mapActionError(err)
        }
        h.hub.PublishTableSnapshot(room.RoomCode, room.TotalRounds, round)
        return nil
    default:
        return actionRejectError{Reason: "illegal_action", Message: "当前动作不合法"}
    }
}

// mapActionError 将内部错误映射为对外协议拒绝原因。
func mapActionError(err error) error {
    if err == nil {
        return nil
    }
    switch err.Error() {
    case "room not playing":
        return actionRejectError{Reason: "room_not_playing", Message: "房间尚未开局"}
    case "stale action":
        return actionRejectError{Reason: "stale_action", Message: "当前操作已失效"}
    case "not your turn":
        return actionRejectError{Reason: "not_your_turn", Message: "当前还没轮到你出牌"}
    default:
        return err
    }
}
