package service

import (
	"fmt"
	"math/rand/v2"
	"maja/internal/domain"
	"maja/internal/engine"
	"time"
)

const defaultTrusteeDelay = 900 * time.Millisecond

func isAutomatedSeat(seat domain.Seat) bool {
	return seat.PlayerID != "" && (seat.Trustee || seat.IsBot)
}

// SetTrusteeDelay 覆盖托管自动出牌的延迟时长（主要用于测试）。
func (s *RoomService) SetTrusteeDelay(delay time.Duration) {
	s.trusteeMu.Lock()
	defer s.trusteeMu.Unlock()
	if delay <= 0 {
		s.trusteeDelay = defaultTrusteeDelay
		return
	}
	s.trusteeDelay = delay
}

func (s *RoomService) getTrusteeDelay() time.Duration {
	s.trusteeMu.Lock()
	defer s.trusteeMu.Unlock()
	if s.trusteeDelay <= 0 {
		return defaultTrusteeDelay
	}
	return s.trusteeDelay
}

func (s *RoomService) stopTrusteeTimer(roomCode string) {
	s.trusteeMu.Lock()
	defer s.trusteeMu.Unlock()
	if timer, ok := s.trusteeTimers[roomCode]; ok && timer != nil {
		timer.Stop()
		delete(s.trusteeTimers, roomCode)
	}
}

// SetSeatTrustee 开启或关闭指定玩家的智能托管状态，并立即同步牌桌快照与触发托管调度。
func (s *RoomService) SetSeatTrustee(roomCode string, playerID string, enabled bool) (*domain.Room, bool, error) {
	room, ok := s.rooms[roomCode]
	if !ok {
		return nil, false, fmt.Errorf("room not found")
	}
	seatIndex := -1
	for i := range room.Seats {
		if room.Seats[i].PlayerID == playerID {
			seatIndex = i
			break
		}
	}
	if seatIndex == -1 {
		return nil, false, fmt.Errorf("player not in room")
	}
	if room.Seats[seatIndex].Trustee == enabled {
		if enabled {
			s.ScheduleTrusteeIfNeeded(roomCode)
		}
		return room, false, nil
	}

	room.Seats[seatIndex].Trustee = enabled
	_ = s.saveRoom(room)
	s.broadcaster.PublishRoomSnapshot(room)

	if room.Status == domain.RoomStatusPlaying {
		runtimeState := s.runtimes.GetOrCreate(roomCode)
		if round := runtimeState.SnapshotRound(); round != nil {
			timeout := s.GetRoundTimeout(roomCode)
			s.broadcaster.PublishTableSnapshotWithTimeoutForRoom(room, round, s.buildLiveScores(roomCode), timeout)
		}
	}

	if enabled {
		s.ScheduleTrusteeIfNeeded(roomCode)
	} else {
		// 取消托管后重新检查是否仍有其他托管玩家需要行动，若无则清理旧定时器。
		s.ScheduleTrusteeIfNeeded(roomCode)
	}
	return room, true, nil
}

// ScheduleTrusteeIfNeeded 检查当前牌局是否轮到托管玩家出牌或响应，若需要则排队异步执行智能出牌。
func (s *RoomService) ScheduleTrusteeIfNeeded(roomCode string) {
	room, ok := s.rooms[roomCode]
	if !ok || room.Status != domain.RoomStatusPlaying || room.Paused {
		s.stopTrusteeTimer(roomCode)
		return
	}

	round := s.runtimes.GetOrCreate(roomCode).SnapshotRound()
	if round == nil || round.Result != nil {
		s.stopTrusteeTimer(roomCode)
		return
	}

	targetSeat, windowID, ok := findPendingTrusteeSeat(room, round)
	if !ok {
		s.stopTrusteeTimer(roomCode)
		return
	}

	expectedRoundIndex := round.RoundIndex
	expectedPhase := round.Phase
	delay := s.getTrusteeDelay()
	if targetSeat >= 0 && targetSeat < len(room.Seats) && room.Seats[targetSeat].IsBot && delay == defaultTrusteeDelay {
		// 人机模式使用 620ms–1280ms 拟人随机思考延迟（测试覆写 trusteeDelay 时保持确定性）
		delay = time.Duration(botDelayMinMs+rand.IntN(botDelayMaxMs-botDelayMinMs+1)) * time.Millisecond
	}

	s.trusteeMu.Lock()
	if prev, exists := s.trusteeTimers[roomCode]; exists && prev != nil {
		prev.Stop()
	}
	var timer *time.Timer
	timer = time.AfterFunc(delay, func() {
		s.trusteeMu.Lock()
		if s.trusteeTimers[roomCode] == timer {
			delete(s.trusteeTimers, roomCode)
		}
		s.trusteeMu.Unlock()
		s.executeTrusteeStep(roomCode, expectedRoundIndex, expectedPhase, targetSeat, windowID)
	})
	s.trusteeTimers[roomCode] = timer
	s.trusteeMu.Unlock()
}

