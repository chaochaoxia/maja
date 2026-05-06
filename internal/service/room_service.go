package service

import (
	"encoding/json"
	"fmt"
	"maja/internal/domain"
	"maja/internal/engine"
	"maja/internal/runtime"
	"maja/internal/store"
	"sort"
)

// roomBroadcaster 约束房间服务依赖的最小广播能力。
type roomBroadcaster interface {
	PublishRoomSnapshot(room *domain.Room)
	PublishMatchStarted(room *domain.Room)
	PublishMatchSummary(roomCode string, summary domain.MatchSummary)
	PublishTableSnapshot(roomCode string, totalRounds int, round *domain.RoundState)
}

// noopRoomBroadcaster 表示默认不发消息的房间广播器。
type noopRoomBroadcaster struct{}

// PublishRoomSnapshot 在未接通 WS 前保持空实现。
func (noopRoomBroadcaster) PublishRoomSnapshot(_ *domain.Room) {}

// PublishMatchStarted 在未接通 WS 前保持空实现。
func (noopRoomBroadcaster) PublishMatchStarted(_ *domain.Room) {}

// PublishMatchSummary 在未接通 WS 前保持空实现。
func (noopRoomBroadcaster) PublishMatchSummary(_ string, _ domain.MatchSummary) {}

// PublishTableSnapshot 在未接通 WS 前保持空实现。
func (noopRoomBroadcaster) PublishTableSnapshot(_ string, _ int, _ *domain.RoundState) {}

// RoomService 负责房间创建、入房和基础房间状态维护。
type RoomService struct {
	// sessions 表示用于签发和恢复玩家身份的会话服务。
	sessions *SessionService
	// runtimes 表示按房间维护当前活跃小局运行时的注册表。
	runtimes *runtime.Registry
	// engine 表示负责推进小局状态流转的规则引擎。
	engine *engine.Engine
	// repo 表示用于持久化房间基础数据的仓储接口。
	repo store.Repository
	// broadcaster 表示对外发布房间与牌桌事件的广播器。
	broadcaster roomBroadcaster
	// rooms 表示当前进程内按房间编码索引的房间集合。
	rooms map[string]*domain.Room
	// roundResults 表示当前进程内按房间编码缓存的历史单局结果。
	roundResults map[string][]domain.RoundResult
	// summaries 表示当前进程内按房间编码缓存的整场汇总结果。
	summaries map[string]domain.MatchSummary
	// nextRoom 表示下一个待分配的房间编码种子。
	nextRoom int
	// nextPlayer 表示下一个待分配的玩家标识序号。
	nextPlayer int
}

// NewRoomService 创建新的房间服务实例。
func NewRoomService(sessions *SessionService, repo store.Repository, broadcaster roomBroadcaster) *RoomService {
	if broadcaster == nil {
		broadcaster = noopRoomBroadcaster{}
	}

	return &RoomService{
		sessions:     sessions,
		runtimes:     runtime.NewRegistry(),
		engine:       engine.New(),
		repo:         repo,
		broadcaster:  broadcaster,
		rooms:        map[string]*domain.Room{},
		roundResults: map[string][]domain.RoundResult{},
		summaries:    map[string]domain.MatchSummary{},
		nextRoom:     824613,
		nextPlayer:   1,
	}
}

// CreateRoom 创建房间、占用房主座位并返回身份与 token。
func (s *RoomService) CreateRoom(nickname string, totalRounds int) (*domain.Room, string, string, error) {
	playerID := fmt.Sprintf("p_%03d", s.nextPlayer)
	s.nextPlayer++

	roomCode := fmt.Sprintf("%06d", s.nextRoom)
	s.nextRoom++

	room := &domain.Room{
		RoomCode:      roomCode,
		OwnerPlayerID: playerID,
		TotalRounds:   totalRounds,
		Status:        domain.RoomStatusWaiting,
	}
	room.Seats[0] = domain.Seat{
		SeatIndex: 0,
		PlayerID:  playerID,
		Nickname:  nickname,
		Online:    true,
		Owner:     true,
	}

	s.rooms[roomCode] = room
	if err := s.saveRoom(room); err != nil {
		return nil, "", "", err
	}

	token := s.sessions.Issue(playerID)
	return room, playerID, token, nil
}

