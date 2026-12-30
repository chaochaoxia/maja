package service

import (
	"fmt"
	"math/rand/v2"
	"time"

	"maja/internal/domain"
)

const (
	soloIdleExpiryDuration    = 30 * time.Minute
	soloOfflineExpiryDuration = 10 * time.Minute
	botDelayMinMs             = 620
	botDelayMaxMs             = 1280
)

// botSocialBroadcaster 是可选的牌桌人机聊天/互动道具广播接口（由 ws.Hub 实现）。
type botSocialBroadcaster interface {
	PublishBotChat(roomCode string, seatIndex int, nickname string, avatar string, text string)
	PublishBotProp(roomCode string, fromSeat int, fromName string, toSeat int, toName string, prop string)
}

type botPersona struct {
	Nickname string
	Avatar   string
	Level    int
	Title    string
}

// soloBotPersonas 定义单人模式专属的 4 位人机角色，每次开局从中随机不重复抽取。
var soloBotPersonas = []botPersona{
	{Nickname: "塞狗肥", Avatar: "avatar-1", Level: 4, Title: "已读乱胡王"},
	{Nickname: "油", Avatar: "avatar-3", Level: 5, Title: "暗中扣牌鼠"},
	{Nickname: "头家", Avatar: "avatar-4", Level: 7, Title: "牌桌土匪头"},
	{Nickname: "外省", Avatar: "avatar-6", Level: 3, Title: "见牌就碰怪"},
}

// botDialectPhrases 定义人机随机发送的专属方言快捷语。
var botDialectPhrases = []string{
	"嬲",
	"啦",
	"赢料",
	"哦是",
	"理吕",
	"呃哦",
	"输吕",
	"微浓",
	"物浪",
	"白事",
	"红事",
	"吕起",
	"我回去了",
	"我不玩了",
	"做法开始",
	"做法结束",
	"你要起家吗",
	"都被李总赢克",
}

var botPropPool = []string{"flower", "cheers", "clock", "slipper"}

// AddBotToSeatByToken 允许好友房房主在候场阶段往空座位补充一位人机（塞狗肥/油/头家/外省）。
func (s *RoomService) AddBotToSeatByToken(roomCode string, token string, seatIndex int, difficulty domain.BotDifficulty) (*domain.Room, error) {
	playerID, ok := s.sessions.RestorePlayerID(token)
	if !ok {
		return nil, fmt.Errorf("invalid token")
	}
	room, ok := s.resolveRoom(roomCode)
	if !ok {
		return nil, fmt.Errorf("room not found")
	}
	if room.Solo {
		return nil, fmt.Errorf("solo room manages bots automatically")
	}
	if room.Status != domain.RoomStatusWaiting {
		return nil, fmt.Errorf("room not waiting")
	}
	if room.OwnerPlayerID != playerID {
		return nil, fmt.Errorf("only owner can manage bots")
	}
	if seatIndex < 0 || seatIndex >= len(room.Seats) {
		return nil, fmt.Errorf("invalid seat index")
	}
	if room.Seats[seatIndex].PlayerID != "" {
		return nil, fmt.Errorf("seat already occupied")
	}

	if difficulty != "" {
		room.BotDifficulty = domain.NormalizeBotDifficulty(difficulty)
	} else if room.BotDifficulty == "" {
		room.BotDifficulty = domain.BotDifficultyNormal
	}

	usedNames := make(map[string]struct{}, len(room.Seats))
	for _, seat := range room.Seats {
		if seat.Nickname != "" {
			usedNames[seat.Nickname] = struct{}{}
		}
	}
	candidates := make([]botPersona, 0, len(soloBotPersonas))
	for _, p := range soloBotPersonas {
		if _, exists := usedNames[p.Nickname]; !exists {
			candidates = append(candidates, p)
		}
	}
	if len(candidates) == 0 {
		candidates = soloBotPersonas
	}
	persona := candidates[rand.IntN(len(candidates))]

	room.Seats[seatIndex] = domain.Seat{
		SeatIndex: seatIndex,
		PlayerID:  fmt.Sprintf("bot_%s_%d", room.RoomCode, seatIndex),
		Nickname:  persona.Nickname,
		Avatar:    persona.Avatar,
		Level:     persona.Level,
		Title:     persona.Title,
		Online:    true,
		IsBot:     true,
	}
	room.LastActiveAt = time.Now()
	if err := s.saveRoom(room); err != nil {
		return nil, err
	}
	s.broadcaster.PublishRoomSnapshot(room)
	return room, nil
}

