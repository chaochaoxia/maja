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
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

// roomBroadcaster 约束房间服务依赖的最小广播能力。
type roomBroadcaster interface {
	PublishRoomSnapshot(room *domain.Room)
	PublishMatchStarted(room *domain.Room)
	PublishMatchSummary(roomCode string, summary domain.MatchSummary)
	PublishTableSnapshotForRoom(room *domain.Room, round *domain.RoundState, scores map[int]int)
	PublishTableSnapshotWithTimeoutForRoom(room *domain.Room, round *domain.RoundState, scores map[int]int, timeout runtime.TimeoutSnapshot)
	PublishRoomDismissed(roomCode string)
	PublishContinueVote(roomCode string, vote *domain.ContinueVote)
	PublishTableEffect(roomCode string, effect domain.TableEffect)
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

func (noopRoomBroadcaster) PublishContinueVote(_ string, _ *domain.ContinueVote) {}

func (noopRoomBroadcaster) PublishTableEffect(_ string, _ domain.TableEffect) {}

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
	// savedRoundIndices 记录每个房间已经写入 roundResults 的小局序号，避免重复计分。
	savedRoundIndices map[string]map[int]bool
	// lastRoundDealer 记录整场结束时下一局应轮转的庄家座位，供续局无缝衔接。
	lastRoundDealer map[string]int
	// dealerStreakSeat 记录当前房间连续坐庄的座位索引。
	dealerStreakSeat map[string]int
	// dealerStreakCount 记录当前房间连续坐庄局数（满 3 局触发「焊死庄家位」成就）。
	dealerStreakCount map[string]int
	// lastActiveSeats 记录整场结束时的有效参与座位列表，供续局无缝衔接。
	lastActiveSeats map[string][]int
	// voteMu 保护续局投票状态和定时器。
	voteMu sync.Mutex
	// continueVotes 记录每个房间当前的续局投票状态。
	continueVotes map[string]*domain.ContinueVote
	// continueVoteTimers 记录每个房间当前生效的续局超时定时器。
	continueVoteTimers map[string]*time.Timer
	// continueVoteTimeout 表示续局投票的默认有效期。
	continueVoteTimeout time.Duration
	// nextVoteSeq 表示续局投票 ID 的递增序号。
	nextVoteSeq int64
	// trusteeMu 保护智能托管定时器与触发延迟配置。
	trusteeMu sync.Mutex
	// trusteeTimers 记录每个房间当前排队的智能托管定时器。
	trusteeTimers map[string]*time.Timer
	// trusteeDelay 表示轮到托管玩家行动时自动出牌的拟人延迟。
	trusteeDelay time.Duration
}

const (
	// actingTimeoutSeconds 表示出牌阶段自动弃牌的固定超时时长。
	actingTimeoutSeconds = 30
	// respondingTimeoutSeconds 表示响应阶段自动 pass 的固定超时时长。
	respondingTimeoutSeconds = 10
	// defaultContinueVoteTimeout 表示续局投票的默认确认超时时间。
	defaultContinueVoteTimeout = 60 * time.Second
	// roomOpenLimit 表示房间未关闭时允许保留的最长时间。
	roomOpenLimit = 24 * time.Hour
	// roomExpiryCheckInterval 表示检查超时房间的间隔。
	roomExpiryCheckInterval = 1 * time.Minute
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
		rooms:               map[string]*domain.Room{},
		joinCodes:           map[string]string{},
		roundResults:        map[string][]domain.RoundResult{},
		summaries:           map[string]domain.MatchSummary{},
		savedRoundIndices:   map[string]map[int]bool{},
		lastRoundDealer:     map[string]int{},
		dealerStreakSeat:    map[string]int{},
		dealerStreakCount:   map[string]int{},
		lastActiveSeats:     map[string][]int{},
		continueVotes:       map[string]*domain.ContinueVote{},
		continueVoteTimers:  map[string]*time.Timer{},
		continueVoteTimeout: defaultContinueVoteTimeout,
		trusteeTimers:       map[string]*time.Timer{},
		trusteeDelay:        defaultTrusteeDelay,
		roomCodeGenerator:   newSnowflakeRoomCodeGenerator(),
		nextPlayer:          1,
	}
}

// SetContinueVoteTimeout 覆盖续局投票超时时间（主要用于测试）。
func (s *RoomService) SetContinueVoteTimeout(timeout time.Duration) {
	s.voteMu.Lock()
	defer s.voteMu.Unlock()
	if timeout <= 0 {
		s.continueVoteTimeout = defaultContinueVoteTimeout
		return
	}
	s.continueVoteTimeout = timeout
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
	return s.createRoom(nil, nickname, totalRounds, false, "", domain.RuleSetClassic, domain.RoomRuleConfig{}, "")
}

// CreateRoomWithAvatar 创建房间并指定或随机分配房主头像。
func (s *RoomService) CreateRoomWithAvatar(nickname string, totalRounds int, avatar string) (*domain.Room, string, string, error) {
	return s.createRoom(nil, nickname, totalRounds, false, avatar, domain.RuleSetClassic, domain.RoomRuleConfig{}, "")
}

// CreateRoomWithOptions 创建房间并指定房主头像与玩法规则集。
func (s *RoomService) CreateRoomWithOptions(nickname string, totalRounds int, avatar string, ruleSet domain.RuleSet) (*domain.Room, string, string, error) {
	return s.createRoom(nil, nickname, totalRounds, false, avatar, ruleSet, domain.RoomRuleConfig{}, "")
}

// CreateRoomForUser 为登录用户或游客创建房间；登录用户自动使用账号昵称、头像与等级。
func (s *RoomService) CreateRoomForUser(user *domain.User, nickname string, totalRounds int, avatar string, ruleSet domain.RuleSet) (*domain.Room, string, string, error) {
	return s.createRoom(user, nickname, totalRounds, false, avatar, ruleSet, domain.RoomRuleConfig{}, "")
}

// CreateRoomForUserWithPassword 为登录用户或游客创建支持可选密码保护的房间。
func (s *RoomService) CreateRoomForUserWithPassword(user *domain.User, nickname string, totalRounds int, avatar string, ruleSet domain.RuleSet, password string) (*domain.Room, string, string, error) {
	return s.createRoom(user, nickname, totalRounds, false, avatar, ruleSet, domain.RoomRuleConfig{}, password)
}

// CreateRoomForUserWithConfig 为登录用户或游客创建支持自定义规则微调与可选密码的房间。
func (s *RoomService) CreateRoomForUserWithConfig(user *domain.User, nickname string, totalRounds int, avatar string, ruleSet domain.RuleSet, ruleConfig domain.RoomRuleConfig, password string) (*domain.Room, string, string, error) {
	return s.createRoom(user, nickname, totalRounds, false, avatar, ruleSet, ruleConfig, password)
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
	return s.CreateSoloMatchForUserWithConfig(user, nickname, totalRounds, avatar, ruleSet, domain.RoomRuleConfig{})
}

