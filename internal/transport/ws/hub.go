package ws

import (
    "maja/internal/domain"
    "sync"
)

// Hub 表示单房间广播中心的占位骨架。
type Hub struct {
    mu      sync.Mutex
    events  []Event
    clients map[*Client]struct{}
}

// NewHub 创建新的广播中心实例。
func NewHub() *Hub {
    return &Hub{clients: map[*Client]struct{}{}}
}

// Subscribe 注册一个新的订阅客户端。
func (h *Hub) Subscribe(client *Client) {
    h.mu.Lock()
    defer h.mu.Unlock()
    h.clients[client] = struct{}{}
}

// PublishRoomSnapshot 发布最新房间快照事件。
func (h *Hub) PublishRoomSnapshot(room *domain.Room) {
    h.publish(Event{Type: EventRoomSnapshot, Data: room})
}

// PublishMatchStarted 发布房间开局事件。
func (h *Hub) PublishMatchStarted(room *domain.Room) {
    h.publish(Event{Type: EventMatchStarted, Data: room})
}

// PublishTableSnapshot 发布当前牌桌快照事件。
func (h *Hub) PublishTableSnapshot(roomCode string, totalRounds int, round *domain.RoundState) {
    h.publish(Event{Type: EventTableSnapshot, Data: TableSnapshot{
        RoomCode:       roomCode,
        RoundIndex:     round.RoundIndex,
        TotalRounds:    totalRounds,
        RemainingTiles: round.RemainingTileCount,
        Phase:          round.Phase,
    }})
}

// SnapshotEvents 返回当前已缓存的事件快照。
func (h *Hub) SnapshotEvents() []Event {
    h.mu.Lock()
    defer h.mu.Unlock()

    copied := make([]Event, len(h.events))
    copy(copied, h.events)
    return copied
}

// LatestTableSnapshot 返回指定房间最近一次牌桌快照事件。
func (h *Hub) LatestTableSnapshot(roomCode string) (Event, bool) {
    h.mu.Lock()
    defer h.mu.Unlock()

    for i := len(h.events) - 1; i >= 0; i-- {
        event := h.events[i]
        if event.Type != EventTableSnapshot {
            continue
        }
        snapshot, ok := event.Data.(TableSnapshot)
        if !ok || snapshot.RoomCode != roomCode {
            continue
        }
        return event, true
    }
    return Event{}, false
}

func (h *Hub) publish(event Event) {
    h.mu.Lock()
    clients := make([]*Client, 0, len(h.clients))
    for client := range h.clients {
        clients = append(clients, client)
    }
    h.events = append(h.events, event)
    h.mu.Unlock()

    for _, client := range clients {
        _ = client.Send(event)
    }
}
