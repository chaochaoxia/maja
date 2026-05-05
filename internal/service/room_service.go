package service

import (
    "fmt"
    "maja/internal/domain"
    "maja/internal/engine"
    "maja/internal/runtime"
    "maja/internal/store"
)

// roomBroadcaster 约束房间服务依赖的最小广播能力。
type roomBroadcaster interface {
    PublishRoomSnapshot(room *domain.Room)
    PublishMatchStarted(room *domain.Room)
    PublishTableSnapshot(roomCode string, totalRounds int, round *domain.RoundState)
}

// noopRoomBroadcaster 表示默认不发消息的房间广播器。
type noopRoomBroadcaster struct{}

// PublishRoomSnapshot 在未接通 WS 前保持空实现。
func (noopRoomBroadcaster) PublishRoomSnapshot(_ *domain.Room) {}

// PublishMatchStarted 在未接通 WS 前保持空实现。
func (noopRoomBroadcaster) PublishMatchStarted(_ *domain.Room) {}

// PublishTableSnapshot 在未接通 WS 前保持空实现。
func (noopRoomBroadcaster) PublishTableSnapshot(_ string, _ int, _ *domain.RoundState) {}

// RoomService 负责房间创建、入房和基础房间状态维护。
type RoomService struct {
    sessions    *SessionService
    runtimes    *runtime.Registry
    engine      *engine.Engine
    repo        store.Repository
    broadcaster roomBroadcaster
    rooms       map[string]*domain.Room
    nextRoom    int
    nextPlayer  int
}

// NewRoomService 创建新的房间服务实例。
func NewRoomService(sessions *SessionService, repo store.Repository, broadcaster roomBroadcaster) *RoomService {
    if broadcaster == nil {
        broadcaster = noopRoomBroadcaster{}
    }

    return &RoomService{
        sessions:    sessions,
        runtimes:    runtime.NewRegistry(),
        engine:      engine.New(),
        repo:        repo,
        broadcaster: broadcaster,
        rooms:       map[string]*domain.Room{},
        nextRoom:    824613,
        nextPlayer:  1,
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
