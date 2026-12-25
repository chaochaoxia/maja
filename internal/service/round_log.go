package service

import (
	"encoding/json"
	"fmt"
	"maja/internal/domain"
	"maja/internal/store"
	"sort"
	"strconv"
	"time"
)

const (
	actionSourcePlayer  = "player"
	actionSourceTimeout = "timeout"
	actionSourceSystem  = "system"
	actionDraw          = "draw"
	actionSettle        = "settle"
)

type roundActionInput struct {
	SeatIndex        int
	Source           string
	Action           string
	Tile             string
	ReactionWindowID string
	Accepted         bool
	RejectReason     string
	Detail           string
}

// RoundLog 表示一小局的开局快照和按顺序排列的操作日志。
type RoundLog struct {
	RoomCode   string             `json:"roomCode"`
	RoundIndex int                `json:"roundIndex"`
	Opening    json.RawMessage    `json:"opening"`
	Seats      json.RawMessage    `json:"seats"`
	Actions    []RoundActionEntry `json:"actions"`
}

// RoundActionEntry 表示回放时可直接读取的一条操作。
type RoundActionEntry struct {
	Seq              int       `json:"seq"`
	CreatedAt        time.Time `json:"createdAt"`
	SeatIndex        int       `json:"seatIndex"`
	PlayerID         string    `json:"playerId,omitempty"`
	Nickname         string    `json:"nickname,omitempty"`
	Source           string    `json:"source"`
	Action           string    `json:"action"`
	Tile             string    `json:"tile,omitempty"`
	ReactionWindowID string    `json:"reactionWindowId,omitempty"`
	Accepted         bool      `json:"accepted"`
	RejectReason     string    `json:"rejectReason,omitempty"`
	Detail           string    `json:"detail,omitempty"`
}

func (s *RoomService) saveRoundOpening(room *domain.Room, round *domain.RoundState) error {
	if room == nil || round == nil {
		return nil
	}
	snapshot, err := json.Marshal(round)
	if err != nil {
		return err
	}
	seats, err := json.Marshal(openingSeats(room))
	if err != nil {
		return err
	}
	return s.storeRoundOpening(store.RoundOpeningModel{
		RoomCode:     room.RoomCode,
		RoundIndex:   round.RoundIndex,
		SnapshotJSON: snapshot,
		SeatsJSON:    seats,
		CreatedAt:    time.Now(),
	})
}