// RemoveBotFromSeatByToken 允许好友房房主在候场阶段移除指定座位的人机（方便真人牌友加入）。
func (s *RoomService) RemoveBotFromSeatByToken(roomCode string, token string, seatIndex int) (*domain.Room, error) {
	playerID, ok := s.sessions.RestorePlayerID(token)
	if !ok {
		return nil, fmt.Errorf("invalid token")
	}
	room, ok := s.resolveRoom(roomCode)
	if !ok {
		return nil, fmt.Errorf("room not found")
	}
	if room.Solo {
		return nil, fmt.Errorf("solo room manages bots automatically")
	}
	if room.Status != domain.RoomStatusWaiting {
		return nil, fmt.Errorf("room not waiting")
	}
	if room.OwnerPlayerID != playerID {
		return nil, fmt.Errorf("only owner can manage bots")
	}
	if seatIndex < 0 || seatIndex >= len(room.Seats) {
		return nil, fmt.Errorf("invalid seat index")
	}
	if !room.Seats[seatIndex].IsBot {
		return nil, fmt.Errorf("target seat is not a bot")
	}

	room.Seats[seatIndex] = domain.Seat{SeatIndex: seatIndex}
	room.LastActiveAt = time.Now()
	if err := s.saveRoom(room); err != nil {
		return nil, err
	}
	s.broadcaster.PublishRoomSnapshot(room)
	return room, nil
}

// SetSoloRoomPausedByToken 暂停或恢复单人房的人机行动与倒计时（用于打开结束确认弹窗时冻结牌局）。
func (s *RoomService) SetSoloRoomPausedByToken(roomCode string, token string, paused bool) error {
	playerID, ok := s.sessions.RestorePlayerID(token)
	if !ok {
		return fmt.Errorf("invalid token")
	}
	room, ok := s.resolveRoom(roomCode)
	if !ok {
		return fmt.Errorf("room not found")
	}
	if !room.Solo {
		return fmt.Errorf("only solo room can be paused")
	}
	if room.OwnerPlayerID != playerID {
		return fmt.Errorf("only owner can pause solo room")
	}
	if room.Paused == paused {
		return nil
	}
	room.Paused = paused
	room.LastActiveAt = time.Now()
	if paused {
		s.stopTrusteeTimer(room.RoomCode)
	} else {
		s.ScheduleTrusteeIfNeeded(room.RoomCode)
	}
	return nil
}

func (s *RoomService) isSoloRoom(roomCode string) bool {
	if room, ok := s.rooms[roomCode]; ok && room != nil {
		return room.Solo
	}
	return false
}

// populateSoloBots 按指定数量（0 / 1 / 3）从 4 位专属人机角色中随机不重复入座。
func populateSoloBots(room *domain.Room, botCount int) {
	if room == nil || botCount <= 0 {
		return
	}
	if botCount > 3 {
		botCount = 3
	}
	// 2 人局时坐对家（座位 2）更有牌桌感；4 人局坐满 1/2/3。
	var targetSeats []int
	if botCount == 1 {
		targetSeats = []int{2}
	} else {
		targetSeats = []int{1, 2, 3}[:botCount]
	}

	perm := rand.Perm(len(soloBotPersonas))
	for i, seatIdx := range targetSeats {
		persona := soloBotPersonas[perm[i%len(soloBotPersonas)]]
		room.Seats[seatIdx] = domain.Seat{
			SeatIndex: seatIdx,
			PlayerID:  fmt.Sprintf("bot_%s_%d", room.RoomCode, seatIdx),
			Nickname:  persona.Nickname,
			Avatar:    persona.Avatar,
			Level:     persona.Level,
			Title:     persona.Title,
			Online:    true,
			IsBot:     true,
		}
	}
}

