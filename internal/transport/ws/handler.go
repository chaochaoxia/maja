package ws

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"maja/internal/domain"
	"maja/internal/engine"
	"maja/internal/runtime"
	"maja/internal/service"
)

// roomQuery 约束 WebSocket 连接入口依赖的最小查房能力。
type roomQuery interface {
	GetRoom(roomCode string) (*domain.Room, error)
	GetCurrentRound(roomCode string) (*domain.RoundState, error)
	GetRoundTimeout(roomCode string) runtime.TimeoutSnapshot
	GetMatchSummary(roomCode string) (domain.MatchSummary, error)
}

// Handler 表示 WebSocket 连接入口的占位骨架。
type Handler struct {
	// rooms 表示连接入口依赖的房间查询能力。
	rooms roomQuery
	// sessions 表示用于恢复玩家身份的会话服务。
	sessions *service.SessionService
	// hub 表示当前连接所属房间的广播中心。
	hub *Hub
	// games 表示用于校验玩家动作合法性的对局服务。
	games *service.GameService
	// roomService 表示用于串行提交玩家动作与刷新超时快照的房间服务。
	roomService *service.RoomService
	// engine 表示用于推进小局状态的规则引擎。
	engine *engine.Engine
	// upgrader 表示将 HTTP 请求升级为 WebSocket 连接的工具。
	upgrader websocket.Upgrader
}

// actionRejectError 表示可直接映射到协议拒绝事件的错误。
type actionRejectError struct {
	// Reason 表示对外协议使用的拒绝原因编码。
	Reason string
	// Message 表示返回给客户端展示的拒绝提示语。
	Message string
}

func (e actionRejectError) Error() string {
	return e.Reason
}

// NewHandler 创建新的 WebSocket 连接处理器。
func NewHandler(rooms roomQuery, sessions *service.SessionService, hub *Hub) *Handler {
	roomService, _ := rooms.(*service.RoomService)
	return &Handler{
		rooms:       rooms,
		sessions:    sessions,
		hub:         hub,
		games:       service.NewGameService(nil, nil),
		roomService: roomService,
		engine:      engine.New(),
		upgrader:    websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }},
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

	if h.roomService != nil {
		updatedRoom, _, err := h.roomService.MarkSeatOnline(room.RoomCode, playerID)
		if err != nil {
			_ = conn.Close()
			return
		}
		room = updatedRoom
	}

	client := NewClient(conn, playerID)
	if err := client.Send(Event{Type: EventRoomSnapshot, Data: room}); err != nil {
		_ = conn.Close()
		return
	}
	if room.Status == domain.RoomStatusPlaying {
		if snapshotState, ok := h.hub.LatestTableState(room.RoomCode); ok {
			snapshot, ok := BuildTableSnapshotWithScores(room, snapshotState.Round, playerID, snapshotState.Scores, snapshotState.Timeout)
			if ok {
				if err := client.Send(Event{Type: EventTableSnapshot, Data: snapshot}); err != nil {
					_ = conn.Close()
					return
				}
			}
		} else {
			round, err := h.rooms.GetCurrentRound(room.RoomCode)
			if err == nil {
				timeout := h.rooms.GetRoundTimeout(room.RoomCode)
				if snapshot, ok := BuildTableSnapshot(room, round, playerID, timeout); ok {
					if err := client.Send(Event{Type: EventTableSnapshot, Data: snapshot}); err != nil {
						_ = conn.Close()
						return
					}
				}
			}
		}
	}
	if room.Status == domain.RoomStatusFinished {
		if summary, ok := h.hub.LatestMatchSummary(room.RoomCode); ok {
			if err := client.Send(summary); err != nil {
				_ = conn.Close()
				return
			}
		} else {
			summary, err := h.rooms.GetMatchSummary(room.RoomCode)
			if err == nil {
				if err := client.Send(Event{Type: EventMatchSummary, Data: MatchSummarySnapshot{
					RoomCode: room.RoomCode,
					Summary:  summary,
				}}); err != nil {
					_ = conn.Close()
					return
				}
			}
		}
		if voteEvent, ok := h.hub.LatestContinueVote(room.RoomCode); ok {
			if err := client.Send(voteEvent); err != nil {
				_ = conn.Close()
				return
			}
		} else if h.roomService != nil {
			if vote := h.roomService.GetContinueVote(room.RoomCode); vote != nil {
				if err := client.Send(Event{Type: EventContinueVote, Data: vote}); err != nil {
					_ = conn.Close()
					return
				}
			}
		}
	}

	h.hub.Subscribe(room.RoomCode, client)
	go h.handleIncoming(room.RoomCode, playerID, client)
}