// JoinRoom 将玩家加入指定房间的下一个空座位，并返回身份与 token。
func (s *RoomService) JoinRoom(roomCode string, nickname string) (*domain.Room, string, string, error) {
	room, ok := s.rooms[roomCode]
	if !ok {
		return nil, "", "", fmt.Errorf("room not found")
	}

	seatIndex := -1
	for i, seat := range room.Seats {
		if seat.PlayerID == "" {
			seatIndex = i
			break
		}
	}
	if seatIndex == -1 {
		return nil, "", "", fmt.Errorf("room is full")
	}

	playerID := fmt.Sprintf("p_%03d", s.nextPlayer)
	s.nextPlayer++
	room.Seats[seatIndex] = domain.Seat{
		SeatIndex: seatIndex,
		PlayerID:  playerID,
		Nickname:  nickname,
		Online:    true,
	}

	token := s.sessions.Issue(playerID)
	return room, playerID, token, nil
}

// GetRoom 按房号读取房间当前基础信息。
func (s *RoomService) GetRoom(roomCode string) (*domain.Room, error) {
	room, ok := s.rooms[roomCode]
	if !ok {
		return nil, fmt.Errorf("room not found")
	}
	return room, nil
}

// GetCurrentRound 读取房间当前活跃牌局状态。
func (s *RoomService) GetCurrentRound(roomCode string) (*domain.RoundState, error) {
	room, ok := s.rooms[roomCode]
	if !ok {
		return nil, fmt.Errorf("room not found")
	}
	if room.Status != domain.RoomStatusPlaying {
		return nil, fmt.Errorf("room not playing")
	}

	round := s.runtimes.GetOrCreate(roomCode).SnapshotRound()
	if round == nil {
		return nil, fmt.Errorf("round not found")
	}
	return round, nil
}

// GetMatchSummary 读取房间整场结束后的汇总结果。
func (s *RoomService) GetMatchSummary(roomCode string) (domain.MatchSummary, error) {
	if _, ok := s.rooms[roomCode]; !ok {
		return domain.MatchSummary{}, fmt.Errorf("room not found")
	}
	if summary, ok := s.summaries[roomCode]; ok {
		return summary, nil
	}
	if s.repo == nil {
		return domain.MatchSummary{}, fmt.Errorf("match summary not found")
	}
	model, err := s.repo.GetMatchSummary(roomCode)
	if err != nil {
		return domain.MatchSummary{}, fmt.Errorf("match summary not found")
	}
	var summary domain.MatchSummary
	if err := json.Unmarshal(model.SummaryJSON, &summary); err != nil {
		return domain.MatchSummary{}, err
	}
	s.summaries[roomCode] = summary
	return summary, nil
}

// StartMatch 校验房主权限和满座条件，并切换房间为对局中状态。
func (s *RoomService) StartMatch(roomCode string, ownerPlayerID string) error {
	_, err := s.startMatch(roomCode, ownerPlayerID)
	return err
}

// StartMatchByToken 根据 token 恢复玩家身份并启动牌局。
func (s *RoomService) StartMatchByToken(roomCode string, token string) (*domain.RoundState, error) {
	playerID, ok := s.sessions.RestorePlayerID(token)
	if !ok {
		return nil, fmt.Errorf("invalid token")
	}
	return s.startMatch(roomCode, playerID)
}

// StartNextRoundByToken 根据 token 恢复玩家身份并显式开启下一小局。
func (s *RoomService) StartNextRoundByToken(roomCode string, token string) (*domain.RoundState, error) {
	playerID, ok := s.sessions.RestorePlayerID(token)
	if !ok {
		return nil, fmt.Errorf("invalid token")
	}
	return s.startNextRound(roomCode, playerID)
}