// CreateSoloMatchForUserWithConfig 为登录用户或游客创建支持自定义规则微调的单人房并立刻开局。
func (s *RoomService) CreateSoloMatchForUserWithConfig(user *domain.User, nickname string, totalRounds int, avatar string, ruleSet domain.RuleSet, ruleConfig domain.RoomRuleConfig) (*domain.Room, string, string, error) {
	return s.CreateSoloMatchForUserWithBotOptions(user, nickname, totalRounds, avatar, ruleSet, ruleConfig, 0, domain.BotDifficultyNormal)
}

// CreateSoloMatchForUserWithBotOptions 创建支持人机对手数量（0/1/3）与难度的单人房（纯内存运行，不落库不计榜）。
func (s *RoomService) CreateSoloMatchForUserWithBotOptions(
	user *domain.User,
	nickname string,
	totalRounds int,
	avatar string,
	ruleSet domain.RuleSet,
	ruleConfig domain.RoomRuleConfig,
	botCount int,
	botDifficulty domain.BotDifficulty,
) (*domain.Room, string, string, error) {
	ownerUserID := ""
	if user != nil {
		ownerUserID = user.UserID
	}
	s.cleanupPreviousSoloRoomsForOwner(ownerUserID, strings.TrimSpace(nickname))

	room, playerID, token, err := s.createRoom(user, nickname, totalRounds, true, avatar, ruleSet, ruleConfig, "")
	if err != nil {
		return nil, "", "", err
	}
	room.BotDifficulty = domain.NormalizeBotDifficulty(botDifficulty)
	room.LastActiveAt = time.Now()
	populateSoloBots(room, botCount)

	if _, err := s.startMatch(room.RoomCode, playerID); err != nil {
		return nil, "", "", err
	}
	return s.rooms[room.RoomCode], playerID, token, nil
}

