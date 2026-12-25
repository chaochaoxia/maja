package ws

import (
	"fmt"
	"maja/internal/domain"
	"maja/internal/runtime"
	"sync"
	"time"
)

// tableSnapshotState 表示用于重放与广播牌桌快照的原始运行态缓存。
type tableSnapshotState struct {
	// Room 表示生成牌桌快照所需的房间基础信息。
	Room *domain.Room
	// Round 表示生成牌桌快照所需的当前小局状态。
	Round *domain.RoundState
	// Scores 表示当前整场累计总分的座位映射。
	Scores map[int]int
	// Timeout 表示生成牌桌快照所需的超时展示信息。
	Timeout runtime.TimeoutSnapshot
}

// Hub 表示 WebSocket 广播中心，并按房间维护订阅关系。
type Hub struct {
	// mu 用于保护广播中心内部状态的并发访问。
	mu sync.Mutex
	// events 表示全局缓存的广播事件序列，用于新连接回放最近快照。
	events []Event
	// clientsByRoom 表示按房间代码分桶维护的订阅客户端集合。
	clientsByRoom map[string]map[*Client]struct{}
	// clientRooms 表示每个客户端当前订阅的房间代码。
	clientRooms map[*Client]string
	// latestTableStates 表示按房间缓存最近一次可重建的牌桌运行态。
	latestTableStates map[string]tableSnapshotState
	// latestSummaries 表示按房间缓存最近一次整场汇总（续局后自动清空）。
	latestSummaries map[string]MatchSummarySnapshot
	// latestContinueVotes 表示按房间缓存最近一次续局投票状态（续局成功后自动清空）。
	latestContinueVotes map[string]*domain.ContinueVote
}

// NewHub 创建新的广播中心实例。
func NewHub() *Hub {
	return &Hub{
		clientsByRoom:       map[string]map[*Client]struct{}{},
		clientRooms:         map[*Client]string{},
		latestTableStates:   map[string]tableSnapshotState{},
		latestSummaries:     map[string]MatchSummarySnapshot{},
		latestContinueVotes: map[string]*domain.ContinueVote{},
	}
}

// ConnectionStats 返回当前在线 WebSocket 客户端数和活跃订阅房间数。
func (h *Hub) ConnectionStats() (int, int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.clientRooms), len(h.clientsByRoom)
}

// Subscribe 注册客户端订阅到指定房间；若同房间同 playerID 已有旧连接，则主动顶号关闭旧连接。
func (h *Hub) Subscribe(roomCode string, client *Client) {
	if client == nil {
		return
	}

	var evicted []*Client
	h.mu.Lock()
	if previousRoomCode, ok := h.clientRooms[client]; ok {
		h.unsubscribeLocked(previousRoomCode, client)
	}
	if _, ok := h.clientsByRoom[roomCode]; !ok {
		h.clientsByRoom[roomCode] = map[*Client]struct{}{}
	}
	if client.playerID != "" {
		for existing := range h.clientsByRoom[roomCode] {
			if existing != client && existing.playerID == client.playerID {
				h.unsubscribeLocked(roomCode, existing)
				evicted = append(evicted, existing)
			}
		}
		if _, ok := h.clientsByRoom[roomCode]; !ok {
			h.clientsByRoom[roomCode] = map[*Client]struct{}{}
		}
	}
	h.clientsByRoom[roomCode][client] = struct{}{}
	h.clientRooms[client] = roomCode
	h.mu.Unlock()

	for _, old := range evicted {
		old.CloseSuperseded()
	}
}