func (s *RoomService) startMatch(roomCode string, ownerPlayerID string) (*domain.RoundState, error) {
	room, ok := s.rooms[roomCode]
	if !ok {
		return nil, fmt.Errorf("room not found")
	}
	if room.OwnerPlayerID != ownerPlayerID {
		return nil, fmt.Errorf("only owner can start")
	}

	for _, seat := range room.Seats {
		if seat.PlayerID == "" {
			return nil, fmt.Errorf("room is not full")
		}
	}

	round := domain.NewRound(1, 0)
	if err := s.engine.StartRound(round); err != nil {
		return nil, err
	}

	room.Status = domain.RoomStatusPlaying
	room.CurrentRound = 1
	s.runtimes.GetOrCreate(roomCode).SetCurrentRound(round)
	if err := s.saveRoom(room); err != nil {
		return nil, err
	}
	s.broadcaster.PublishRoomSnapshot(room)
	s.broadcaster.PublishMatchStarted(room)
	s.broadcaster.PublishTableSnapshot(room.RoomCode, room.TotalRounds, round)
	return round, nil
}

func (s *RoomService) startNextRound(roomCode string, ownerPlayerID string) (*domain.RoundState, error) {
	room, ok := s.rooms[roomCode]
	if !ok {
		return nil, fmt.Errorf("room not found")
	}
	if room.OwnerPlayerID != ownerPlayerID {
		return nil, fmt.Errorf("only owner can start next round")
	}
	if room.Status != domain.RoomStatusPlaying {
		return nil, fmt.Errorf("room not playing")
	}

	currentRound := s.runtimes.GetOrCreate(roomCode).SnapshotRound()
	if currentRound == nil {
		return nil, fmt.Errorf("round not found")
	}
	if currentRound.Phase != domain.RoundPhaseSettling {
		return nil, fmt.Errorf("round is not settled")
	}
	if currentRound.Result == nil {
		return nil, fmt.Errorf("round result not found")
	}
	if err := s.saveRoundResult(roomCode, currentRound); err != nil {
		return nil, err
	}

	nextRoundIndex := room.CurrentRound + 1
	if nextRoundIndex > room.TotalRounds {
		summary, err := s.buildMatchSummary(room)
		if err != nil {
			return nil, err
		}
		if err := s.saveMatchSummary(roomCode, summary); err != nil {
			return nil, err
		}
		room.Status = domain.RoomStatusFinished
		if err := s.saveRoom(room); err != nil {
			return nil, err
		}
		s.broadcaster.PublishRoomSnapshot(room)
		s.broadcaster.PublishMatchSummary(room.RoomCode, summary)
		return nil, nil
	}

	dealerSeatIndex := currentRound.DealerSeatIndex
	if len(currentRound.Result.WinnerSeats) > 1 && currentRound.Result.WinType == "discard_hu" {
		dealerSeatIndex = currentRound.Result.SourceSeat
	} else if len(currentRound.Result.WinnerSeats) > 0 {
		dealerSeatIndex = currentRound.Result.WinnerSeats[0]
	}

	nextRound := domain.NewRound(nextRoundIndex, dealerSeatIndex)
	if err := s.engine.StartRound(nextRound); err != nil {
		return nil, err
	}

	room.CurrentRound = nextRoundIndex
	room.Status = domain.RoomStatusPlaying
	s.runtimes.GetOrCreate(roomCode).SetCurrentRound(nextRound)
	if err := s.saveRoom(room); err != nil {
		return nil, err
	}
	s.broadcaster.PublishRoomSnapshot(room)
	s.broadcaster.PublishTableSnapshot(room.RoomCode, room.TotalRounds, nextRound)
	return nextRound, nil
}

func (s *RoomService) saveRoom(room *domain.Room) error {
	if s.repo == nil {
		return nil
	}
	return s.repo.SaveRoom(store.RoomModel{
		RoomCode:    room.RoomCode,
		TotalRounds: room.TotalRounds,
		Status:      string(room.Status),
	})
}