func findPendingTrusteeSeat(room *domain.Room, round *domain.RoundState) (int, string, bool) {
	if room == nil || round == nil || round.Result != nil {
		return -1, "", false
	}
	switch round.Phase {
	case domain.RoundPhaseActing:
		seatIdx := round.CurrentTurnSeatIndex
		if seatIdx >= 0 && seatIdx < len(room.Seats) && isAutomatedSeat(room.Seats[seatIdx]) {
			return seatIdx, "", true
		}
	case domain.RoundPhaseResponding:
		rw := round.ReactionWindow
		if rw == nil || rw.Resolved {
			return -1, "", false
		}
		for _, seatIdx := range round.GetActiveSeatIndices() {
			if seatIdx < 0 || seatIdx >= len(room.Seats) {
				continue
			}
			seat := room.Seats[seatIdx]
			if !isAutomatedSeat(seat) {
				continue
			}
			candidates := rw.CandidateActionsBySeat[seatIdx]
			if len(candidates) == 0 {
				continue
			}
			if _, responded := rw.ResponsesBySeat[seatIdx]; responded {
				continue
			}
			return seatIdx, rw.WindowID, true
		}
	}
	return -1, "", false
}

func (s *RoomService) executeTrusteeStep(
	roomCode string,
	expectedRoundIndex int,
	expectedPhase domain.RoundPhase,
	seatIndex int,
	expectedWindowID string,
) {
	room, ok := s.rooms[roomCode]
	if !ok || room.Status != domain.RoomStatusPlaying {
		return
	}
	if seatIndex < 0 || seatIndex >= len(room.Seats) {
		return
	}
	seat := room.Seats[seatIndex]
	if !isAutomatedSeat(seat) {
		return
	}

	round := s.runtimes.GetOrCreate(roomCode).SnapshotRound()
	if round == nil || round.Result != nil || round.RoundIndex != expectedRoundIndex || round.Phase != expectedPhase {
		return
	}

	var input PlayerActionInput
	switch round.Phase {
	case domain.RoundPhaseActing:
		if round.CurrentTurnSeatIndex != seatIndex {
			return
		}
		var decision engine.TrusteeDecision
		if seat.IsBot {
			decision = engine.ChooseBotActingAction(round, seatIndex, room.BotDifficulty)
		} else {
			decision = engine.ChooseTrusteeActingAction(round, seatIndex)
		}
		if decision.Action == "" {
			return
		}
		input = PlayerActionInput{
			Action: decision.Action,
			Tile:   decision.Tile,
		}
	case domain.RoundPhaseResponding:
		rw := round.ReactionWindow
		if rw == nil || rw.Resolved || rw.WindowID != expectedWindowID {
			return
		}
		if _, responded := rw.ResponsesBySeat[seatIndex]; responded {
			return
		}
		candidates := rw.CandidateActionsBySeat[seatIndex]
		if len(candidates) == 0 {
			return
		}
		var action domain.ActionType
		if seat.IsBot {
			action = engine.ChooseBotReaction(round, seatIndex, candidates, room.BotDifficulty)
		} else {
			action = engine.ChooseTrusteeReaction(round, seatIndex, candidates)
		}
		input = PlayerActionInput{
			Action:           action,
			ReactionWindowID: rw.WindowID,
		}
	default:
		return
	}

	after, _, err := s.ApplyPlayerAction(roomCode, seat.PlayerID, input)
	if err == nil && seat.IsBot {
		s.maybeTriggerBotBanter(room, seatIndex, input.Action, after != nil && after.Phase == domain.RoundPhaseSettling)
	}
}
