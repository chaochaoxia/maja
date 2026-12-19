package service

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"maja/internal/domain"
	"maja/internal/engine"
	"maja/internal/runtime"
	"maja/internal/store"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// roomBroadcaster 约束房间服务依赖的最小广播能力。
type roomBroadcaster interface {
	PublishRoomSnapshot(room *domain.Room)
	PublishMatchStarted(room *domain.Room)
	PublishMatchSummary(roomCode string, summary domain.MatchSummary)
	PublishTableSnapshotForRoom(room *domain.Room, round *domain.RoundState, scores map[int]int)
	PublishTableSnapshotWithTimeoutForRoom(room *domain.Room, round *domain.RoundState, scores map[int]int, timeout runtime.TimeoutSnapshot)
	PublishRoomDismissed(roomCode string)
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
func (noopRoomBroadcaster) PublishTableSnapshotForRoom(_ *domain.Room, _ *domain.RoundState, _ map[int]int) {
}

// PublishTableSnapshotWithTimeout 在未接通 WS 前保持空实现。
func (noopRoomBroadcaster) PublishTableSnapshotWithTimeoutForRoom(_ *domain.Room, _ *domain.RoundState, _ map[int]int, _ runtime.TimeoutSnapshot) {
}

func (noopRoomBroadcaster) PublishRoomDismissed(_ string) {}

// RoomService 负责房间创建、入房和基础房间状态维护。
type RoomService struct {
	// sessions 表示用于签发和恢复玩家身份的会话服务。
	sessions *SessionService
	// auth 表示可选的注册登录与等级经验服务。
	auth *AuthService
	// runtimes 表示按房间维护当前活跃小局运行时的注册表。
	runtimes *runtime.Registry
	// engine 表示负责推进小局状态流转的规则引擎。
	engine *engine.Engine
	// games 表示负责校验玩家动作与响应窗口合法性的对局服务。
	games *GameService
	// repo 表示用于持久化房间基础数据的仓储接口。
	repo store.Repository
	// broadcaster 表示对外发布房间与牌桌事件的广播器。
	broadcaster roomBroadcaster
	// rooms 表示当前进程内按房间编码索引的房间集合。
	rooms map[string]*domain.Room
	// joinCodes 表示 6 位加入房号到内部房间编码的映射。
	joinCodes map[string]string
	// roundResults 表示当前进程内按房间编码缓存的历史单局结果。
	roundResults map[string][]domain.RoundResult
	// summaries 表示当前进程内按房间编码缓存的整场汇总结果。
	summaries map[string]domain.MatchSummary
	// roomCodeGenerator 表示当前服务使用的房号生成器。
	roomCodeGenerator roomCodeGenerator
	// nextPlayer 表示下一个待分配的玩家标识序号。
	nextPlayer int
	// logMu 保护操作日志序号和内存中的日志。
	logMu sync.Mutex
	// actionSeq 表示每个房间每个小局已经分配到的操作日志序号。
	actionSeq map[string]int
	// openings 表示未接数据库时按房间和小局保存的开局快照。
	openings map[string]store.RoundOpeningModel
	// memoryActions 表示未接数据库时按房间和小局保存的操作日志。
	memoryActions map[string][]store.RoundActionLogModel
}

const (
	// actingTimeoutSeconds 表示出牌阶段自动弃牌的固定超时时长。
	actingTimeoutSeconds = 30
	// respondingTimeoutSeconds 表示响应阶段自动 pass 的固定超时时长。
	respondingTimeoutSeconds = 10
	// roomOpenLimit 表示房间未关闭时允许保留的最长时间。
	roomOpenLimit = 24 * time.Hour
	// roomExpiryCheckInterval 表示检查超时房间的间隔。
	roomExpiryCheckInterval = 10 * time.Minute
)

// PlayerActionInput 表示服务层接收的一次玩家动作请求。
type PlayerActionInput struct {
	// Action 表示玩家本次提交的动作类型。
	Action domain.ActionType
	// Tile 表示动作携带的目标牌张编码。
	Tile domain.Tile
	// ReactionWindowID 表示响应动作对应的窗口标识。
	ReactionWindowID string
}

// NewRoomService 创建新的房间服务实例。
func NewRoomService(sessions *SessionService, repo store.Repository, broadcaster roomBroadcaster) *RoomService {
	if broadcaster == nil {
		broadcaster = noopRoomBroadcaster{}
	}

	return &RoomService{
		sessions:          sessions,
		runtimes:          runtime.NewRegistry(),
		engine:            engine.New(),
		games:             NewGameService(nil, nil),
		repo:              repo,
		broadcaster:       broadcaster,
		rooms:             map[string]*domain.Room{},
		joinCodes:         map[string]string{},
		roundResults:      map[string][]domain.RoundResult{},
		summaries:         map[string]domain.MatchSummary{},
		roomCodeGenerator: newSnowflakeRoomCodeGenerator(),
		nextPlayer:        1,
	}
}

// SetRoomCodeGenerator 使用指定生成函数覆盖默认房号生成策略。
func (s *RoomService) SetRoomCodeGenerator(next func() string) {
	if next == nil {
		s.roomCodeGenerator = newSnowflakeRoomCodeGenerator()
		return
	}
	s.roomCodeGenerator = roomCodeGeneratorFunc(next)
}

// SetAuthService 注入用户认证与等级成长服务。
func (s *RoomService) SetAuthService(auth *AuthService) {
	s.auth = auth
}

// CreateRoom 创建房间、占用房主座位并返回身份与 token。
func (s *RoomService) CreateRoom(nickname string, totalRounds int) (*domain.Room, string, string, error) {
	return s.createRoom(nil, nickname, totalRounds, false, "", domain.RuleSetClassic)
}

// CreateRoomWithAvatar 创建房间并指定或随机分配房主头像。
func (s *RoomService) CreateRoomWithAvatar(nickname string, totalRounds int, avatar string) (*domain.Room, string, string, error) {
	return s.createRoom(nil, nickname, totalRounds, false, avatar, domain.RuleSetClassic)
}

// CreateRoomWithOptions 创建房间并指定房主头像与玩法规则集。
func (s *RoomService) CreateRoomWithOptions(nickname string, totalRounds int, avatar string, ruleSet domain.RuleSet) (*domain.Room, string, string, error) {
	return s.createRoom(nil, nickname, totalRounds, false, avatar, ruleSet)
}

// CreateRoomForUser 为登录用户或游客创建房间；登录用户自动使用账号昵称、头像与等级。
func (s *RoomService) CreateRoomForUser(user *domain.User, nickname string, totalRounds int, avatar string, ruleSet domain.RuleSet) (*domain.Room, string, string, error) {
	return s.createRoom(user, nickname, totalRounds, false, avatar, ruleSet)
}

// CreateSoloMatch 创建单人房并立刻开局。
func (s *RoomService) CreateSoloMatch(nickname string, totalRounds int) (*domain.Room, string, string, error) {
	return s.CreateSoloMatchForUser(nil, nickname, totalRounds, "", domain.RuleSetClassic)
}

// CreateSoloMatchWithAvatar 创建单人房、指定或随机分配头像并立刻开局。
func (s *RoomService) CreateSoloMatchWithAvatar(nickname string, totalRounds int, avatar string) (*domain.Room, string, string, error) {
	return s.CreateSoloMatchForUser(nil, nickname, totalRounds, avatar, domain.RuleSetClassic)
}

// CreateSoloMatchWithOptions 创建单人房、指定头像与玩法规则集并立刻开局。
func (s *RoomService) CreateSoloMatchWithOptions(nickname string, totalRounds int, avatar string, ruleSet domain.RuleSet) (*domain.Room, string, string, error) {
	return s.CreateSoloMatchForUser(nil, nickname, totalRounds, avatar, ruleSet)
}

// CreateSoloMatchForUser 为登录用户或游客创建单人房并立刻开局。
func (s *RoomService) CreateSoloMatchForUser(user *domain.User, nickname string, totalRounds int, avatar string, ruleSet domain.RuleSet) (*domain.Room, string, string, error) {
	room, playerID, token, err := s.createRoom(user, nickname, totalRounds, true, avatar, ruleSet)
	if err != nil {
		return nil, "", "", err
	}
	if _, err := s.startMatch(room.RoomCode, playerID); err != nil {
		return nil, "", "", err
	}
	return s.rooms[room.RoomCode], playerID, token, nil
}

func (s *RoomService) createRoom(user *domain.User, nickname string, totalRounds int, solo bool, avatar string, ruleSet domain.RuleSet) (*domain.Room, string, string, error) {
	if !domain.IsValidRuleSet(ruleSet) {
		return nil, "", "", fmt.Errorf("invalid ruleSet")
	}
	room := &domain.Room{
		Solo:        solo,
		RuleSet:     domain.NormalizeRuleSet(ruleSet),
		TotalRounds: totalRounds,
		Status:      domain.RoomStatusWaiting,
		CreatedAt:   time.Now(),
	}
	for i := range room.Seats {
		room.Seats[i].SeatIndex = i
	}

	seatNickname := strings.TrimSpace(nickname)
	seatAvatar := avatar
	userID := ""
	level := 0
	title := ""
	if user != nil {
		seatNickname = user.Nickname
		seatAvatar = user.Avatar
		userID = user.UserID
		level = user.Level
		title = user.Title
	}
	resolvedAvatar, err := resolveRoomAvatar(seatAvatar)
	if err != nil {
		return nil, "", "", err
	}

	playerID := fmt.Sprintf("p_%03d", s.nextPlayer)
	s.nextPlayer++

	roomCode := s.nextRoomCode()
	joinCode, err := s.nextJoinCode()
	if err != nil {
		return nil, "", "", err
	}

	room.RoomCode = roomCode
	room.JoinCode = joinCode
	room.OwnerPlayerID = playerID
	room.Seats[0] = domain.Seat{
		SeatIndex: 0,
		PlayerID:  playerID,
		UserID:    userID,
		Nickname:  seatNickname,
		Avatar:    resolvedAvatar,
		Level:     level,
		Title:     title,
		Online:    true,
		Owner:     true,
	}

	s.rooms[roomCode] = room
	s.rememberJoinCode(room)
	token := s.sessions.Issue(playerID)
	if err := s.saveRoom(room); err != nil {
		return nil, "", "", err
	}
	return room, playerID, token, nil
}

// JoinRoom 将玩家加入指定房间的下一个空座位，并返回身份与 token。
func (s *RoomService) JoinRoom(roomCode string, nickname string) (*domain.Room, string, string, error) {
	return s.JoinRoomForUser(nil, roomCode, nickname, "")
}

// JoinRoomWithAvatar 将玩家加入指定房间，并校验或随机分配头像。
func (s *RoomService) JoinRoomWithAvatar(roomCode string, nickname string, avatar string) (*domain.Room, string, string, error) {
	return s.JoinRoomForUser(nil, roomCode, nickname, avatar)
}

// JoinRoomForUser 为登录用户或游客加入指定房间；登录用户自动带入账号昵称、头像与等级。
func (s *RoomService) JoinRoomForUser(user *domain.User, roomCode string, nickname string, avatar string) (*domain.Room, string, string, error) {
	room, ok := s.resolveRoom(roomCode)
	if !ok {
		return nil, "", "", fmt.Errorf("room not found")
	}
	if room.Status == domain.RoomStatusPlaying {
		return nil, "", "", fmt.Errorf("room already started")
	}
	if room.Status == domain.RoomStatusFinished {
		return nil, "", "", fmt.Errorf("room already finished")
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

	seatNickname := strings.TrimSpace(nickname)
	seatAvatar := avatar
	userID := ""
	level := 0
	title := ""
	if user != nil {
		seatNickname = user.Nickname
		seatAvatar = user.Avatar
		userID = user.UserID
		level = user.Level
		title = user.Title
	}
	resolvedAvatar, err := resolveRoomAvatar(seatAvatar)
	if err != nil {
		return nil, "", "", err
	}

	playerID := fmt.Sprintf("p_%03d", s.nextPlayer)
	s.nextPlayer++
	room.Seats[seatIndex] = domain.Seat{
		SeatIndex: seatIndex,
		PlayerID:  playerID,
		UserID:    userID,
		Nickname:  seatNickname,
		Avatar:    resolvedAvatar,
		Level:     level,
		Title:     title,
		Online:    true,
	}

	token := s.sessions.Issue(playerID)
	if err := s.saveRoom(room); err != nil {
		return nil, "", "", err
	}
	s.broadcaster.PublishRoomSnapshot(room)
	return room, playerID, token, nil
}

// SelectSeatByToken 允许候场阶段玩家自由切换到任意空座位。
func (s *RoomService) SelectSeatByToken(roomCode string, token string, targetSeatIndex int) (*domain.Room, error) {
	playerID, ok := s.sessions.RestorePlayerID(token)
	if !ok {
		return nil, fmt.Errorf("invalid token")
	}
	room, ok := s.resolveRoom(roomCode)
	if !ok {
		return nil, fmt.Errorf("room not found")
	}
	if room.Status != domain.RoomStatusWaiting {
		return nil, fmt.Errorf("room not waiting")
	}
	if targetSeatIndex < 0 || targetSeatIndex >= len(room.Seats) {
		return nil, fmt.Errorf("invalid seat index")
	}

	currentIndex := -1
	for i := range room.Seats {
		if room.Seats[i].PlayerID == playerID {
			currentIndex = i
			break
		}
	}
	if currentIndex == -1 {
		return nil, fmt.Errorf("player not in room")
	}
	if currentIndex == targetSeatIndex {
		return room, nil
	}
	if room.Seats[targetSeatIndex].PlayerID != "" {
		return nil, fmt.Errorf("seat already occupied")
	}

	moved := room.Seats[currentIndex]
	moved.SeatIndex = targetSeatIndex
	room.Seats[targetSeatIndex] = moved
	room.Seats[currentIndex] = domain.Seat{SeatIndex: currentIndex}

	if err := s.saveRoom(room); err != nil {
		return nil, err
	}
	s.broadcaster.PublishRoomSnapshot(room)
	return room, nil
}

// SelectAvatarByToken 允许候场阶段玩家自由切换头像（不再限制同局唯一）。
func (s *RoomService) SelectAvatarByToken(roomCode string, token string, avatar string) (*domain.Room, error) {
	playerID, ok := s.sessions.RestorePlayerID(token)
	if !ok {
		return nil, fmt.Errorf("invalid token")
	}
	room, ok := s.resolveRoom(roomCode)
	if !ok {
		return nil, fmt.Errorf("room not found")
	}
	if room.Status != domain.RoomStatusWaiting {
		return nil, fmt.Errorf("room not waiting")
	}
	avatar = strings.TrimSpace(avatar)
	if avatar == "" {
		return nil, fmt.Errorf("invalid avatar")
	}
	if err := domain.ValidateAvatar(avatar); err != nil {
		return nil, err
	}

	currentIndex := -1
	for i := range room.Seats {
		if room.Seats[i].PlayerID == playerID {
			currentIndex = i
			break
		}
	}
	if currentIndex == -1 {
		return nil, fmt.Errorf("player not in room")
	}
	if room.Seats[currentIndex].Avatar == avatar {
		return room, nil
	}
	room.Seats[currentIndex].Avatar = avatar
	if err := s.saveRoom(room); err != nil {
		return nil, err
	}
	s.broadcaster.PublishRoomSnapshot(room)
	return room, nil
}

func resolveRoomAvatar(requested string) (string, error) {
	requested = strings.TrimSpace(requested)
	if requested != "" {
		if err := domain.ValidateAvatar(requested); err != nil {
			return "", err
		}
		return requested, nil
	}
	if len(domain.ValidAvatarIDs) == 0 {
		return "avatar-1", nil
	}
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return domain.ValidAvatarIDs[0], nil
	}
	idx := int(binary.BigEndian.Uint64(buf[:]) % uint64(len(domain.ValidAvatarIDs)))
	return domain.ValidAvatarIDs[idx], nil
}

// GetRoom 按房号或 6 位加入码读取房间当前基础信息。
func (s *RoomService) GetRoom(roomCode string) (*domain.Room, error) {
	room, ok := s.resolveRoom(roomCode)
	if !ok {
		return nil, fmt.Errorf("room not found")
	}
	return room, nil
}

// LeaveRoomByToken 根据 token 恢复玩家身份并退出 waiting 房间。
func (s *RoomService) LeaveRoomByToken(roomCode string, token string) (*domain.Room, error) {
	playerID, ok := s.sessions.RestorePlayerID(token)
	if !ok {
		return nil, fmt.Errorf("invalid token")
	}
	return s.leaveRoom(roomCode, playerID)
}

// DismissRoomByToken 根据 token 恢复玩家身份并解散 waiting 房间。
func (s *RoomService) DismissRoomByToken(roomCode string, token string) error {
	playerID, ok := s.sessions.RestorePlayerID(token)
	if !ok {
		return fmt.Errorf("invalid token")
	}
	return s.dismissRoom(roomCode, playerID)
}

// MarkSeatOnline 将指定玩家所在座位标记为在线，并在状态变化时广播房间快照。
func (s *RoomService) MarkSeatOnline(roomCode string, playerID string) (*domain.Room, bool, error) {
	return s.setSeatOnline(roomCode, playerID, true)
}

// MarkSeatOffline 将指定玩家所在座位标记为离线，并在状态变化时广播房间快照。
func (s *RoomService) MarkSeatOffline(roomCode string, playerID string) (*domain.Room, bool, error) {
	return s.setSeatOnline(roomCode, playerID, false)
}

// setSeatOnline 统一维护指定玩家座位的在线状态，并在状态变化时广播房间快照。
func (s *RoomService) setSeatOnline(roomCode string, playerID string, online bool) (*domain.Room, bool, error) {
	room, ok := s.rooms[roomCode]
	if !ok {
		return nil, false, fmt.Errorf("room not found")
	}
	for i := range room.Seats {
		if room.Seats[i].PlayerID != playerID {
			continue
		}
		if room.Seats[i].Online == online {
			return room, false, nil
		}
		room.Seats[i].Online = online
		s.broadcaster.PublishRoomSnapshot(room)
		return room, true, nil
	}
	return nil, false, fmt.Errorf("player not in room")
}

func (s *RoomService) leaveRoom(roomCode string, playerID string) (*domain.Room, error) {
	room, ok := s.rooms[roomCode]
	if !ok {
		return nil, fmt.Errorf("room not found")
	}
	if room.Status != domain.RoomStatusWaiting {
		return nil, fmt.Errorf("room not waiting")
	}

	seatIndex := -1
	for i := range room.Seats {
		if room.Seats[i].PlayerID == playerID {
			seatIndex = i
			break
		}
	}
	if seatIndex == -1 {
		return nil, fmt.Errorf("player not in room")
	}
	if room.OwnerPlayerID == playerID {
		for i := range room.Seats {
			if i == seatIndex || room.Seats[i].PlayerID == "" {
				continue
			}
			return nil, fmt.Errorf("owner must dismiss room before leaving")
		}
	}

	room.Seats[seatIndex] = domain.Seat{SeatIndex: seatIndex}
	if err := s.saveRoom(room); err != nil {
		return nil, err
	}
	s.broadcaster.PublishRoomSnapshot(room)
	return room, nil
}

func (s *RoomService) dismissRoom(roomCode string, playerID string) error {
	room, ok := s.rooms[roomCode]
	if !ok {
		return fmt.Errorf("room not found")
	}
	if room.Status != domain.RoomStatusWaiting {
		return fmt.Errorf("room not waiting")
	}
	if room.OwnerPlayerID != playerID {
		return fmt.Errorf("only owner can dismiss")
	}
	return s.removeRoom(roomCode)
}

func (s *RoomService) removeRoom(roomCode string) error {
	room, ok := s.rooms[roomCode]
	if !ok {
		return fmt.Errorf("room not found")
	}
	delete(s.rooms, roomCode)
	if room.JoinCode != "" {
		delete(s.joinCodes, room.JoinCode)
	}
	delete(s.roundResults, roomCode)
	delete(s.summaries, roomCode)
	s.runtimes.Delete(roomCode)
	s.broadcaster.PublishRoomDismissed(roomCode)
	if s.repo == nil {
		return nil
	}
	if err := s.repo.DeleteRoom(roomCode); err != nil {
		return err
	}
	return s.repo.DeleteRoomRuntime(roomCode)
}

// DismissExpiredRooms 解散创建超过 24 小时且仍未关闭的房间。
func (s *RoomService) DismissExpiredRooms(now time.Time) {
	expired := make([]string, 0)
	for roomCode, room := range s.rooms {
		if room == nil || room.CreatedAt.IsZero() || now.Sub(room.CreatedAt) <= roomOpenLimit {
			continue
		}
		expired = append(expired, roomCode)
	}
	for _, roomCode := range expired {
		_ = s.closeExpiredRoom(roomCode)
	}
}

func (s *RoomService) closeExpiredRoom(roomCode string) error {
	room, ok := s.rooms[roomCode]
	if !ok {
		return fmt.Errorf("room not found")
	}
	room.Status = domain.RoomStatusClosed
	if err := s.saveRoom(room); err != nil {
		return err
	}
	delete(s.rooms, roomCode)
	if room.JoinCode != "" {
		delete(s.joinCodes, room.JoinCode)
	}
	delete(s.roundResults, roomCode)
	delete(s.summaries, roomCode)
	s.runtimes.Delete(roomCode)
	s.broadcaster.PublishRoomDismissed(roomCode)
	return nil
}

// StartExpiredRoomSweep 启动后立即检查一次，之后每 10 分钟检查超时房间。
func (s *RoomService) StartExpiredRoomSweep() {
	s.DismissExpiredRooms(time.Now())
	go func() {
		ticker := time.NewTicker(roomExpiryCheckInterval)
		defer ticker.Stop()
		for now := range ticker.C {
			s.DismissExpiredRooms(now)
		}
	}()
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

// GetRoundTimeout 读取房间当前牌桌快照对应的超时展示信息。
func (s *RoomService) GetRoundTimeout(roomCode string) runtime.TimeoutSnapshot {
	runtimeState := s.runtimes.GetOrCreate(roomCode)
	runtimeState.SetTimeoutHandler(func(version int64) {
		_ = s.ProcessRoundTimeout(roomCode, version)
	})
	return runtimeState.SnapshotTimeout()
}

// ProcessRoundTimeout 按当前小局阶段执行一次超时自动动作。
func (s *RoomService) ProcessRoundTimeout(roomCode string, versions ...int64) error {
	room, ok := s.rooms[roomCode]
	if !ok {
		return fmt.Errorf("room not found")
	}
	if room.Status != domain.RoomStatusPlaying {
		return fmt.Errorf("room not playing")
	}

	runtimeState := s.runtimes.GetOrCreate(roomCode)
	version := runtimeState.SnapshotTimeout().Version
	if len(versions) > 0 {
		version = versions[0]
	}
	before := cloneRoundState(runtimeState.SnapshotRound())
	applied, round, timeout, err := runtimeState.ApplyTimeoutMutation(version, func(current *domain.RoundState) error {
		return s.applyTimeoutAction(current)
	}, s.nextTimeoutPlan)
	if err != nil {
		return err
	}
	if !applied || round == nil {
		return nil
	}
	if err := s.recordTimeoutActions(room, before, round); err != nil {
		return err
	}
	if err := s.recordSystemFollowUps(room, before, round); err != nil {
		return err
	}
	s.grantRoundExpIfSettled(room, round)
	if err := s.saveRoomRuntime(roomCode, round, timeout); err != nil {
		return err
	}
	s.publishTableSnapshotWithTimeout(room, round, timeout)
	return nil
}

// ApplyPlayerAction 串行执行一次玩家主动动作，并返回更新后的牌局与超时快照。
func (s *RoomService) ApplyPlayerAction(roomCode string, playerID string, input PlayerActionInput) (*domain.RoundState, runtime.TimeoutSnapshot, error) {
	room, ok := s.rooms[roomCode]
	if !ok {
		return nil, runtime.TimeoutSnapshot{}, fmt.Errorf("room not found")
	}
	if room.Status != domain.RoomStatusPlaying {
		return nil, runtime.TimeoutSnapshot{}, fmt.Errorf("room not playing")
	}

	seatIndex := -1
	for _, seat := range room.Seats {
		if seat.PlayerID == playerID {
			seatIndex = seat.SeatIndex
			break
		}
	}
	if seatIndex == -1 {
		return nil, runtime.TimeoutSnapshot{}, fmt.Errorf("illegal action")
	}

	runtimeState := s.runtimes.GetOrCreate(roomCode)
	runtimeState.SetTimeoutHandler(func(version int64) {
		_ = s.ProcessRoundTimeout(roomCode, version)
	})
	before := cloneRoundState(runtimeState.SnapshotRound())
	updatedRound, timeout, err := runtimeState.MutateCurrentRound(func(current *domain.RoundState) error {
		return s.applyPlayerAction(current, seatIndex, input)
	}, s.nextTimeoutPlan)
	if err != nil {
		roundIndex := 0
		if before != nil {
			roundIndex = before.RoundIndex
		}
		_ = s.appendRoundAction(room, roundIndex, roundActionInput{
			SeatIndex:        seatIndex,
			Source:           actionSourcePlayer,
			Action:           string(input.Action),
			Tile:             string(reactionTile(before, input)),
			ReactionWindowID: input.ReactionWindowID,
			Accepted:         false,
			RejectReason:     err.Error(),
		})
		return nil, runtime.TimeoutSnapshot{}, err
	}
	if err := s.appendRoundAction(room, updatedRound.RoundIndex, roundActionInput{
		SeatIndex:        seatIndex,
		Source:           actionSourcePlayer,
		Action:           string(input.Action),
		Tile:             string(reactionTile(before, input)),
		ReactionWindowID: input.ReactionWindowID,
		Accepted:         true,
	}); err != nil {
		return nil, runtime.TimeoutSnapshot{}, err
	}
	if err := s.recordSystemFollowUps(room, before, updatedRound); err != nil {
		return nil, runtime.TimeoutSnapshot{}, err
	}
	s.grantRoundExpIfSettled(room, updatedRound)
	if err := s.saveRoomRuntime(roomCode, updatedRound, timeout); err != nil {
		return nil, runtime.TimeoutSnapshot{}, err
	}
	s.publishTableSnapshotWithTimeout(room, updatedRound, timeout)
	return updatedRound, timeout, nil
}

// grantRoundExpIfSettled 在小局首次进入结算阶段时为登录玩家发放经验（游玩 +1，胡牌额外 +1）。
func (s *RoomService) grantRoundExpIfSettled(room *domain.Room, round *domain.RoundState) {
	if s.auth == nil || room == nil || round == nil || round.Phase != domain.RoundPhaseSettling || round.Result == nil || round.ExpGranted {
		return
	}
	round.ExpGranted = true

	winnerSet := map[int]bool{}
	for _, seatIdx := range round.Result.WinnerSeats {
		winnerSet[seatIdx] = true
	}

	rewards := make([]domain.ExpReward, 0)
	roomUpdated := false
	for _, seatIdx := range round.GetActiveSeatIndices() {
		if seatIdx < 0 || seatIdx >= len(room.Seats) {
			continue
		}
		seat := room.Seats[seatIdx]
		if seat.UserID == "" {
			continue
		}
		reward, ok, err := s.auth.GrantRoundExp(seat.UserID, seatIdx, winnerSet[seatIdx])
		if err != nil || !ok {
			continue
		}
		rewards = append(rewards, reward)
		if room.Seats[seatIdx].Level != reward.LevelAfter || room.Seats[seatIdx].Title != reward.TitleAfter {
			room.Seats[seatIdx].Level = reward.LevelAfter
			room.Seats[seatIdx].Title = reward.TitleAfter
			roomUpdated = true
		}
	}
	if len(rewards) > 0 {
		round.Result.ExpRewards = rewards
	}
	if roomUpdated {
		_ = s.saveRoom(room)
		s.broadcaster.PublishRoomSnapshot(room)
	}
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

// RestoreFromRepository 从持久化层恢复房间、会话与运行态到当前进程内存。
func (s *RoomService) RestoreFromRepository() error {
	if err := s.sessions.RestoreSessions(); err != nil {
		return err
	}
	if s.repo == nil {
		return nil
	}

	models, err := s.repo.ListRooms()
	if err != nil {
		return err
	}
	for _, model := range models {
		room, err := decodeRoomModel(model)
		if err != nil {
			return err
		}
		if room.Status == domain.RoomStatusClosed {
			continue
		}
		for i := range room.Seats {
			room.Seats[i].Online = false
		}
		if room.JoinCode == "" {
			joinCode, err := s.nextJoinCode()
			if err != nil {
				return err
			}
			room.JoinCode = joinCode
			if err := s.saveRoom(room); err != nil {
				return err
			}
		}
		s.rooms[room.RoomCode] = room
		s.rememberJoinCode(room)
		s.advanceSeedsFromRoom(room)
		if room.Status != domain.RoomStatusPlaying {
			continue
		}
		if err := s.restoreRuntime(room.RoomCode); err != nil {
			return err
		}
	}
	return nil
}

func (s *RoomService) startMatch(roomCode string, ownerPlayerID string) (*domain.RoundState, error) {
	room, ok := s.rooms[roomCode]
	if !ok {
		return nil, fmt.Errorf("room not found")
	}
	if room.OwnerPlayerID != ownerPlayerID {
		return nil, fmt.Errorf("only owner can start")
	}

	activeSeatIndices := occupiedSeatIndices(room)
	minPlayers := 2
	if room.Solo {
		minPlayers = 1
	}
	if len(activeSeatIndices) < minPlayers {
		return nil, fmt.Errorf("at least %d players required", minPlayers)
	}

	dealerSeatIndex := activeSeatIndices[0]
	round := domain.NewRound(1, dealerSeatIndex)
	round.RuleSet = domain.NormalizeRuleSet(room.RuleSet)
	round.SetActiveSeatIndices(activeSeatIndices)
	if err := s.engine.StartRound(round); err != nil {
		return nil, err
	}

	runtimeState := s.runtimes.GetOrCreate(roomCode)
	runtimeState.SetTimeoutHandler(func(version int64) {
		_ = s.ProcessRoundTimeout(roomCode, version)
	})
	runtimeState.SetCurrentRound(round)
	if _, _, err := runtimeState.MutateCurrentRound(func(current *domain.RoundState) error {
		return nil
	}, s.nextTimeoutPlan); err != nil {
		return nil, err
	}

	room.Status = domain.RoomStatusPlaying
	room.CurrentRound = 1
	if err := s.saveRoom(room); err != nil {
		return nil, err
	}
	timeout := runtimeState.SnapshotTimeout()
	if err := s.saveRoomRuntime(roomCode, round, timeout); err != nil {
		return nil, err
	}
	if err := s.saveRoundOpening(room, round); err != nil {
		return nil, err
	}
	s.broadcaster.PublishRoomSnapshot(room)
	s.broadcaster.PublishMatchStarted(room)
	s.publishTableSnapshotWithTimeout(room, round, timeout)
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
		if err := s.deleteRoomRuntime(roomCode); err != nil {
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
	nextRound.RuleSet = domain.NormalizeRuleSet(room.RuleSet)
	nextRound.SetActiveSeatIndices(currentRound.GetActiveSeatIndices())
	if err := s.engine.StartRound(nextRound); err != nil {
		return nil, err
	}

	runtimeState := s.runtimes.GetOrCreate(roomCode)
	runtimeState.SetTimeoutHandler(func(version int64) {
		_ = s.ProcessRoundTimeout(roomCode, version)
	})
	runtimeState.SetCurrentRound(nextRound)
	if _, _, err := runtimeState.MutateCurrentRound(func(current *domain.RoundState) error {
		return nil
	}, s.nextTimeoutPlan); err != nil {
		return nil, err
	}

	room.CurrentRound = nextRoundIndex
	room.Status = domain.RoomStatusPlaying
	if err := s.saveRoom(room); err != nil {
		return nil, err
	}
	timeout := runtimeState.SnapshotTimeout()
	if err := s.saveRoomRuntime(roomCode, nextRound, timeout); err != nil {
		return nil, err
	}
	if err := s.saveRoundOpening(room, nextRound); err != nil {
		return nil, err
	}
	s.broadcaster.PublishRoomSnapshot(room)
	s.publishTableSnapshotWithTimeout(room, nextRound, timeout)
	return nextRound, nil
}

func (s *RoomService) saveRoom(room *domain.Room) error {
	if s.repo == nil {
		return nil
	}
	payload, err := json.Marshal(room.Seats)
	if err != nil {
		return err
	}
	var joinCode *string
	if room.JoinCode != "" {
		code := room.JoinCode
		joinCode = &code
	}
	return s.repo.SaveRoom(store.RoomModel{
		RoomCode:      room.RoomCode,
		JoinCode:      joinCode,
		OwnerPlayerID: room.OwnerPlayerID,
		TotalRounds:   room.TotalRounds,
		CurrentRound:  room.CurrentRound,
		Status:        string(room.Status),
		Solo:          room.Solo,
		RuleSet:       string(domain.NormalizeRuleSet(room.RuleSet)),
		SeatsJSON:     payload,
	})
}

// saveRoomRuntime 将当前进行中小局与超时快照持久化保存。
func (s *RoomService) saveRoomRuntime(roomCode string, round *domain.RoundState, timeout runtime.TimeoutSnapshot) error {
	if s.repo == nil || round == nil {
		return nil
	}
	payload, err := json.Marshal(round)
	if err != nil {
		return err
	}
	model := store.RoomRuntimeModel{
		RoomCode:       roomCode,
		RoundJSON:      payload,
		TimeoutSeconds: timeout.TimeoutSeconds,
		TimeoutAction:  string(timeout.TimeoutAction),
		TimeoutVersion: timeout.Version,
	}
	if !timeout.DeadlineAt.IsZero() {
		deadline := timeout.DeadlineAt
		model.TimeoutDeadlineAt = &deadline
	}
	return s.repo.SaveRoomRuntime(model)
}

// deleteRoomRuntime 删除指定房间已保存的运行态快照。
func (s *RoomService) deleteRoomRuntime(roomCode string) error {
	if s.repo == nil {
		return nil
	}
	return s.repo.DeleteRoomRuntime(roomCode)
}

func (s *RoomService) restoreRuntime(roomCode string) error {
	model, err := s.repo.GetRoomRuntime(roomCode)
	if err != nil {
		return err
	}
	var round domain.RoundState
	if err := json.Unmarshal(model.RoundJSON, &round); err != nil {
		return err
	}
	timeout := runtime.TimeoutSnapshot{
		TimeoutSeconds: model.TimeoutSeconds,
		TimeoutAction:  runtime.TimeoutAction(model.TimeoutAction),
		Version:        model.TimeoutVersion,
	}
	if model.TimeoutDeadlineAt != nil {
		timeout.DeadlineAt = *model.TimeoutDeadlineAt
	}
	s.runtimes.GetOrCreate(roomCode).Restore(&round, timeout, func(version int64) {
		_ = s.ProcessRoundTimeout(roomCode, version)
	})
	return nil
}

func decodeRoomModel(model store.RoomModel) (*domain.Room, error) {
	room := &domain.Room{
		RoomCode:      model.RoomCode,
		OwnerPlayerID: model.OwnerPlayerID,
		TotalRounds:   model.TotalRounds,
		CurrentRound:  model.CurrentRound,
		Status:        domain.RoomStatus(model.Status),
		Solo:          model.Solo,
		RuleSet:       domain.NormalizeRuleSet(domain.RuleSet(model.RuleSet)),
		CreatedAt:     model.CreatedAt,
	}
	if model.JoinCode != nil {
		room.JoinCode = *model.JoinCode
	}
	if len(model.SeatsJSON) == 0 {
		return room, nil
	}
	if err := json.Unmarshal(model.SeatsJSON, &room.Seats); err != nil {
		return nil, err
	}
	return room, nil
}

func (s *RoomService) resolveRoom(code string) (*domain.Room, bool) {
	if room, ok := s.rooms[code]; ok {
		return room, true
	}
	roomCode, ok := s.joinCodes[code]
	if !ok {
		return nil, false
	}
	room, ok := s.rooms[roomCode]
	return room, ok
}

func (s *RoomService) rememberJoinCode(room *domain.Room) {
	if room == nil || room.JoinCode == "" {
		return
	}
	if s.joinCodes == nil {
		s.joinCodes = map[string]string{}
	}
	s.joinCodes[room.JoinCode] = room.RoomCode
}

func (s *RoomService) nextJoinCode() (string, error) {
	for attempt := 0; attempt < 32; attempt++ {
		var buf [4]byte
		if _, err := rand.Read(buf[:]); err != nil {
			return "", err
		}
		number := int(binary.BigEndian.Uint32(buf[:])%900000) + 100000
		code := strconv.Itoa(number)
		if _, exists := s.joinCodes[code]; exists {
			continue
		}
		if _, exists := s.rooms[code]; exists {
			continue
		}
		return code, nil
	}
	return "", fmt.Errorf("join code exhausted")
}

// nextRoomCode 生成下一个房间号。
func (s *RoomService) nextRoomCode() string {
	if s.roomCodeGenerator == nil {
		s.roomCodeGenerator = newSnowflakeRoomCodeGenerator()
	}
	return s.roomCodeGenerator.Next()
}

func (s *RoomService) advanceSeedsFromRoom(room *domain.Room) {
	if room == nil {
		return
	}
	for _, seat := range room.Seats {
		if !strings.HasPrefix(seat.PlayerID, "p_") {
			continue
		}
		playerNumber, err := strconv.Atoi(strings.TrimPrefix(seat.PlayerID, "p_"))
		if err != nil {
			continue
		}
		if playerNumber >= s.nextPlayer {
			s.nextPlayer = playerNumber + 1
		}
	}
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
	for _, seatIndex := range occupiedSeatIndices(room) {
		seat := room.Seats[seatIndex]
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

func occupiedSeatIndices(room *domain.Room) []int {
	if room == nil {
		return nil
	}
	seatIndices := make([]int, 0, len(room.Seats))
	for _, seat := range room.Seats {
		if seat.PlayerID == "" {
			continue
		}
		seatIndices = append(seatIndices, seat.SeatIndex)
	}
	return seatIndices
}

func (s *RoomService) applyTimeoutAction(round *domain.RoundState) error {
	if round == nil {
		return fmt.Errorf("round not found")
	}
	switch round.Phase {
	case domain.RoundPhaseActing:
		seatIndex := round.CurrentTurnSeatIndex
		concealed := round.Hands[seatIndex].ConcealedTiles
		if len(concealed) == 0 {
			return fmt.Errorf("illegal action")
		}
		discardTile := concealed[0]
		if round.IsHongzhong() {
			found := false
			for _, candidate := range concealed {
				if candidate != engine.HongzhongTile {
					discardTile = candidate
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("illegal action")
			}
		}
		return s.engine.ApplyDiscard(round, seatIndex, discardTile)
	case domain.RoundPhaseResponding:
		if round.ReactionWindow == nil {
			return fmt.Errorf("stale action")
		}
		for seatIndex := range round.ReactionWindow.CandidateActionsBySeat {
			if _, ok := round.ReactionWindow.ResponsesBySeat[seatIndex]; ok {
				continue
			}
			if err := s.engine.ApplyReaction(round, seatIndex, round.ReactionWindow.WindowID, domain.ActionPass); err != nil {
				return err
			}
		}
		return s.engine.ResolveReactionWindow(round)
	default:
		return nil
	}
}

func (s *RoomService) applyPlayerAction(round *domain.RoundState, seatIndex int, input PlayerActionInput) error {
	if round == nil {
		return fmt.Errorf("round not found")
	}
	switch input.Action {
	case domain.ActionPong:
		if round.Phase != domain.RoundPhaseResponding {
			return fmt.Errorf("invalid phase")
		}
		if err := s.games.ValidateReactionWindow(round, input.ReactionWindowID); err != nil {
			return err
		}
		if err := s.games.ValidateReactionCandidate(round, seatIndex, domain.ActionPong); err != nil {
			return err
		}
		if err := s.engine.ApplyReaction(round, seatIndex, input.ReactionWindowID, domain.ActionPong); err != nil {
			return err
		}
		return s.engine.ResolveReactionWindow(round)
	case domain.ActionMingKong:
		if round.Phase != domain.RoundPhaseResponding {
			return fmt.Errorf("invalid phase")
		}
		if err := s.games.ValidateReactionWindow(round, input.ReactionWindowID); err != nil {
			return err
		}
		if err := s.games.ValidateReactionCandidate(round, seatIndex, domain.ActionMingKong); err != nil {
			return err
		}
		if err := s.engine.ApplyReaction(round, seatIndex, input.ReactionWindowID, domain.ActionMingKong); err != nil {
			return err
		}
		return s.engine.ResolveReactionWindow(round)
	case domain.ActionPass:
		if round.Phase == domain.RoundPhaseActing && input.ReactionWindowID == "" {
			if round.CurrentTurnSeatIndex != seatIndex {
				return fmt.Errorf("not your turn")
			}
			round.ActingPromptPassed = true
			return nil
		}
		if round.Phase != domain.RoundPhaseResponding {
			return fmt.Errorf("invalid phase")
		}
		if err := s.games.ValidateReactionWindow(round, input.ReactionWindowID); err != nil {
			return err
		}
		if err := s.games.ValidateReactionCandidate(round, seatIndex, domain.ActionPass); err != nil {
			return err
		}
		if err := s.engine.ApplyReaction(round, seatIndex, input.ReactionWindowID, domain.ActionPass); err != nil {
			return err
		}
		return s.engine.ResolveReactionWindow(round)
	case domain.ActionHu:
		if round.Phase == domain.RoundPhaseActing {
			return s.engine.ApplySelfDrawHu(round, seatIndex)
		}
		if round.Phase != domain.RoundPhaseResponding {
			return fmt.Errorf("invalid phase")
		}
		if err := s.games.ValidateReactionWindow(round, input.ReactionWindowID); err != nil {
			return err
		}
		if err := s.games.ValidateReactionCandidate(round, seatIndex, domain.ActionHu); err != nil {
			return err
		}
		if err := s.engine.ApplyReaction(round, seatIndex, input.ReactionWindowID, domain.ActionHu); err != nil {
			return err
		}
		return s.engine.ResolveReactionWindow(round)
	case domain.ActionAnKong:
		if input.Tile == "" {
			return fmt.Errorf("illegal action")
		}
		if round.Phase != domain.RoundPhaseActing {
			return fmt.Errorf("invalid phase")
		}
		return s.engine.ApplyAnKong(round, seatIndex, input.Tile)
	case domain.ActionBuKong:
		if input.Tile == "" {
			return fmt.Errorf("illegal action")
		}
		if round.Phase != domain.RoundPhaseActing {
			return fmt.Errorf("invalid phase")
		}
		return s.engine.ApplyBuKong(round, seatIndex, input.Tile)
	case domain.ActionDiscard:
		if input.Tile == "" {
			return fmt.Errorf("illegal action")
		}
		if round.Phase != domain.RoundPhaseActing {
			return fmt.Errorf("invalid phase")
		}
		return s.engine.ApplyDiscard(round, seatIndex, input.Tile)
	default:
		return fmt.Errorf("illegal action")
	}
}

func (s *RoomService) publishTableSnapshotWithTimeout(room *domain.Room, round *domain.RoundState, timeout runtime.TimeoutSnapshot) {
	s.broadcaster.PublishTableSnapshotWithTimeoutForRoom(room, round, s.buildLiveScores(room.RoomCode), timeout)
}

// buildLiveScores 聚合指定房间当前已结算小局的累计总分，用于实时牌桌展示。
func (s *RoomService) buildLiveScores(roomCode string) map[int]int {
	scores := map[int]int{}
	for _, result := range s.roundResults[roomCode] {
		for seatIndex, delta := range result.ScoreDeltas {
			scores[seatIndex] += delta
		}
	}
	return scores
}

// nextTimeoutPlan 根据当前小局阶段生成下一次应展示的超时计划。
func (s *RoomService) nextTimeoutPlan(round *domain.RoundState) runtime.TimeoutPlan {
	if round == nil {
		return runtime.TimeoutPlan{}
	}
	switch round.Phase {
	case domain.RoundPhaseActing:
		return runtime.TimeoutPlan{TimeoutSeconds: actingTimeoutSeconds, TimeoutAction: runtime.TimeoutActionAutoDiscard}
	case domain.RoundPhaseResponding:
		return runtime.TimeoutPlan{TimeoutSeconds: respondingTimeoutSeconds, TimeoutAction: runtime.TimeoutActionAutoPass}
	default:
		return runtime.TimeoutPlan{}
	}
}

// formatTimeoutDeadline 将 runtime 的绝对截止时间格式化为 WS 可直接下发的 RFC3339 字符串。
func formatTimeoutDeadline(deadline time.Time) string {
	if deadline.IsZero() {
		return ""
	}
	return deadline.UTC().Format(time.RFC3339)
}