// saveRoundResult 将当前已结算小局结果持久化保存。
func (s *RoomService) saveRoundResult(roomCode string, round *domain.RoundState) error {
	if round == nil || round.Result == nil {
		return nil
	}
	s.roundResults[roomCode] = append(s.roundResults[roomCode], *round.Result)
	if s.repo == nil {
		return nil
	}
	payload, err := json.Marshal(round.Result)
	if err != nil {
		return err
	}
	return s.repo.SaveRoundResult(store.RoundResultModel{
		RoomCode:   roomCode,
		RoundIndex: round.RoundIndex,
		ResultJSON: payload,
	})
}

// saveMatchSummary 将整场汇总结果持久化保存。
func (s *RoomService) saveMatchSummary(roomCode string, summary domain.MatchSummary) error {
	s.summaries[roomCode] = summary
	if s.repo == nil {
		return nil
	}
	payload, err := json.Marshal(summary)
	if err != nil {
		return err
	}
	return s.repo.SaveMatchSummary(store.MatchSummaryModel{
		RoomCode:    roomCode,
		SummaryJSON: payload,
	})
}

// buildMatchSummary 聚合同一房间所有已保存小局结果生成整场汇总。
func (s *RoomService) buildMatchSummary(room *domain.Room) (domain.MatchSummary, error) {
	results := make([]domain.RoundResult, 0)
	if s.repo != nil {
		models, err := s.repo.ListRoundResults(room.RoomCode)
		if err != nil {
			return domain.MatchSummary{}, err
		}
		for _, model := range models {
			var result domain.RoundResult
			if err := json.Unmarshal(model.ResultJSON, &result); err != nil {
				return domain.MatchSummary{}, err
			}
			results = append(results, result)
		}
		if len(results) == 0 {
			results = append(results, s.roundResults[room.RoomCode]...)
		}
	} else {
		results = append(results, s.roundResults[room.RoomCode]...)
	}

	rankings := make([]domain.PlayerRanking, 0, len(room.Seats))
	for seatIndex, seat := range room.Seats {
		ranking := domain.PlayerRanking{Nickname: seat.Nickname}
		for _, result := range results {
			ranking.Score += result.ScoreDeltas[seatIndex]
			ranking.HuCount += countSeat(result.WinnerSeats, seatIndex)
			if countSeat(result.WinnerSeats, seatIndex) > 0 {
				ranking.WinRounds++
			}
			if result.PaymentType == "zimo" && countSeat(result.WinnerSeats, seatIndex) > 0 {
				ranking.ZimoCount++
			}
			if result.AppliedMultiplier > 1 && countSeat(result.WinnerSeats, seatIndex) > 0 {
				ranking.BigHuCount++
			}
			if result.PaymentType == "qiang_bugang" && countSeat(result.WinnerSeats, seatIndex) > 0 {
				ranking.QiangGangWinCount++
			}
			ranking.HuScore += result.HuScoreDeltas[seatIndex]
			ranking.GangScore += result.GangScoreDeltas[seatIndex]
			ranking.FollowDealerScore += result.FollowDealerScoreDeltas[seatIndex]
			if seatIndex == result.SourceSeat && countSeat(result.WinnerSeats, seatIndex) == 0 && len(result.WinnerSeats) > 0 {
				ranking.DiscardLossCount++
			}
		}
		rankings = append(rankings, ranking)
	}

	sort.SliceStable(rankings, func(i, j int) bool {
		if rankings[i].Score == rankings[j].Score {
			return i < j
		}
		return rankings[i].Score > rankings[j].Score
	})
	for i := range rankings {
		rankings[i].Rank = i + 1
	}

	return domain.MatchSummary{Rankings: rankings}, nil
}

// countSeat 返回目标座位在给定座位列表中出现的次数。
func countSeat(seats []int, target int) int {
	count := 0
	for _, seat := range seats {
		if seat == target {
			count++
		}
	}
	return count
}