// HasPlayerInRoom 检查指定房间内是否仍有该 playerID 的活跃 WebSocket 连接。
func (h *Hub) HasPlayerInRoom(roomCode string, playerID string) bool {
	if playerID == "" {
		return false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for existing := range h.clientsByRoom[roomCode] {
		if existing.playerID == playerID {
			return true
		}
	}
	return false
}

// Unsubscribe 取消客户端当前房间订阅。
func (h *Hub) Unsubscribe(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	roomCode, ok := h.clientRooms[client]
	if !ok {
		return
	}
	h.unsubscribeLocked(roomCode, client)
}

// unsubscribeLocked 在已持有互斥锁时移除客户端订阅关系。
func (h *Hub) unsubscribeLocked(roomCode string, client *Client) {
	delete(h.clientRooms, client)
	clients, ok := h.clientsByRoom[roomCode]
	if !ok {
		return
	}
	delete(clients, client)
	if len(clients) == 0 {
		delete(h.clientsByRoom, roomCode)
	}
}

// PublishRoomSnapshot 发布最新房间快照事件。
func (h *Hub) PublishRoomSnapshot(room *domain.Room) {
	h.publish(room.RoomCode, Event{Type: EventRoomSnapshot, Data: room})
}

// PublishMatchStarted 发布房间开局事件。
func (h *Hub) PublishMatchStarted(room *domain.Room) {
	h.publish(room.RoomCode, Event{Type: EventMatchStarted, Data: room})
}

// PublishMatchSummary 发布整场结束后的汇总事件。
func (h *Hub) PublishMatchSummary(roomCode string, summary domain.MatchSummary) {
	payload := MatchSummarySnapshot{
		RoomCode: roomCode,
		Summary:  summary,
	}
	h.mu.Lock()
	delete(h.latestTableStates, roomCode)
	delete(h.latestContinueVotes, roomCode)
	h.latestSummaries[roomCode] = payload
	h.mu.Unlock()
	h.publish(roomCode, Event{Type: EventMatchSummary, Data: payload})
}

// PublishContinueVote 发布整场结束后的续局全员确认投票状态。
func (h *Hub) PublishContinueVote(roomCode string, vote *domain.ContinueVote) {
	if vote == nil {
		return
	}
	copied := cloneContinueVote(vote)
	h.mu.Lock()
	if copied.Status == domain.ContinueVoteApproved {
		delete(h.latestContinueVotes, roomCode)
	} else {
		h.latestContinueVotes[roomCode] = copied
	}
	h.mu.Unlock()
	h.publish(roomCode, Event{Type: EventContinueVote, Data: copied})
}

// PublishTableSnapshot 发布当前牌桌快照事件，并保持旧签名用于测试与最小缓存回放。
func (h *Hub) PublishTableSnapshot(roomCode string, totalRounds int, round *domain.RoundState) {
	h.PublishTableSnapshotWithTimeout(roomCode, totalRounds, round, runtime.TimeoutSnapshot{})
}

// PublishTableSnapshotWithTimeout 发布包含超时展示信息的牌桌快照事件，并保持旧签名用于测试与最小缓存回放。
func (h *Hub) PublishTableSnapshotWithTimeout(roomCode string, totalRounds int, round *domain.RoundState, timeout runtime.TimeoutSnapshot) {
	if round == nil {
		return
	}
	h.mu.Lock()
	h.latestTableStates[roomCode] = tableSnapshotState{
		Room:    &domain.Room{RoomCode: roomCode, TotalRounds: totalRounds},
		Round:   cloneRound(round),
		Scores:  map[int]int{},
		Timeout: timeout,
	}
	h.events = append(h.events, Event{Type: EventTableSnapshot, Data: TableSnapshot{
		RoomCode:       roomCode,
		RoundIndex:     round.RoundIndex,
		TotalRounds:    totalRounds,
		RemainingTiles: round.RemainingTileCount,
		Phase:          round.Phase,
		DeadlineAt:     formatTimeoutDeadline(timeout.DeadlineAt),
		TimeoutSeconds: timeout.TimeoutSeconds,
		TimeoutAction:  TimeoutAction(timeout.TimeoutAction),
	}})
	h.mu.Unlock()
}

// PublishTableSnapshotForRoom 发布当前牌桌快照事件，并按连接玩家视角实时广播完整 payload。
func (h *Hub) PublishTableSnapshotForRoom(room *domain.Room, round *domain.RoundState, scores map[int]int) {
	h.PublishTableSnapshotWithTimeoutForRoom(room, round, scores, runtime.TimeoutSnapshot{})
}

// PublishTableSnapshotWithTimeoutForRoom 发布包含超时展示信息的牌桌快照事件，并按连接玩家视角实时广播完整 payload。
func (h *Hub) PublishTableSnapshotWithTimeoutForRoom(room *domain.Room, round *domain.RoundState, scores map[int]int, timeout runtime.TimeoutSnapshot) {
	if room == nil || round == nil {
		return
	}
	state := tableSnapshotState{
		Room:    cloneRoom(room),
		Round:   cloneRound(round),
		Scores:  cloneIntMap(scores),
		Timeout: timeout,
	}

	h.mu.Lock()
	h.latestTableStates[room.RoomCode] = state
	delete(h.latestSummaries, room.RoomCode)
	delete(h.latestContinueVotes, room.RoomCode)
	roomClients := h.clientsByRoom[room.RoomCode]
	clients := make([]*Client, 0, len(roomClients))
	for client := range roomClients {
		clients = append(clients, client)
	}
	h.events = append(h.events, Event{Type: EventTableSnapshot, Data: TableSnapshot{
		RoomCode:       room.RoomCode,
		RoundIndex:     round.RoundIndex,
		TotalRounds:    room.TotalRounds,
		RemainingTiles: round.RemainingTileCount,
		Phase:          round.Phase,
		DeadlineAt:     formatTimeoutDeadline(timeout.DeadlineAt),
		TimeoutSeconds: timeout.TimeoutSeconds,
		TimeoutAction:  TimeoutAction(timeout.TimeoutAction),
	}})
	h.mu.Unlock()

	for _, client := range clients {
		snapshot, ok := BuildTableSnapshotWithScores(state.Room, state.Round, client.playerID, state.Scores, state.Timeout)
		if !ok {
			continue
		}
		_ = client.Send(Event{Type: EventTableSnapshot, Data: snapshot})
	}
}

// PublishRoomDismissed 通知房间内的连接该房间已解散，并清掉缓存的牌桌快照。
func (h *Hub) PublishRoomDismissed(roomCode string) {
	h.mu.Lock()
	delete(h.latestTableStates, roomCode)
	delete(h.latestSummaries, roomCode)
	delete(h.latestContinueVotes, roomCode)
	h.mu.Unlock()
	h.publish(roomCode, Event{Type: EventRoomDismissed, Data: map[string]string{"roomCode": roomCode}})
}

// PublishChat 向房间内所有在线玩家实时广播一条牌桌文字聊天消息（不写入快照重放缓存）。
func (h *Hub) PublishChat(roomCode string, msg TableChatMessage) {
	h.mu.Lock()
	roomClients := h.clientsByRoom[roomCode]
	clients := make([]*Client, 0, len(roomClients))
	for client := range roomClients {
		clients = append(clients, client)
	}
	h.mu.Unlock()

	event := Event{Type: EventTableChat, Data: msg}
	for _, client := range clients {
		_ = client.Send(event)
	}
}

// PublishTableProp 向房间内所有在线玩家广播一次牌桌互动道具飞行事件。
func (h *Hub) PublishTableProp(roomCode string, prop TablePropEvent) {
	h.mu.Lock()
	roomClients := h.clientsByRoom[roomCode]
	clients := make([]*Client, 0, len(roomClients))
	for client := range roomClients {
		clients = append(clients, client)
	}
	h.mu.Unlock()

	event := Event{Type: EventTableProp, Data: prop}
	for _, client := range clients {
		_ = client.Send(event)
	}
}

// PublishTableEffect 向房间内所有在线玩家实时广播一次碰/杠/点炮/自摸特效（不写入重连快照缓存）。
func (h *Hub) PublishTableEffect(roomCode string, effect domain.TableEffect) {
	h.mu.Lock()
	roomClients := h.clientsByRoom[roomCode]
	clients := make([]*Client, 0, len(roomClients))
	for client := range roomClients {
		clients = append(clients, client)
	}
	h.mu.Unlock()

	event := Event{Type: EventTableEffect, Data: effect}
	for _, client := range clients {
		_ = client.Send(event)
	}
}

// PublishBotChat 实现 service.botSocialBroadcaster，广播单人模式人机发送的方言快捷语。
func (h *Hub) PublishBotChat(roomCode string, seatIndex int, nickname string, _ string, text string) {
	h.PublishChat(roomCode, TableChatMessage{
		ID:        fmt.Sprintf("botchat-%d-%d", seatIndex, time.Now().UnixNano()),
		RoomCode:  roomCode,
		SeatIndex: seatIndex,
		Nickname:  nickname,
		Text:      text,
		Quick:     true,
		SentAt:    time.Now().UTC().Format(time.RFC3339),
	})
}

// PublishBotProp 实现 service.botSocialBroadcaster，广播单人模式人机扔出的互动道具。
func (h *Hub) PublishBotProp(roomCode string, fromSeat int, fromName string, toSeat int, toName string, prop string) {
	h.PublishTableProp(roomCode, TablePropEvent{
		ID:         fmt.Sprintf("botprop-%d-%d", fromSeat, time.Now().UnixNano()),
		RoomCode:   roomCode,
		FromSeat:   fromSeat,
		FromName:   fromName,
		TargetSeat: toSeat,
		TargetName: toName,
		Prop:       prop,
		SentAt:     time.Now().UTC().Format(time.RFC3339),
	})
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

// LatestTableState 返回指定房间最近一次牌桌快照对应的原始运行态缓存。
func (h *Hub) LatestTableState(roomCode string) (tableSnapshotState, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	state, ok := h.latestTableStates[roomCode]
	if !ok {
		return tableSnapshotState{}, false
	}
	return tableSnapshotState{
		Room:    cloneRoom(state.Room),
		Round:   cloneRound(state.Round),
		Scores:  cloneIntMap(state.Scores),
		Timeout: state.Timeout,
	}, true
}

// LatestMatchSummary 返回指定房间最近一次整场汇总事件（续局重新开打后返回 false）。
func (h *Hub) LatestMatchSummary(roomCode string) (Event, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if payload, ok := h.latestSummaries[roomCode]; ok {
		return Event{Type: EventMatchSummary, Data: payload}, true
	}
	return Event{}, false
}

// LatestContinueVote 返回指定房间最近一次续局投票事件。
func (h *Hub) LatestContinueVote(roomCode string) (Event, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	vote, ok := h.latestContinueVotes[roomCode]
	if !ok || vote == nil {
		return Event{}, false
	}
	return Event{Type: EventContinueVote, Data: cloneContinueVote(vote)}, true
}

// publish 向指定房间的订阅客户端广播事件，并保留全局事件缓存。
func (h *Hub) publish(roomCode string, event Event) {
	h.mu.Lock()
	roomClients := h.clientsByRoom[roomCode]
	clients := make([]*Client, 0, len(roomClients))
	for client := range roomClients {
		clients = append(clients, client)
	}
	h.events = append(h.events, event)
	h.mu.Unlock()

	for _, client := range clients {
		_ = client.Send(event)
	}
}

// cloneRoom 复制房间快照，避免后续原对象继续变更影响回放缓存。
func cloneRoom(room *domain.Room) *domain.Room {
	if room == nil {
		return nil
	}
	copied := *room
	return &copied
}

// cloneRound 复制当前小局状态，避免后续原对象继续变更影响回放缓存。
func cloneRound(round *domain.RoundState) *domain.RoundState {
	if round == nil {
		return nil
	}
	copied := *round
	copied.ActiveSeatIndices = append([]int(nil), round.ActiveSeatIndices...)
	copied.Wall = append([]domain.Tile(nil), round.Wall...)
	for i := range round.Hands {
		copied.Hands[i].ConcealedTiles = append([]domain.Tile(nil), round.Hands[i].ConcealedTiles...)
		copied.Hands[i].DiscardedTiles = append([]domain.Tile(nil), round.Hands[i].DiscardedTiles...)
		copied.Hands[i].Melds = cloneMelds(round.Hands[i].Melds)
	}
	copied.PendingGangScoreDeltas = cloneIntMap(round.PendingGangScoreDeltas)
	copied.PendingFollowDealerScoreDeltas = cloneIntMap(round.PendingFollowDealerScoreDeltas)
	if round.ReactionWindow != nil {
		window := *round.ReactionWindow
		window.CandidateActionsBySeat = cloneActionMap(round.ReactionWindow.CandidateActionsBySeat)
		window.ResponsesBySeat = cloneResponseMap(round.ReactionWindow.ResponsesBySeat)
		copied.ReactionWindow = &window
	}
	if round.Result != nil {
		result := *round.Result
		result.WinnerSeats = append([]int(nil), round.Result.WinnerSeats...)
		result.ScoreDeltas = cloneIntMap(round.Result.ScoreDeltas)
		result.HuScoreDeltas = cloneIntMap(round.Result.HuScoreDeltas)
		result.GangScoreDeltas = cloneIntMap(round.Result.GangScoreDeltas)
		result.FollowDealerScoreDeltas = cloneIntMap(round.Result.FollowDealerScoreDeltas)
		copied.Result = &result
	}
	return &copied
}

func cloneMelds(melds [][]domain.Tile) [][]domain.Tile {
	copied := make([][]domain.Tile, 0, len(melds))
	for _, meld := range melds {
		copied = append(copied, append([]domain.Tile(nil), meld...))
	}
	return copied
}

func cloneIntMap(source map[int]int) map[int]int {
	if len(source) == 0 {
		return map[int]int{}
	}
	copied := make(map[int]int, len(source))
	for key, value := range source {
		copied[key] = value
	}
	return copied
}

func cloneActionMap(source map[int][]domain.ActionType) map[int][]domain.ActionType {
	if len(source) == 0 {
		return map[int][]domain.ActionType{}
	}
	copied := make(map[int][]domain.ActionType, len(source))
	for seatIndex, actions := range source {
		copied[seatIndex] = append([]domain.ActionType(nil), actions...)
	}
	return copied
}

func cloneResponseMap(source map[int]domain.ActionType) map[int]domain.ActionType {
	if len(source) == 0 {
		return map[int]domain.ActionType{}
	}
	copied := make(map[int]domain.ActionType, len(source))
	for seatIndex, action := range source {
		copied[seatIndex] = action
	}
	return copied
}

func cloneContinueVote(vote *domain.ContinueVote) *domain.ContinueVote {
	if vote == nil {
		return nil
	}
	copied := *vote
	copied.RequiredSeats = append([]int(nil), vote.RequiredSeats...)
	copied.Decisions = make(map[int]string, len(vote.Decisions))
	for seatIndex, decision := range vote.Decisions {
		copied.Decisions[seatIndex] = decision
	}
	return &copied
}