// cleanupPreviousSoloRoomsForOwner 确保同一玩家最多只占用 1 间单人房，避免重开堆积内存。
func (s *RoomService) cleanupPreviousSoloRoomsForOwner(userID string, nickname string) {
	toDelete := make([]string, 0)
	for code, room := range s.rooms {
		if room == nil || !room.Solo {
			continue
		}
		ownerSeat := room.Seats[0]
		if userID != "" && ownerSeat.UserID == userID {
			toDelete = append(toDelete, code)
			continue
		}
		if userID == "" && nickname != "" && ownerSeat.UserID == "" && ownerSeat.Nickname == nickname {
			toDelete = append(toDelete, code)
		}
	}
	for _, code := range toDelete {
		s.cleanupSoloRoomMemory(code)
	}
}

// cleanupSoloRoomMemory 彻底释放单人房占用的内存与定时器（不碰数据库）。
func (s *RoomService) cleanupSoloRoomMemory(roomCode string) {
	room, ok := s.rooms[roomCode]
	if ok && room != nil && room.JoinCode != "" {
		delete(s.joinCodes, room.JoinCode)
	}
	delete(s.rooms, roomCode)
	delete(s.roundResults, roomCode)
	delete(s.summaries, roomCode)
	delete(s.savedRoundIndices, roomCode)
	delete(s.lastRoundDealer, roomCode)
	delete(s.lastActiveSeats, roomCode)
	delete(s.dealerStreakSeat, roomCode)
	delete(s.dealerStreakCount, roomCode)
	s.voteMu.Lock()
	s.stopContinueVoteTimerLocked(roomCode)
	delete(s.continueVotes, roomCode)
	s.voteMu.Unlock()
	s.stopTrusteeTimer(roomCode)
	s.runtimes.Delete(roomCode)
}

func isSoloRoomExpired(room *domain.Room, now time.Time) bool {
	if room == nil || !room.Solo {
		return false
	}
	if isRoomExpired(room, now) {
		return true
	}
	if !room.OwnerOfflineAt.IsZero() && now.Sub(room.OwnerOfflineAt) >= soloOfflineExpiryDuration {
		return true
	}
	ref := room.LastActiveAt
	if ref.IsZero() {
		ref = room.CreatedAt
	}
	return !ref.IsZero() && now.Sub(ref) >= soloIdleExpiryDuration
}

// maybeTriggerBotBanter 在人机行动或结算时低概率触发方言快捷语或扔互动道具彩蛋（单人房与好友房补人机均生效）。
func (s *RoomService) maybeTriggerBotBanter(room *domain.Room, actorSeat int, action domain.ActionType, settled bool) {
	if room == nil || actorSeat < 0 || actorSeat >= len(room.Seats) {
		return
	}
	social, ok := s.broadcaster.(botSocialBroadcaster)
	if !ok {
		return
	}
	seat := room.Seats[actorSeat]
	if !seat.IsBot {
		return
	}

	chatChance := 7 // 普通出牌约 7% 概率发一句方言
	propChance := 0
	switch action {
	case domain.ActionHu:
		chatChance = 55
		propChance = 35
	case domain.ActionPong, domain.ActionMingKong, domain.ActionAnKong, domain.ActionBuKong:
		chatChance = 28
		propChance = 15
	}
	if settled && chatChance < 35 {
		chatChance = 35
	}

	if rand.IntN(100) < chatChance {
		phrase := botDialectPhrases[rand.IntN(len(botDialectPhrases))]
		social.PublishBotChat(room.RoomCode, actorSeat, seat.Nickname, seat.Avatar, phrase)
	}
	if propChance > 0 && rand.IntN(100) < propChance {
		humanTargets := make([]int, 0, len(room.Seats))
		for idx, candidate := range room.Seats {
			if idx != actorSeat && candidate.PlayerID != "" && !candidate.IsBot {
				humanTargets = append(humanTargets, idx)
			}
		}
		if len(humanTargets) > 0 {
			targetSeat := humanTargets[rand.IntN(len(humanTargets))]
			prop := botPropPool[rand.IntN(len(botPropPool))]
			social.PublishBotProp(room.RoomCode, actorSeat, seat.Nickname, targetSeat, room.Seats[targetSeat].Nickname, prop)
		}
	}
}