func (s *RoomService) recordTimeoutActions(room *domain.Room, before *domain.RoundState, _ *domain.RoundState) error {
	if room == nil || before == nil {
		return nil
	}
	switch before.Phase {
	case domain.RoundPhaseActing:
		seatIndex := before.CurrentTurnSeatIndex
		tile := ""
		if seatIndex >= 0 && seatIndex < len(before.Hands) && len(before.Hands[seatIndex].ConcealedTiles) > 0 {
			tile = string(before.Hands[seatIndex].ConcealedTiles[0])
		}
		return s.appendRoundAction(room, before.RoundIndex, roundActionInput{
			SeatIndex: seatIndex,
			Source:    actionSourceTimeout,
			Action:    string(domain.ActionDiscard),
			Tile:      tile,
			Accepted:  true,
		})
	case domain.RoundPhaseResponding:
		if before.ReactionWindow == nil {
			return nil
		}
		seats := make([]int, 0, len(before.ReactionWindow.CandidateActionsBySeat))
		for seatIndex := range before.ReactionWindow.CandidateActionsBySeat {
			if _, ok := before.ReactionWindow.ResponsesBySeat[seatIndex]; ok {
				continue
			}
			seats = append(seats, seatIndex)
		}
		sort.Ints(seats)
		for _, seatIndex := range seats {
			if err := s.appendRoundAction(room, before.RoundIndex, roundActionInput{
				SeatIndex:        seatIndex,
				Source:           actionSourceTimeout,
				Action:           string(domain.ActionPass),
				Tile:             string(before.ReactionWindow.Tile),
				ReactionWindowID: before.ReactionWindow.WindowID,
				Accepted:         true,
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *RoomService) recordSystemFollowUps(room *domain.Room, before *domain.RoundState, after *domain.RoundState) error {
	if room == nil || before == nil || after == nil {
		return nil
	}
	// 小局已经结算时（after.Result != nil），牌墙减少的是翻码/扎鸟码牌，不是玩家摸牌。
	if after.Result == nil && len(before.Wall) > len(after.Wall) {
		seatIndex := after.CurrentTurnSeatIndex
		for index, hand := range after.Hands {
			if hand.LatestDraw != "" && hand.LatestDraw == after.LatestDraw {
				seatIndex = index
				break
			}
		}
		for i := len(before.Wall) - 1; i >= len(after.Wall); i-- {
			if err := s.appendRoundAction(room, after.RoundIndex, roundActionInput{
				SeatIndex: seatIndex,
				Source:    actionSourceSystem,
				Action:    actionDraw,
				Tile:      string(before.Wall[i]),
				Accepted:  true,
			}); err != nil {
				return err
			}
		}
	}
	if before.Result == nil && after.Result != nil {
		seatIndex := -1
		if len(after.Result.WinnerSeats) == 1 {
			seatIndex = after.Result.WinnerSeats[0]
		}
		if err := s.appendRoundAction(room, after.RoundIndex, roundActionInput{
			SeatIndex: seatIndex,
			Source:    actionSourceSystem,
			Action:    actionSettle,
			Tile:      string(after.Result.BonusTile),
			Accepted:  true,
			Detail:    after.Result.WinType,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *RoomService) appendRoundAction(room *domain.Room, roundIndex int, input roundActionInput) error {
	if room == nil || roundIndex <= 0 {
		return nil
	}
	playerID, nickname := "", ""
	if input.SeatIndex >= 0 && input.SeatIndex < len(room.Seats) {
		playerID = room.Seats[input.SeatIndex].PlayerID
		nickname = room.Seats[input.SeatIndex].Nickname
	}
	seq, err := s.nextActionSeq(room.RoomCode, roundIndex)
	if err != nil {
		return err
	}
	return s.storeRoundAction(store.RoundActionLogModel{
		RoomCode:         room.RoomCode,
		RoundIndex:       roundIndex,
		Seq:              seq,
		SeatIndex:        input.SeatIndex,
		PlayerID:         playerID,
		Nickname:         nickname,
		Source:           input.Source,
		Action:           input.Action,
		Tile:             input.Tile,
		ReactionWindowID: input.ReactionWindowID,
		Accepted:         input.Accepted,
		RejectReason:     input.RejectReason,
		Detail:           input.Detail,
		CreatedAt:        time.Now(),
	})
}

// GetRoundLog 按房间和小局读取开局快照与操作日志。
func (s *RoomService) GetRoundLog(roomCode string, roundIndex int) (RoundLog, error) {
	opening, err := s.loadRoundOpening(roomCode, roundIndex)
	if err != nil {
		return RoundLog{}, fmt.Errorf("round log not found")
	}
	actions, err := s.loadRoundActions(roomCode, roundIndex)
	if err != nil {
		return RoundLog{}, err
	}
	entries := make([]RoundActionEntry, 0, len(actions))
	for _, action := range actions {
		entries = append(entries, RoundActionEntry{
			Seq:              action.Seq,
			CreatedAt:        action.CreatedAt,
			SeatIndex:        action.SeatIndex,
			PlayerID:         action.PlayerID,
			Nickname:         action.Nickname,
			Source:           action.Source,
			Action:           action.Action,
			Tile:             action.Tile,
			ReactionWindowID: action.ReactionWindowID,
			Accepted:         action.Accepted,
			RejectReason:     action.RejectReason,
			Detail:           action.Detail,
		})
	}
	return RoundLog{
		RoomCode:   roomCode,
		RoundIndex: roundIndex,
		Opening:    json.RawMessage(opening.SnapshotJSON),
		Seats:      json.RawMessage(opening.SeatsJSON),
		Actions:    entries,
	}, nil
}

func (s *RoomService) nextActionSeq(roomCode string, roundIndex int) (int, error) {
	s.logMu.Lock()
	defer s.logMu.Unlock()
	if s.actionSeq == nil {
		s.actionSeq = map[string]int{}
	}
	key := roomCode + "#" + strconv.Itoa(roundIndex)
	if _, ok := s.actionSeq[key]; !ok && s.repo != nil {
		maxSeq, err := s.repo.MaxRoundActionSeq(roomCode, roundIndex)
		if err != nil {
			return 0, err
		}
		s.actionSeq[key] = maxSeq
	}
	s.actionSeq[key]++
	return s.actionSeq[key], nil
}

func (s *RoomService) storeRoundOpening(model store.RoundOpeningModel) error {
	if s.isSoloRoom(model.RoomCode) {
		return nil
	}
	if s.repo != nil {
		return s.repo.SaveRoundOpening(model)
	}
	s.logMu.Lock()
	defer s.logMu.Unlock()
	if s.openings == nil {
		s.openings = map[string]store.RoundOpeningModel{}
	}
	key := model.RoomCode + "#" + strconv.Itoa(model.RoundIndex)
	if _, ok := s.openings[key]; ok {
		return nil
	}
	s.openings[key] = model
	return nil
}

func (s *RoomService) storeRoundAction(model store.RoundActionLogModel) error {
	if s.isSoloRoom(model.RoomCode) {
		return nil
	}
	if s.repo != nil {
		return s.repo.AppendRoundAction(model)
	}
	s.logMu.Lock()
	defer s.logMu.Unlock()
	if s.memoryActions == nil {
		s.memoryActions = map[string][]store.RoundActionLogModel{}
	}
	key := model.RoomCode + "#" + strconv.Itoa(model.RoundIndex)
	s.memoryActions[key] = append(s.memoryActions[key], model)
	return nil
}

func (s *RoomService) loadRoundOpening(roomCode string, roundIndex int) (store.RoundOpeningModel, error) {
	if s.repo != nil {
		return s.repo.GetRoundOpening(roomCode, roundIndex)
	}
	s.logMu.Lock()
	defer s.logMu.Unlock()
	model, ok := s.openings[roomCode+"#"+strconv.Itoa(roundIndex)]
	if !ok {
		return store.RoundOpeningModel{}, fmt.Errorf("round log not found")
	}
	return model, nil
}

func (s *RoomService) loadRoundActions(roomCode string, roundIndex int) ([]store.RoundActionLogModel, error) {
	if s.repo != nil {
		return s.repo.ListRoundActions(roomCode, roundIndex)
	}
	s.logMu.Lock()
	defer s.logMu.Unlock()
	actions := s.memoryActions[roomCode+"#"+strconv.Itoa(roundIndex)]
	copied := append([]store.RoundActionLogModel(nil), actions...)
	return copied, nil
}

func openingSeats(room *domain.Room) []domain.Seat {
	seats := make([]domain.Seat, 0, len(room.Seats))
	for _, seat := range room.Seats {
		if seat.PlayerID == "" {
			continue
		}
		// 避免把大体积自定义 Base64 头像重复写入每一小局的开局快照；回放时按 userId 动态回填。
		if domain.IsCustomAvatarDataURL(seat.Avatar) {
			seat.Avatar = ""
		}
		seats = append(seats, seat)
	}
	return seats
}

func reactionTile(round *domain.RoundState, input PlayerActionInput) domain.Tile {
	if input.Tile != "" {
		return input.Tile
	}
	if round != nil && round.ReactionWindow != nil {
		return round.ReactionWindow.Tile
	}
	return ""
}

func cloneRoundState(round *domain.RoundState) *domain.RoundState {
	if round == nil {
		return nil
	}
	payload, err := json.Marshal(round)
	if err != nil {
		return nil
	}
	var copied domain.RoundState
	if err := json.Unmarshal(payload, &copied); err != nil {
		return nil
	}
	return &copied
}