func (s *RoomService) createRoom(user *domain.User, nickname string, totalRounds int, solo bool, avatar string, ruleSet domain.RuleSet, ruleConfig domain.RoomRuleConfig, password string) (*domain.Room, string, string, error) {
	if !domain.IsValidRuleSet(ruleSet) {
		return nil, "", "", fmt.Errorf("invalid ruleSet")
	}
	trimmedPassword := strings.TrimSpace(password)
	passwordHash := ""
	if trimmedPassword != "" {
		if utf8.RuneCountInString(trimmedPassword) > 20 {
			return nil, "", "", fmt.Errorf("invalid room password")
		}
		hashed, err := bcrypt.GenerateFromPassword([]byte(trimmedPassword), bcrypt.DefaultCost)
		if err != nil {
			return nil, "", "", err
		}
		passwordHash = string(hashed)
	}
	room := &domain.Room{
		Solo:         solo,
		RuleSet:      domain.NormalizeRuleSet(ruleSet),
		RuleConfig:   domain.NormalizeRuleConfig(ruleConfig),
		TotalRounds:  totalRounds,
		Status:       domain.RoomStatusWaiting,
		HasPassword:  passwordHash != "",
		PasswordHash: passwordHash,
		CreatedAt:    time.Now(),
	}
	for i := range room.Seats {
		room.Seats[i].SeatIndex = i
	}

	seatNickname := strings.TrimSpace(nickname)
	seatAvatar := avatar
	userID := ""
	level := 0
	title := ""
	var seatBadges []domain.SeatBadge
	seatBadgeCount := 0
	if user != nil {
		seatNickname = user.Nickname
		seatAvatar = user.Avatar
		userID = user.UserID
		level = user.Level
		title = user.Title
		seatBadges, seatBadgeCount = domain.TopSeatBadges(user.Achievements, 4)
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
		SeatIndex:  0,
		PlayerID:   playerID,
		UserID:     userID,
		Nickname:   seatNickname,
		Avatar:     resolvedAvatar,
		Level:      level,
		Title:      title,
		Badges:     seatBadges,
		BadgeCount: seatBadgeCount,
		Online:     true,
		Owner:      true,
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
	return s.JoinRoomForUserWithPassword(user, roomCode, nickname, avatar, "")
}

// JoinRoomForUserWithPassword 为登录用户或游客加入指定房间；若房间设置了密码则校验密码。
func (s *RoomService) JoinRoomForUserWithPassword(user *domain.User, roomCode string, nickname string, avatar string, password string) (*domain.Room, string, string, error) {
	room, ok := s.resolveRoom(roomCode)
	if !ok {
		return nil, "", "", fmt.Errorf("room not found")
	}
	if isRoomExpired(room, time.Now()) {
		_ = s.closeExpiredRoom(room.RoomCode)
		return nil, "", "", fmt.Errorf("room not found")
	}
	if room.Status == domain.RoomStatusPlaying {
		return nil, "", "", fmt.Errorf("room already started")
	}
	if room.Status == domain.RoomStatusFinished {
		return nil, "", "", fmt.Errorf("room already finished")
	}
	if room.PasswordHash != "" {
		trimmedPassword := strings.TrimSpace(password)
		if trimmedPassword == "" {
			return nil, "", "", fmt.Errorf("room password required")
		}
		if err := bcrypt.CompareHashAndPassword([]byte(room.PasswordHash), []byte(trimmedPassword)); err != nil {
			return nil, "", "", fmt.Errorf("invalid room password")
		}
	}

	// 同房防重入：已登录账号若已入座本房，直接复用原座位并返回有效凭证，避免同账号占多座。
	if user != nil && user.UserID != "" {
		for i := range room.Seats {
			if room.Seats[i].PlayerID != "" && room.Seats[i].UserID == user.UserID {
				room.Seats[i].Nickname = user.Nickname
				if resolvedAvatar, err := resolveRoomAvatar(user.Avatar); err == nil {
					room.Seats[i].Avatar = resolvedAvatar
				}
				room.Seats[i].Level = user.Level
				room.Seats[i].Title = user.Title
				room.Seats[i].Online = true
				token := s.sessions.Issue(room.Seats[i].PlayerID)
				if err := s.saveRoom(room); err != nil {
					return nil, "", "", err
				}
				s.broadcaster.PublishRoomSnapshot(room)
				return room, room.Seats[i].PlayerID, token, nil
			}
		}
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
	var joinBadges []domain.SeatBadge
	joinBadgeCount := 0
	if user != nil {
		joinBadges, joinBadgeCount = domain.TopSeatBadges(user.Achievements, 4)
	}
	room.Seats[seatIndex] = domain.Seat{
		SeatIndex:  seatIndex,
		PlayerID:   playerID,
		UserID:     userID,
		Nickname:   seatNickname,
		Avatar:     resolvedAvatar,
		Level:      level,
		Title:      title,
		Badges:     joinBadges,
		BadgeCount: joinBadgeCount,
		Online:     true,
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

// OnlineRoomItem 描述大厅「在线房间」列表中的一条可加入房间摘要。
type OnlineRoomItem struct {
	RoomCode      string            `json:"roomCode"`
	JoinCode      string            `json:"joinCode,omitempty"`
	OwnerNickname string            `json:"ownerNickname"`
	OwnerAvatar   string            `json:"ownerAvatar,omitempty"`
	OwnerLevel    int               `json:"ownerLevel,omitempty"`
	RuleSet       domain.RuleSet    `json:"ruleSet"`
	TotalRounds   int               `json:"totalRounds"`
	SeatCount     int               `json:"seatCount"`
	MaxSeats      int               `json:"maxSeats"`
	Status        domain.RoomStatus `json:"status"`
	HasPassword   bool              `json:"hasPassword"`
	CreatedAt     string            `json:"createdAt"`
}

// ListOnlineRooms 返回当前在线候场中的房间列表（支持按房号/房主昵称模糊查找与按玩法筛选）。
func (s *RoomService) ListOnlineRooms(query string, ruleSetFilter domain.RuleSet) []OnlineRoomItem {
	s.DismissExpiredRooms(time.Now())
	trimmedQuery := strings.ToLower(strings.TrimSpace(query))
	normalizedFilter := domain.RuleSet(strings.TrimSpace(string(ruleSetFilter)))

	type roomEntry struct {
		item      OnlineRoomItem
		createdAt time.Time
	}
	entries := make([]roomEntry, 0)
	for _, room := range s.rooms {
		if room == nil || room.Solo || room.Status != domain.RoomStatusWaiting {
			continue
		}
		effectiveRule := domain.NormalizeRuleSet(room.RuleSet)
		if normalizedFilter != "" && effectiveRule != normalizedFilter {
			continue
		}
		seatCount := 0
		ownerNickname := ""
		ownerAvatar := ""
		ownerLevel := 0
		for _, seat := range room.Seats {
			if seat.PlayerID == "" {
				continue
			}
			seatCount++
			if seat.Owner || seat.PlayerID == room.OwnerPlayerID {
				ownerNickname = seat.Nickname
				ownerAvatar = seat.Avatar
				ownerLevel = seat.Level
			}
		}
		if seatCount == 0 {
			continue
		}
		displayCode := room.JoinCode
		if displayCode == "" {
			displayCode = room.RoomCode
		}
		if trimmedQuery != "" {
			if !strings.Contains(strings.ToLower(displayCode), trimmedQuery) &&
				!strings.Contains(strings.ToLower(room.RoomCode), trimmedQuery) &&
				!strings.Contains(strings.ToLower(ownerNickname), trimmedQuery) {
				continue
			}
		}
		entries = append(entries, roomEntry{
			item: OnlineRoomItem{
				RoomCode:      room.RoomCode,
				JoinCode:      displayCode,
				OwnerNickname: ownerNickname,
				OwnerAvatar:   ownerAvatar,
				OwnerLevel:    ownerLevel,
				RuleSet:       effectiveRule,
				TotalRounds:   room.TotalRounds,
				SeatCount:     seatCount,
				MaxSeats:      len(room.Seats),
				Status:        room.Status,
				HasPassword:   room.PasswordHash != "" || room.HasPassword,
				CreatedAt:     room.CreatedAt.UTC().Format(time.RFC3339),
			},
			createdAt: room.CreatedAt,
		})
	}

	sort.Slice(entries, func(i, j int) bool {
		iFull := entries[i].item.SeatCount >= entries[i].item.MaxSeats
		jFull := entries[j].item.SeatCount >= entries[j].item.MaxSeats
		if iFull != jFull {
			return !iFull
		}
		if !entries[i].createdAt.Equal(entries[j].createdAt) {
			return entries[i].createdAt.After(entries[j].createdAt)
		}
		return entries[i].item.RoomCode > entries[j].item.RoomCode
	})

	result := make([]OnlineRoomItem, 0, len(entries))
	for _, entry := range entries {
		result = append(result, entry.item)
	}
	return result
}

// ActiveRoomInfo 描述玩家当前未结束（候场或对局中）的可重连房间摘要。
type ActiveRoomInfo struct {
	RoomCode     string            `json:"roomCode"`
	JoinCode     string            `json:"joinCode,omitempty"`
	Status       domain.RoomStatus `json:"status"`
	RuleSet      domain.RuleSet    `json:"ruleSet"`
	Solo         bool              `json:"solo,omitempty"`
	CurrentRound int               `json:"currentRound"`
	TotalRounds  int               `json:"totalRounds"`
	SeatCount    int               `json:"seatCount"`
	PlayerID     string            `json:"playerId"`
	PlayerToken  string            `json:"playerToken"`
}

func isReconnectableRoomStatus(status domain.RoomStatus) bool {
	return status == domain.RoomStatusPlaying || status == domain.RoomStatusWaiting
}

func buildActiveRoomInfo(room *domain.Room, playerID string, playerToken string) *ActiveRoomInfo {
	seatCount := 0
	for _, seat := range room.Seats {
		if seat.PlayerID != "" {
			seatCount++
		}
	}
	return &ActiveRoomInfo{
		RoomCode:     room.RoomCode,
		JoinCode:     room.JoinCode,
		Status:       room.Status,
		RuleSet:      domain.NormalizeRuleSet(room.RuleSet),
		Solo:         room.Solo,
		CurrentRound: room.CurrentRound,
		TotalRounds:  room.TotalRounds,
		SeatCount:    seatCount,
		PlayerID:     playerID,
		PlayerToken:  playerToken,
	}
}

// FindActiveRoom 查找玩家当前未结束（waiting/playing）的可重连房间；优先按已登录账号反查，其次按本地会话凭证校验。
func (s *RoomService) FindActiveRoom(userID string, fallbackRoomCode string, fallbackPlayerToken string) (*ActiveRoomInfo, bool) {
	s.DismissExpiredRooms(time.Now())
	trimmedUserID := strings.TrimSpace(userID)
	if trimmedUserID != "" {
		var bestRoom *domain.Room
		var bestSeat domain.Seat
		for _, room := range s.rooms {
			if room == nil || !isReconnectableRoomStatus(room.Status) {
				continue
			}
			for _, seat := range room.Seats {
				if seat.PlayerID == "" || seat.UserID != trimmedUserID {
					continue
				}
				if bestRoom == nil ||
					(room.Status == domain.RoomStatusPlaying && bestRoom.Status != domain.RoomStatusPlaying) ||
					(room.Status == bestRoom.Status && (room.CreatedAt.After(bestRoom.CreatedAt) || (room.CreatedAt.Equal(bestRoom.CreatedAt) && room.RoomCode > bestRoom.RoomCode))) {
					bestRoom = room
					bestSeat = seat
				}
			}
		}
		if bestRoom != nil {
			token := s.sessions.Issue(bestSeat.PlayerID)
			return buildActiveRoomInfo(bestRoom, bestSeat.PlayerID, token), true
		}
	}

	trimmedCode := strings.TrimSpace(fallbackRoomCode)
	trimmedToken := strings.TrimSpace(fallbackPlayerToken)
	if trimmedCode == "" || trimmedToken == "" {
		return nil, false
	}
	playerID, ok := s.sessions.RestorePlayerID(trimmedToken)
	if !ok || playerID == "" {
		return nil, false
	}
	room, ok := s.resolveRoom(trimmedCode)
	if !ok || room == nil || !isReconnectableRoomStatus(room.Status) {
		return nil, false
	}
	for _, seat := range room.Seats {
		if seat.PlayerID == playerID {
			return buildActiveRoomInfo(room, playerID, trimmedToken), true
		}
	}
	return nil, false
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

// TransferOwnerByToken 允许当前房主将房主权限转让给房内另一位已入座玩家。
func (s *RoomService) TransferOwnerByToken(roomCode string, token string, targetSeatIndex int) (*domain.Room, error) {
	playerID, ok := s.sessions.RestorePlayerID(token)
	if !ok {
		return nil, fmt.Errorf("invalid token")
	}
	room, ok := s.resolveRoom(roomCode)
	if !ok {
		return nil, fmt.Errorf("room not found")
	}
	if room.Solo {
		return nil, fmt.Errorf("cannot transfer owner in solo room")
	}
	if room.Status != domain.RoomStatusWaiting && room.Status != domain.RoomStatusPlaying && room.Status != domain.RoomStatusFinished {
		return nil, fmt.Errorf("room is closed")
	}
	if room.OwnerPlayerID != playerID {
		return nil, fmt.Errorf("only owner can transfer ownership")
	}
	if targetSeatIndex < 0 || targetSeatIndex >= len(room.Seats) {
		return nil, fmt.Errorf("invalid seat index")
	}
	target := room.Seats[targetSeatIndex]
	if target.PlayerID == "" {
		return nil, fmt.Errorf("target seat is empty")
	}
	if target.IsBot {
		return nil, fmt.Errorf("cannot transfer ownership to bot")
	}
	if target.PlayerID == playerID {
		return nil, fmt.Errorf("cannot transfer ownership to self")
	}

	s.voteMu.Lock()
	if existing, ok := s.continueVotes[room.RoomCode]; ok && existing != nil && existing.Status == domain.ContinueVotePending {
		s.voteMu.Unlock()
		return nil, fmt.Errorf("continue vote in progress")
	}
	s.voteMu.Unlock()

	room.OwnerPlayerID = target.PlayerID
	for i := range room.Seats {
		room.Seats[i].Owner = room.Seats[i].PlayerID == target.PlayerID
	}
	if err := s.saveRoom(room); err != nil {
		return nil, err
	}
	s.broadcaster.PublishRoomSnapshot(room)
	if room.Status == domain.RoomStatusPlaying {
		if round := s.runtimes.GetOrCreate(room.RoomCode).SnapshotRound(); round != nil {
			timeout := s.runtimes.GetOrCreate(room.RoomCode).SnapshotTimeout()
			s.publishTableSnapshotWithTimeout(room, round, timeout)
		}
	}
	return room, nil
}

// FinishMatchEarlyByToken 允许房主在每小局结算阶段提前解散房间，结束整场对局并展示整场比分。
func (s *RoomService) FinishMatchEarlyByToken(roomCode string, token string) (domain.MatchSummary, error) {
	playerID, ok := s.sessions.RestorePlayerID(token)
	if !ok {
		return domain.MatchSummary{}, fmt.Errorf("invalid token")
	}
	room, ok := s.resolveRoom(roomCode)
	if !ok {
		return domain.MatchSummary{}, fmt.Errorf("room not found")
	}
	if room.OwnerPlayerID != playerID {
		return domain.MatchSummary{}, fmt.Errorf("only owner can finish match")
	}
	if room.Status != domain.RoomStatusPlaying {
		return domain.MatchSummary{}, fmt.Errorf("room not playing")
	}

	currentRound := s.runtimes.GetOrCreate(room.RoomCode).SnapshotRound()
	if currentRound == nil {
		return domain.MatchSummary{}, fmt.Errorf("round not found")
	}
	// 单人房允许玩家在牌局任意阶段随时结束牌局，不要求必须等到小局结算。
	if !room.Solo {
		if currentRound.Phase != domain.RoundPhaseSettling {
			return domain.MatchSummary{}, fmt.Errorf("round is not settled")
		}
		if currentRound.Result == nil {
			return domain.MatchSummary{}, fmt.Errorf("round result not found")
		}
	}
	if currentRound.Result != nil {
		if err := s.saveRoundResultOnce(room.RoomCode, currentRound); err != nil {
			return domain.MatchSummary{}, err
		}
	}

	s.lastRoundDealer[room.RoomCode] = nextDealerSeat(currentRound)
	s.lastActiveSeats[room.RoomCode] = append([]int(nil), currentRound.GetActiveSeatIndices()...)

	summary, err := s.buildMatchSummary(room, true)
	if err != nil {
		return domain.MatchSummary{}, err
	}
	if err := s.saveMatchSummary(room.RoomCode, summary); err != nil {
		return domain.MatchSummary{}, err
	}
	room.Status = domain.RoomStatusFinished
	s.stopTrusteeTimer(room.RoomCode)
	if err := s.saveRoom(room); err != nil {
		return domain.MatchSummary{}, err
	}
	s.runtimes.Delete(room.RoomCode)
	if err := s.deleteRoomRuntime(room.RoomCode); err != nil {
		return domain.MatchSummary{}, err
	}
	s.broadcaster.PublishRoomSnapshot(room)
	s.broadcaster.PublishMatchSummary(room.RoomCode, summary)
	return summary, nil
}

// GetContinueVote 返回指定房间当前的续局投票状态副本。
func (s *RoomService) GetContinueVote(roomCode string) *domain.ContinueVote {
	room, ok := s.resolveRoom(roomCode)
	if !ok || room.Status != domain.RoomStatusFinished {
		return nil
	}
	s.voteMu.Lock()
	defer s.voteMu.Unlock()
	return cloneContinueVote(s.continueVotes[room.RoomCode])
}

// ProposeContinueByToken 由房主在整场结束后发起续局（4/8/16 局），单人房直接生效，多人房需全员确认。
func (s *RoomService) ProposeContinueByToken(roomCode string, token string, addedRounds int) (*domain.ContinueVote, error) {
	if addedRounds != 4 && addedRounds != 8 && addedRounds != 16 {
		return nil, fmt.Errorf("invalid continue rounds")
	}
	playerID, ok := s.sessions.RestorePlayerID(token)
	if !ok {
		return nil, fmt.Errorf("invalid token")
	}
	room, ok := s.resolveRoom(roomCode)
	if !ok {
		return nil, fmt.Errorf("room not found")
	}
	if room.Status != domain.RoomStatusFinished {
		return nil, fmt.Errorf("room not finished")
	}
	if room.OwnerPlayerID != playerID {
		return nil, fmt.Errorf("only owner can propose continue")
	}

	proposerSeat := -1
	proposerName := ""
	for _, seat := range room.Seats {
		if seat.PlayerID == playerID {
			proposerSeat = seat.SeatIndex
			proposerName = seat.Nickname
			break
		}
	}
	if proposerSeat == -1 {
		return nil, fmt.Errorf("player not in room")
	}

	requiredSeats := make([]int, 0, len(room.Seats))
	for _, seat := range room.Seats {
		if seat.PlayerID != "" && !seat.IsBot {
			requiredSeats = append(requiredSeats, seat.SeatIndex)
		}
	}
	if len(requiredSeats) == 0 {
		return nil, fmt.Errorf("no players in room")
	}

	s.voteMu.Lock()
	if existing := s.continueVotes[room.RoomCode]; existing != nil && existing.Status == domain.ContinueVotePending {
		s.voteMu.Unlock()
		return nil, fmt.Errorf("continue vote already pending")
	}
	s.stopContinueVoteTimerLocked(room.RoomCode)
	s.nextVoteSeq++
	voteID := fmt.Sprintf("cv_%d_%d", time.Now().UnixMilli(), s.nextVoteSeq)
	timeout := s.continueVoteTimeout
	if timeout <= 0 {
		timeout = defaultContinueVoteTimeout
	}
	vote := &domain.ContinueVote{
		VoteID:        voteID,
		RoomCode:      room.RoomCode,
		ProposerSeat:  proposerSeat,
		ProposerName:  proposerName,
		AddedRounds:   addedRounds,
		Status:        domain.ContinueVotePending,
		RequiredSeats: append([]int(nil), requiredSeats...),
		Decisions: map[int]string{
			proposerSeat: "agree",
		},
		ExpiresAt: time.Now().Add(timeout).UTC().Format(time.RFC3339),
	}

	if allSeatsAgreed(vote) {
		vote.Status = domain.ContinueVoteApproved
		approvedSnapshot := cloneContinueVote(vote)
		delete(s.continueVotes, room.RoomCode)
		s.voteMu.Unlock()

		s.broadcaster.PublishContinueVote(room.RoomCode, approvedSnapshot)
		if _, err := s.startContinuedMatch(room, addedRounds); err != nil {
			return nil, err
		}
		return approvedSnapshot, nil
	}

	s.continueVotes[room.RoomCode] = vote
	targetRoomCode := room.RoomCode
	s.continueVoteTimers[targetRoomCode] = time.AfterFunc(timeout, func() {
		s.expireContinueVote(targetRoomCode, voteID)
	})
	snapshot := cloneContinueVote(vote)
	s.voteMu.Unlock()

	s.broadcaster.PublishContinueVote(room.RoomCode, snapshot)
	return snapshot, nil
}

// RespondContinueByToken 允许局内玩家对房主发起的续局提案表态（agree 或 reject）。
func (s *RoomService) RespondContinueByToken(roomCode string, token string, voteID string, decision string) (*domain.ContinueVote, error) {
	if decision != "agree" && decision != "reject" {
		return nil, fmt.Errorf("invalid decision")
	}
	playerID, ok := s.sessions.RestorePlayerID(token)
	if !ok {
		return nil, fmt.Errorf("invalid token")
	}
	room, ok := s.resolveRoom(roomCode)
	if !ok {
		return nil, fmt.Errorf("room not found")
	}
	if room.Status != domain.RoomStatusFinished {
		return nil, fmt.Errorf("room not finished")
	}

	seatIndex := -1
	seatNickname := ""
	for _, seat := range room.Seats {
		if seat.PlayerID == playerID {
			seatIndex = seat.SeatIndex
			seatNickname = seat.Nickname
			break
		}
	}
	if seatIndex == -1 {
		return nil, fmt.Errorf("player not in room")
	}

	s.voteMu.Lock()
	vote := s.continueVotes[room.RoomCode]
	if vote == nil || vote.Status != domain.ContinueVotePending {
		s.voteMu.Unlock()
		return nil, fmt.Errorf("no pending continue vote")
	}
	if voteID != "" && vote.VoteID != voteID {
		s.voteMu.Unlock()
		return nil, fmt.Errorf("stale continue vote")
	}
	if !containsInt(vote.RequiredSeats, seatIndex) {
		s.voteMu.Unlock()
		return nil, fmt.Errorf("player not required in vote")
	}

	vote.Decisions[seatIndex] = decision
	if decision == "reject" {
		vote.Status = domain.ContinueVoteRejected
		vote.RejectedByName = seatNickname
		s.stopContinueVoteTimerLocked(room.RoomCode)
		snapshot := cloneContinueVote(vote)
		s.voteMu.Unlock()

		s.broadcaster.PublishContinueVote(room.RoomCode, snapshot)
		return snapshot, nil
	}

	if allSeatsAgreed(vote) {
		vote.Status = domain.ContinueVoteApproved
		addedRounds := vote.AddedRounds
		s.stopContinueVoteTimerLocked(room.RoomCode)
		approvedSnapshot := cloneContinueVote(vote)
		delete(s.continueVotes, room.RoomCode)
		s.voteMu.Unlock()

		s.broadcaster.PublishContinueVote(room.RoomCode, approvedSnapshot)
		if _, err := s.startContinuedMatch(room, addedRounds); err != nil {
			return nil, err
		}
		return approvedSnapshot, nil
	}

	snapshot := cloneContinueVote(vote)
	s.voteMu.Unlock()

	s.broadcaster.PublishContinueVote(room.RoomCode, snapshot)
	return snapshot, nil
}

// LeaveFinishedRoomByToken 玩家在整场结束界面主动离场时，若存在待确认续局提案则立即取消并广播。
func (s *RoomService) LeaveFinishedRoomByToken(roomCode string, token string) error {
	playerID, ok := s.sessions.RestorePlayerID(token)
	if !ok {
		return fmt.Errorf("invalid token")
	}
	room, ok := s.resolveRoom(roomCode)
	if !ok {
		return nil
	}
	seatIndex := -1
	seatNickname := ""
	for _, seat := range room.Seats {
		if seat.PlayerID == playerID {
			seatIndex = seat.SeatIndex
			seatNickname = seat.Nickname
			break
		}
	}
	if seatIndex == -1 {
		return nil
	}
	if room.Solo {
		s.cleanupSoloRoomMemory(room.RoomCode)
		return nil
	}

	s.voteMu.Lock()
	vote := s.continueVotes[room.RoomCode]
	if vote == nil || vote.Status != domain.ContinueVotePending || !containsInt(vote.RequiredSeats, seatIndex) {
		s.voteMu.Unlock()
		return nil
	}
	vote.Decisions[seatIndex] = "reject"
	vote.Status = domain.ContinueVoteRejected
	vote.RejectedByName = seatNickname
	s.stopContinueVoteTimerLocked(room.RoomCode)
	snapshot := cloneContinueVote(vote)
	s.voteMu.Unlock()

	s.broadcaster.PublishContinueVote(room.RoomCode, snapshot)
	return nil
}

func (s *RoomService) expireContinueVote(roomCode string, voteID string) {
	s.voteMu.Lock()
	vote := s.continueVotes[roomCode]
	if vote == nil || vote.VoteID != voteID || vote.Status != domain.ContinueVotePending {
		s.voteMu.Unlock()
		return
	}
	vote.Status = domain.ContinueVoteExpired
	s.stopContinueVoteTimerLocked(roomCode)
	snapshot := cloneContinueVote(vote)
	s.voteMu.Unlock()

	s.broadcaster.PublishContinueVote(roomCode, snapshot)
}

func (s *RoomService) stopContinueVoteTimerLocked(roomCode string) {
	if timer, ok := s.continueVoteTimers[roomCode]; ok && timer != nil {
		timer.Stop()
	}
	delete(s.continueVoteTimers, roomCode)
}

func (s *RoomService) startContinuedMatch(room *domain.Room, addedRounds int) (*domain.RoundState, error) {
	if room == nil {
		return nil, fmt.Errorf("room not found")
	}
	activeSeats := append([]int(nil), s.lastActiveSeats[room.RoomCode]...)
	if len(activeSeats) == 0 {
		activeSeats = occupiedSeatIndices(room)
	}
	if len(activeSeats) == 0 {
		return nil, fmt.Errorf("no active players")
	}
	dealerSeatIndex, ok := s.lastRoundDealer[room.RoomCode]
	if !ok || !containsInt(activeSeats, dealerSeatIndex) {
		dealerSeatIndex = activeSeats[0]
	}

	nextRoundIndex := room.CurrentRound + 1
	nextRound := domain.NewRound(nextRoundIndex, dealerSeatIndex)
	nextRound.RuleSet = domain.NormalizeRuleSet(room.RuleSet)
	nextRound.RuleConfig = domain.NormalizeRuleConfig(room.RuleConfig)
	nextRound.SetActiveSeatIndices(activeSeats)
	if err := s.engine.StartRound(nextRound); err != nil {
		return nil, err
	}

	runtimeState := s.runtimes.GetOrCreate(room.RoomCode)
	runtimeState.SetTimeoutHandler(func(version int64) {
		_ = s.ProcessRoundTimeout(room.RoomCode, version)
	})
	runtimeState.SetCurrentRound(nextRound)
	if _, _, err := runtimeState.MutateCurrentRound(func(current *domain.RoundState) error {
		return nil
	}, s.nextTimeoutPlan); err != nil {
		return nil, err
	}

	room.TotalRounds = room.CurrentRound + addedRounds
	room.CurrentRound = nextRoundIndex
	room.Status = domain.RoomStatusPlaying
	delete(s.summaries, room.RoomCode)

	if err := s.saveRoom(room); err != nil {
		return nil, err
	}
	timeout := runtimeState.SnapshotTimeout()
	if err := s.saveRoomRuntime(room.RoomCode, nextRound, timeout); err != nil {
		return nil, err
	}
	if err := s.saveRoundOpening(room, nextRound); err != nil {
		return nil, err
	}
	s.broadcaster.PublishRoomSnapshot(room)
	s.publishTableSnapshotWithTimeout(room, nextRound, timeout)
	s.ScheduleTrusteeIfNeeded(room.RoomCode)
	return nextRound, nil
}

func allSeatsAgreed(vote *domain.ContinueVote) bool {
	if vote == nil || len(vote.RequiredSeats) == 0 {
		return false
	}
	for _, seat := range vote.RequiredSeats {
		if vote.Decisions[seat] != "agree" {
			return false
		}
	}
	return true
}

func containsInt(list []int, target int) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}

func cloneContinueVote(vote *domain.ContinueVote) *domain.ContinueVote {
	if vote == nil {
		return nil
	}
	copied := *vote
	copied.RequiredSeats = append([]int(nil), vote.RequiredSeats...)
	copied.Decisions = make(map[int]string, len(vote.Decisions))
	for k, v := range vote.Decisions {
		copied.Decisions[k] = v
	}
	return &copied
}

func nextDealerSeat(currentRound *domain.RoundState) int {
	if currentRound == nil {
		return 0
	}
	dealerSeatIndex := currentRound.DealerSeatIndex
	if currentRound.Result != nil {
		if len(currentRound.Result.WinnerSeats) > 1 && currentRound.Result.WinType == "discard_hu" {
			dealerSeatIndex = currentRound.Result.SourceSeat
		} else if len(currentRound.Result.WinnerSeats) > 0 {
			dealerSeatIndex = currentRound.Result.WinnerSeats[0]
		}
	}
	return dealerSeatIndex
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
		if room.Solo && !room.Seats[i].IsBot {
			if online {
				room.OwnerOfflineAt = time.Time{}
				room.LastActiveAt = time.Now()
			} else {
				room.OwnerOfflineAt = time.Now()
			}
		}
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
	delete(s.savedRoundIndices, roomCode)
	delete(s.lastRoundDealer, roomCode)
	delete(s.lastActiveSeats, roomCode)
	s.voteMu.Lock()
	s.stopContinueVoteTimerLocked(roomCode)
	delete(s.continueVotes, roomCode)
	s.voteMu.Unlock()
	s.stopTrusteeTimer(roomCode)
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

func isRoomExpired(room *domain.Room, now time.Time) bool {
	if room == nil || room.CreatedAt.IsZero() {
		return false
	}
	switch room.Status {
	case domain.RoomStatusWaiting, domain.RoomStatusPlaying, domain.RoomStatusFinished:
		return now.Sub(room.CreatedAt) > roomOpenLimit
	default:
		return false
	}
}

// DismissExpiredRooms 解散创建超过 24 小时且仍未关闭的房间（涵盖 waiting / playing / finished），
// 并自动回收断线超 10 分钟或空闲超 30 分钟的单人内存房。
func (s *RoomService) DismissExpiredRooms(now time.Time) {
	expired := make([]string, 0)
	expiredSolo := make([]string, 0)
	for roomCode, room := range s.rooms {
		if room != nil && room.Solo {
			if isSoloRoomExpired(room, now) {
				expiredSolo = append(expiredSolo, roomCode)
			}
			continue
		}
		if !isRoomExpired(room, now) {
			continue
		}
		expired = append(expired, roomCode)
	}
	for _, roomCode := range expiredSolo {
		s.cleanupSoloRoomMemory(roomCode)
		s.broadcaster.PublishRoomDismissed(roomCode)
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
	delete(s.savedRoundIndices, roomCode)
	delete(s.lastRoundDealer, roomCode)
	delete(s.lastActiveSeats, roomCode)
	s.voteMu.Lock()
	s.stopContinueVoteTimerLocked(roomCode)
	delete(s.continueVotes, roomCode)
	s.voteMu.Unlock()
	s.stopTrusteeTimer(roomCode)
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
	if room.Paused {
		return nil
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
	s.publishDetectedTableEffect(room, before, round, -1, PlayerActionInput{})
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
	s.publishDetectedTableEffect(room, before, updatedRound, seatIndex, input)
	s.publishTableSnapshotWithTimeout(room, updatedRound, timeout)
	return updatedRound, timeout, nil
}

// grantRoundExpIfSettled 在小局首次进入结算阶段时为登录玩家发放经验（游玩 +1，胡牌额外 +1）。
func (s *RoomService) grantRoundExpIfSettled(room *domain.Room, round *domain.RoundState) {
	if s.auth == nil || room == nil || room.Solo || round == nil || round.Phase != domain.RoundPhaseSettling || round.Result == nil || round.ExpGranted {
		return
	}
	round.ExpGranted = true

	winnerSet := map[int]bool{}
	for _, seatIdx := range round.Result.WinnerSeats {
		winnerSet[seatIdx] = true
	}
	isDrawRound := round.Result.WinType == "draw" || len(round.Result.WinnerSeats) == 0
	isZimoRound := round.Result.WinType == "self_draw_hu" || round.Result.PaymentType == "zimo"
	isDianpaoRound := round.Result.WinType == "discard_hu" && !isDrawRound

	if room.RoomCode != "" {
		if prevSeat, ok := s.dealerStreakSeat[room.RoomCode]; ok && prevSeat == round.DealerSeatIndex {
			s.dealerStreakCount[room.RoomCode]++
		} else {
			s.dealerStreakSeat[room.RoomCode] = round.DealerSeatIndex
			s.dealerStreakCount[room.RoomCode] = 1
		}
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
		won := winnerSet[seatIdx]
		triggers := make([]string, 0, 3)
		if won {
			switch round.Result.AppliedMultiplierReason {
			case "four_hongzhong":
				triggers = append(triggers, "four_hongzhong")
			case "no_hongzhong":
				triggers = append(triggers, "pure_no_wild")
			case "gang_shang_hua":
				triggers = append(triggers, "gang_bloom")
			}
			if len(round.Result.WinnerSeats) >= 2 {
				triggers = append(triggers, "multi_hu")
			}
			if len(round.Result.BonusHitTiles) >= 6 {
				triggers = append(triggers, "bird_radar")
			}
		}
		if seatIdx == round.DealerSeatIndex && s.dealerStreakCount[room.RoomCode] >= 3 {
			triggers = append(triggers, "dealer_weld")
		}
		stats := RoundStatsInput{
			WonHu:          won,
			IsZimo:         won && isZimoRound,
			IsDianpao:      isDianpaoRound && round.Result.SourceSeat == seatIdx && !won,
			IsDrawRound:    isDrawRound,
			HongzhongCount: countSeatHongzhong(round.Hands[seatIdx]),
			LegendTriggers: triggers,
		}
		reward, ok, err := s.auth.GrantRoundExpWithStats(seat.UserID, seatIdx, stats)
		if err != nil || !ok {
			continue
		}
		rewards = append(rewards, reward)
		if room.Seats[seatIdx].Level != reward.LevelAfter || room.Seats[seatIdx].Title != reward.TitleAfter {
			room.Seats[seatIdx].Level = reward.LevelAfter
			room.Seats[seatIdx].Title = reward.TitleAfter
			roomUpdated = true
		}
		if freshUser, ok := s.auth.GetUserByID(seat.UserID); ok {
			topBadges, totalCount := domain.TopSeatBadges(freshUser.Achievements, 4)
			if room.Seats[seatIdx].BadgeCount != totalCount || len(reward.NewAchievements) > 0 {
				room.Seats[seatIdx].Badges = topBadges
				room.Seats[seatIdx].BadgeCount = totalCount
				roomUpdated = true
			}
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
	round.RuleConfig = domain.NormalizeRuleConfig(room.RuleConfig)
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
	s.ScheduleTrusteeIfNeeded(roomCode)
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
	if err := s.saveRoundResultOnce(roomCode, currentRound); err != nil {
		return nil, err
	}

	nextRoundIndex := room.CurrentRound + 1
	if nextRoundIndex > room.TotalRounds {
		s.lastRoundDealer[roomCode] = nextDealerSeat(currentRound)
		s.lastActiveSeats[roomCode] = append([]int(nil), currentRound.GetActiveSeatIndices()...)
		summary, err := s.buildMatchSummary(room, false)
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
		s.runtimes.Delete(roomCode)
		if err := s.deleteRoomRuntime(roomCode); err != nil {
			return nil, err
		}
		s.broadcaster.PublishRoomSnapshot(room)
		s.broadcaster.PublishMatchSummary(room.RoomCode, summary)
		return nil, nil
	}

	dealerSeatIndex := nextDealerSeat(currentRound)

	nextRound := domain.NewRound(nextRoundIndex, dealerSeatIndex)
	nextRound.RuleSet = domain.NormalizeRuleSet(room.RuleSet)
	nextRound.RuleConfig = domain.NormalizeRuleConfig(room.RuleConfig)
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
	s.ScheduleTrusteeIfNeeded(room.RoomCode)
	return nextRound, nil
}

func (s *RoomService) saveRoom(room *domain.Room) error {
	if s.repo == nil || room == nil || room.Solo {
		return nil
	}
	payload, err := json.Marshal(room.Seats)
	if err != nil {
		return err
	}
	ruleConfigJSON, err := json.Marshal(domain.NormalizeRuleConfig(room.RuleConfig))
	if err != nil {
		return err
	}
	var joinCode *string
	if room.JoinCode != "" {
		code := room.JoinCode
		joinCode = &code
	}
	return s.repo.SaveRoom(store.RoomModel{
		RoomCode:       room.RoomCode,
		JoinCode:       joinCode,
		OwnerPlayerID:  room.OwnerPlayerID,
		TotalRounds:    room.TotalRounds,
		CurrentRound:   room.CurrentRound,
		Status:         string(room.Status),
		Solo:           room.Solo,
		RuleSet:        string(domain.NormalizeRuleSet(room.RuleSet)),
		RuleConfigJSON: ruleConfigJSON,
		PasswordHash:   room.PasswordHash,
		SeatsJSON:      payload,
	})
}

// saveRoomRuntime 将当前进行中小局与超时快照持久化保存。
func (s *RoomService) saveRoomRuntime(roomCode string, round *domain.RoundState, timeout runtime.TimeoutSnapshot) error {
	if s.repo == nil || round == nil || s.isSoloRoom(roomCode) {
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
	if s.repo == nil || s.isSoloRoom(roomCode) {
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
		HasPassword:   model.PasswordHash != "",
		PasswordHash:  model.PasswordHash,
		CreatedAt:     model.CreatedAt,
	}
	if model.JoinCode != nil {
		room.JoinCode = *model.JoinCode
	}
	if len(model.RuleConfigJSON) > 0 {
		var cfg domain.RoomRuleConfig
		if err := json.Unmarshal(model.RuleConfigJSON, &cfg); err == nil {
			room.RuleConfig = domain.NormalizeRuleConfig(cfg)
		}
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

// saveRoundResultOnce 幂等保存指定小局的结算结果，避免提前结束或重复提交导致重复计分。
func (s *RoomService) saveRoundResultOnce(roomCode string, round *domain.RoundState) error {
	if round == nil || round.Result == nil {
		return nil
	}
	if s.savedRoundIndices == nil {
		s.savedRoundIndices = map[string]map[int]bool{}
	}
	if s.savedRoundIndices[roomCode] == nil {
		s.savedRoundIndices[roomCode] = map[int]bool{}
	}
	if s.savedRoundIndices[roomCode][round.RoundIndex] {
		return nil
	}
	if err := s.saveRoundResult(roomCode, round); err != nil {
		return err
	}
	s.savedRoundIndices[roomCode][round.RoundIndex] = true
	return nil
}

// saveRoundResult 将当前已结算小局结果持久化保存。
func (s *RoomService) saveRoundResult(roomCode string, round *domain.RoundState) error {
	if round == nil || round.Result == nil {
		return nil
	}
	s.roundResults[roomCode] = append(s.roundResults[roomCode], *round.Result)
	if s.repo == nil || s.isSoloRoom(roomCode) {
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
	if s.repo == nil || s.isSoloRoom(roomCode) {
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
func (s *RoomService) buildMatchSummary(room *domain.Room, endedEarlyFlag ...bool) (domain.MatchSummary, error) {
	endedEarly := len(endedEarlyFlag) > 0 && endedEarlyFlag[0]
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

	return domain.MatchSummary{
		Rankings:        rankings,
		EndedEarly:      endedEarly,
		CompletedRounds: room.CurrentRound,
		TotalRounds:     room.TotalRounds,
	}, nil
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
	s.ScheduleTrusteeIfNeeded(room.RoomCode)
}

func (s *RoomService) publishDetectedTableEffect(
	room *domain.Room,
	before *domain.RoundState,
	after *domain.RoundState,
	actorSeat int,
	input PlayerActionInput,
) {
	effect, ok := buildDetectedTableEffect(room, before, after, actorSeat, input)
	if !ok {
		return
	}
	s.broadcaster.PublishTableEffect(room.RoomCode, effect)
}

func buildDetectedTableEffect(
	room *domain.Room,
	before *domain.RoundState,
	after *domain.RoundState,
	actorSeat int,
	input PlayerActionInput,
) (domain.TableEffect, bool) {
	if room == nil || after == nil {
		return domain.TableEffect{}, false
	}
	newID := func(kind domain.TableEffectKind, seat int) string {
		return fmt.Sprintf("fx-%s-%d-%d", kind, seat, time.Now().UnixNano())
	}
	fillActor := func(effect *domain.TableEffect, seatIdx int) {
		effect.ActorSeat = seatIdx
		if seatIdx >= 0 && seatIdx < len(room.Seats) {
			seat := room.Seats[seatIdx]
			effect.ActorName = seat.Nickname
			effect.ActorAvatar = seat.Avatar
			effect.ActorLevel = seat.Level
			effect.ActorTitle = seat.Title
		}
	}

	// 1. 胡牌（点炮 / 抢杠胡 / 自摸 / 杠上开花）
	if after.Phase == domain.RoundPhaseSettling && after.Result != nil && !after.Result.IsLiuju && len(after.Result.WinnerSeats) > 0 {
		if before != nil && before.Phase == domain.RoundPhaseSettling {
			return domain.TableEffect{}, false
		}
		res := after.Result
		winnerSeat := res.WinnerSeats[0]
		isZimo := res.WinType == "self_draw" || res.PaymentType == "zimo" || res.PaymentType == "gang_shang_hua"
		effect := domain.TableEffect{
			RoomCode:     room.RoomCode,
			Multiplier:   res.AppliedMultiplier,
			PatternLabel: res.AppliedMultiplierReason,
		}
		if effect.PatternLabel == "平胡" {
			effect.PatternLabel = ""
		}
		if isZimo {
			effect.Kind = domain.TableEffectZimo
			effect.ID = newID(domain.TableEffectZimo, winnerSeat)
			fillActor(&effect, winnerSeat)
			switch {
			case res.PaymentType == "gang_shang_hua":
				effect.SubLabel = "杠上开花"
			case after.IsHongzhong() && res.AppliedMultiplier >= 2:
				effect.SubLabel = "无红中自摸"
			}
			var winTile domain.Tile
			if winnerSeat >= 0 && winnerSeat < len(after.Hands) {
				winTile = after.Hands[winnerSeat].LatestDraw
			}
			if winTile == "" && before != nil && winnerSeat >= 0 && winnerSeat < len(before.Hands) {
				winTile = before.Hands[winnerSeat].LatestDraw
			}
			if winTile == "" {
				winTile = after.LatestDraw
			}
			effect.Tile = winTile.DisplayLabel()
			return effect, true
		}

		// 点炮 / 抢杠胡 / 一炮多响
		effect.Kind = domain.TableEffectDianpao
		effect.ID = newID(domain.TableEffectDianpao, winnerSeat)
		effect.ActorSeats = append([]int(nil), res.WinnerSeats...)
		fillActor(&effect, winnerSeat)
		src := res.SourceSeat
		effect.SourceSeat = &src
		if src >= 0 && src < len(room.Seats) {
			effect.SourceName = room.Seats[src].Nickname
		}
		switch {
		case res.PaymentType == "qiang_bugang":
			effect.SubLabel = "抢杠胡"
		case len(res.WinnerSeats) > 1:
			effect.SubLabel = "一炮多响"
		case res.PaymentType == "gang_hou_dianpao":
			effect.SubLabel = "杠后点炮"
		default:
			effect.SubLabel = "点炮胡"
		}
		if before != nil && before.ReactionWindow != nil && before.ReactionWindow.Tile != "" {
			effect.Tile = before.ReactionWindow.Tile.DisplayLabel()
		}
		return effect, true
	}

	// 2. 主动暗杠 / 补杠（立即生效、未进入抢杠窗口）
	if input.Action == domain.ActionAnKong && actorSeat >= 0 {
		effect := domain.TableEffect{
			ID:       newID(domain.TableEffectGang, actorSeat),
			RoomCode: room.RoomCode,
			Kind:     domain.TableEffectGang,
			SubLabel: "暗杠",
			Tile:     input.Tile.DisplayLabel(),
		}
		fillActor(&effect, actorSeat)
		return effect, true
	}
	if input.Action == domain.ActionBuKong && actorSeat >= 0 && after.Phase == domain.RoundPhaseActing {
		effect := domain.TableEffect{
			ID:       newID(domain.TableEffectGang, actorSeat),
			RoomCode: room.RoomCode,
			Kind:     domain.TableEffectGang,
			SubLabel: "补杠",
			Tile:     input.Tile.DisplayLabel(),
		}
		fillActor(&effect, actorSeat)
		return effect, true
	}

	// 3. 响应窗口解析完成的 碰 / 明杠 / 抢杠放行后的补杠
	if before != nil && before.Phase == domain.RoundPhaseResponding && before.ReactionWindow != nil && after.Phase == domain.RoundPhaseActing {
		window := before.ReactionWindow
		for i := range after.Hands {
			if len(after.Hands[i].Melds) > len(before.Hands[i].Melds) {
				added := after.Hands[i].Melds[len(after.Hands[i].Melds)-1]
				src := window.SourceSeatIndex
				effect := domain.TableEffect{
					RoomCode:   room.RoomCode,
					SourceSeat: &src,
					Tile:       window.Tile.DisplayLabel(),
				}
				if src >= 0 && src < len(room.Seats) {
					effect.SourceName = room.Seats[src].Nickname
				}
				if len(added) >= 4 {
					effect.Kind = domain.TableEffectGang
					effect.SubLabel = "明杠"
				} else {
					effect.Kind = domain.TableEffectPeng
					effect.SubLabel = "碰"
				}
				effect.ID = newID(effect.Kind, i)
				fillActor(&effect, i)
				return effect, true
			}
			// 检查已有碰牌是否被补杠扩为 4 张（抢补杠窗口全员过牌后生效）
			for m := 0; m < len(after.Hands[i].Melds) && m < len(before.Hands[i].Melds); m++ {
				if len(after.Hands[i].Melds[m]) > len(before.Hands[i].Melds[m]) {
					effect := domain.TableEffect{
						ID:       newID(domain.TableEffectGang, i),
						RoomCode: room.RoomCode,
						Kind:     domain.TableEffectGang,
						SubLabel: "补杠",
						Tile:     window.Tile.DisplayLabel(),
					}
					fillActor(&effect, i)
					return effect, true
				}
			}
		}
	}

	return domain.TableEffect{}, false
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
		return runtime.TimeoutPlan{TimeoutSeconds: round.EffectiveActingTimeoutSeconds(), TimeoutAction: runtime.TimeoutActionAutoDiscard}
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