func (h *Handler) handleIncoming(roomCode string, playerID string, client *Client) {
	defer client.conn.Close()
	defer func() {
		h.hub.Unsubscribe(client)
		if h.roomService != nil && !h.hub.HasPlayerInRoom(roomCode, playerID) {
			_, _, _ = h.roomService.MarkSeatOffline(roomCode, playerID)
		}
	}()

	for {
		var event Event
		if err := client.Read(&event); err != nil {
			return
		}
		switch event.Type {
		case EventPlayerChat:
			_ = h.handlePlayerChat(roomCode, playerID, event.Data)
		case EventPlayerProp:
			_ = h.handlePlayerProp(roomCode, playerID, event.Data)
		case EventPlayerTrustee:
			_ = h.handlePlayerTrustee(roomCode, playerID, event.Data)
		case EventPlayerAction:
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
	if h.roomService != nil {
		// 玩家手动提交任何操作时自动退出托管状态，避免抢操作。
		_, _, _ = h.roomService.SetSeatTrustee(roomCode, playerID, false)
		_, _, err := h.roomService.ApplyPlayerAction(roomCode, playerID, service.PlayerActionInput{
			Action:           domain.ActionType(action.Action),
			Tile:             domain.Tile(action.Tile),
			ReactionWindowID: action.ReactionWindowID,
		})
		return mapActionError(err)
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
		if err := h.games.ValidateReactionCandidate(round, seatIndex, domain.ActionPong); err != nil {
			return mapActionError(err)
		}
		if err := h.engine.ApplyReaction(round, seatIndex, action.ReactionWindowID, domain.ActionPong); err != nil {
			return mapActionError(err)
		}
		if err := h.engine.ResolveReactionWindow(round); err != nil {
			return mapActionError(err)
		}
		h.hub.PublishTableSnapshotForRoom(room, round, map[int]int{})
		return nil
	case string(domain.ActionMingKong):
		if round.Phase != domain.RoundPhaseResponding {
			return actionRejectError{Reason: "invalid_phase", Message: "当前不在响应阶段"}
		}
		if err := h.games.ValidateReactionWindow(round, action.ReactionWindowID); err != nil {
			return mapActionError(err)
		}
		if err := h.games.ValidateReactionCandidate(round, seatIndex, domain.ActionMingKong); err != nil {
			return mapActionError(err)
		}
		if err := h.engine.ApplyReaction(round, seatIndex, action.ReactionWindowID, domain.ActionMingKong); err != nil {
			return mapActionError(err)
		}
		if err := h.engine.ResolveReactionWindow(round); err != nil {
			return mapActionError(err)
		}
		h.hub.PublishTableSnapshotForRoom(room, round, map[int]int{})
		return nil
	case string(domain.ActionPass):
		if round.Phase == domain.RoundPhaseActing && action.ReactionWindowID == "" {
			if round.CurrentTurnSeatIndex != seatIndex {
				return actionRejectError{Reason: "not_your_turn", Message: "当前未轮到你操作"}
			}
			round.ActingPromptPassed = true
			h.hub.PublishTableSnapshotForRoom(room, round, map[int]int{})
			return nil
		}
		if round.Phase != domain.RoundPhaseResponding {
			return actionRejectError{Reason: "invalid_phase", Message: "当前不在响应阶段"}
		}
		if err := h.games.ValidateReactionWindow(round, action.ReactionWindowID); err != nil {
			return mapActionError(err)
		}
		if err := h.games.ValidateReactionCandidate(round, seatIndex, domain.ActionPass); err != nil {
			return mapActionError(err)
		}
		if err := h.engine.ApplyReaction(round, seatIndex, action.ReactionWindowID, domain.ActionPass); err != nil {
			return mapActionError(err)
		}
		if err := h.engine.ResolveReactionWindow(round); err != nil {
			return mapActionError(err)
		}
		h.hub.PublishTableSnapshotForRoom(room, round, map[int]int{})
		return nil
	case string(domain.ActionHu):
		if round.Phase == domain.RoundPhaseActing {
			if err := h.engine.ApplySelfDrawHu(round, seatIndex); err != nil {
				return mapActionError(err)
			}
			h.hub.PublishTableSnapshotForRoom(room, round, map[int]int{})
			return nil
		}
		if round.Phase != domain.RoundPhaseResponding {
			return actionRejectError{Reason: "invalid_phase", Message: "当前不在响应阶段"}
		}
		if err := h.games.ValidateReactionWindow(round, action.ReactionWindowID); err != nil {
			return mapActionError(err)
		}
		if err := h.games.ValidateReactionCandidate(round, seatIndex, domain.ActionHu); err != nil {
			return mapActionError(err)
		}
		if err := h.engine.ApplyReaction(round, seatIndex, action.ReactionWindowID, domain.ActionHu); err != nil {
			return mapActionError(err)
		}
		if err := h.engine.ResolveReactionWindow(round); err != nil {
			return mapActionError(err)
		}
		h.hub.PublishTableSnapshotForRoom(room, round, map[int]int{})
		return nil
	case string(domain.ActionAnKong):
		if action.Tile == "" {
			return actionRejectError{Reason: "illegal_action", Message: "当前动作不合法"}
		}
		if round.Phase != domain.RoundPhaseActing {
			return actionRejectError{Reason: "invalid_phase", Message: "当前不在出牌阶段"}
		}
		if err := h.engine.ApplyAnKong(round, seatIndex, domain.Tile(action.Tile)); err != nil {
			return mapActionError(err)
		}
		h.hub.PublishTableSnapshotForRoom(room, round, map[int]int{})
		return nil
	case string(domain.ActionBuKong):
		if action.Tile == "" {
			return actionRejectError{Reason: "illegal_action", Message: "当前动作不合法"}
		}
		if round.Phase != domain.RoundPhaseActing {
			return actionRejectError{Reason: "invalid_phase", Message: "当前不在出牌阶段"}
		}
		if err := h.engine.ApplyBuKong(round, seatIndex, domain.Tile(action.Tile)); err != nil {
			return mapActionError(err)
		}
		h.hub.PublishTableSnapshotForRoom(room, round, map[int]int{})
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
		h.hub.PublishTableSnapshotForRoom(room, round, map[int]int{})
		return nil
	default:
		return actionRejectError{Reason: "illegal_action", Message: "当前动作不合法"}
	}
}

const maxChatRunes = 60

func (h *Handler) handlePlayerChat(roomCode string, playerID string, data any) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}
	var input PlayerChat
	if err := json.Unmarshal(payload, &input); err != nil {
		return err
	}
	text := strings.TrimSpace(input.Text)
	audioURL := strings.TrimSpace(input.AudioURL)
	if text == "" && audioURL == "" {
		return nil
	}
	if utf8.RuneCountInString(text) > maxChatRunes {
		runes := []rune(text)
		text = string(runes[:maxChatRunes])
	}

	room, err := h.rooms.GetRoom(roomCode)
	if err != nil {
		return err
	}
	seatIndex := -1
	nickname := ""
	userID := ""
	for _, seat := range room.Seats {
		if seat.PlayerID == playerID {
			seatIndex = seat.SeatIndex
			nickname = seat.Nickname
			userID = seat.UserID
			break
		}
	}
	if seatIndex == -1 {
		return nil
	}

	audioDurationMs := 0
	if audioURL != "" {
		// 游客（无登录 UserID）严禁发送短语音，且仅接受站内安全路径
		if userID == "" || !strings.HasPrefix(audioURL, "/api/voice/files/") {
			return nil
		}
		audioDurationMs = input.AudioDurationMs
		if audioDurationMs < 500 {
			audioDurationMs = 1000
		}
		if audioDurationMs > 12000 {
			audioDurationMs = 12000
		}
		if text == "" {
			sec := (audioDurationMs + 500) / 1000
			if sec < 1 {
				sec = 1
			}
			text = fmt.Sprintf("[语音 %d\"]", sec)
		}
	}

	now := time.Now().UTC()
	h.hub.PublishChat(roomCode, TableChatMessage{
		ID:              fmt.Sprintf("chat-%d-%d", seatIndex, now.UnixNano()),
		RoomCode:        roomCode,
		SeatIndex:       seatIndex,
		Nickname:        nickname,
		Text:            text,
		Quick:           input.Quick,
		AudioURL:        audioURL,
		AudioDurationMs: audioDurationMs,
		SentAt:          now.Format(time.RFC3339),
	})
	return nil
}

func (h *Handler) handlePlayerTrustee(roomCode string, playerID string, data any) error {
	if h.roomService == nil {
		return nil
	}
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}
	var req PlayerTrusteeRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		return err
	}
	_, _, err = h.roomService.SetSeatTrustee(roomCode, playerID, req.Enabled)
	return err
}

func isValidTableProp(prop string) bool {
	switch prop {
	case "flower", "cheers", "clock", "slipper":
		return true
	default:
		return false
	}
}

func (h *Handler) handlePlayerProp(roomCode string, playerID string, data any) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}
	var req PlayerPropRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		return err
	}
	if !isValidTableProp(req.Prop) {
		return nil
	}
	room, err := h.rooms.GetRoom(roomCode)
	if err != nil {
		return err
	}
	fromSeat := -1
	fromName := ""
	for _, seat := range room.Seats {
		if seat.PlayerID == playerID {
			fromSeat = seat.SeatIndex
			fromName = seat.Nickname
			break
		}
	}
	if fromSeat == -1 || req.TargetSeat < 0 || req.TargetSeat >= len(room.Seats) || req.TargetSeat == fromSeat {
		return nil
	}
	target := room.Seats[req.TargetSeat]
	if target.PlayerID == "" {
		return nil
	}
	now := time.Now().UTC()
	h.hub.PublishTableProp(roomCode, TablePropEvent{
		ID:         fmt.Sprintf("prop-%d-%d-%d", fromSeat, req.TargetSeat, now.UnixNano()),
		RoomCode:   roomCode,
		FromSeat:   fromSeat,
		FromName:   fromName,
		TargetSeat: req.TargetSeat,
		TargetName: target.Nickname,
		Prop:       req.Prop,
		SentAt:     now.Format(time.RFC3339),
	})
	return nil
}

func formatTimeoutDeadline(deadline time.Time) string {
	if deadline.IsZero() {
		return ""
	}
	return deadline.UTC().Format(time.RFC3339)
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
