package service

import (
	"encoding/json"
	"fmt"
	"maja/internal/domain"
	"maja/internal/store"
	"runtime"
	"sort"
	"strings"
	"time"
)

// AdminOverview 表示管理员后台实时总览数据。
type AdminOverview struct {
	WSConnections  int   `json:"wsConnections"`
	WSActiveRooms  int   `json:"wsActiveRooms"`
	ActiveRooms    int   `json:"activeRooms"`
	WaitingRooms   int   `json:"waitingRooms"`
	PlayingRooms   int   `json:"playingRooms"`
	FinishedRooms  int   `json:"finishedRooms"`
	SoloRooms      int   `json:"soloRooms"`
	ClassicRooms   int   `json:"classicRooms"`
	HongzhongRooms int   `json:"hongzhongRooms"`
	TotalUsers     int   `json:"totalUsers"`
	TodayNewUsers  int   `json:"todayNewUsers"`
	ActiveSessions int   `json:"activeSessions"`
	RecordedRounds int   `json:"recordedRounds"`
	UptimeSeconds  int64 `json:"uptimeSeconds"`
	Goroutines     int   `json:"goroutines"`
	MemoryAllocMB  int   `json:"memoryAllocMb"`
	MySQLConnected bool  `json:"mysqlConnected"`
}

// AdminRoomItem 表示后台房间列表中的单条房间记录。
type AdminRoomItem struct {
	RoomCode     string         `json:"roomCode"`
	JoinCode     string         `json:"joinCode"`
	Status       string         `json:"status"`
	RuleSet      domain.RuleSet `json:"ruleSet"`
	Solo         bool           `json:"solo"`
	HasPassword  bool           `json:"hasPassword"`
	TotalRounds  int            `json:"totalRounds"`
	CurrentRound int            `json:"currentRound"`
	SeatCount    int            `json:"seatCount"`
	OnlineCount  int            `json:"onlineCount"`
	OwnerName    string         `json:"ownerName"`
	Seats        [4]domain.Seat `json:"seats"`
	CreatedAt    string         `json:"createdAt,omitempty"`
}

// AdminReplayRoundInfo 表示某一间房内可回放的小局摘要。
type AdminReplayRoundInfo struct {
	RoomCode   string   `json:"roomCode"`
	JoinCode   string   `json:"joinCode,omitempty"`
	RoundIndex int      `json:"roundIndex"`
	RuleSet    string   `json:"ruleSet,omitempty"`
	Players    []string `json:"players"`
	CreatedAt  string   `json:"createdAt,omitempty"`
	WinnerLine string   `json:"winnerLine,omitempty"`
}

// AdminReplaySeatState 表示录像某一帧中某个座位的完整明牌状态（上帝视角）。
type AdminReplaySeatState struct {
	SeatIndex      int        `json:"seatIndex"`
	PlayerID       string     `json:"playerId,omitempty"`
	Nickname       string     `json:"nickname"`
	Avatar         string     `json:"avatar,omitempty"`
	Level          int        `json:"level,omitempty"`
	Title          string     `json:"title,omitempty"`
	ConcealedTiles []string   `json:"concealedTiles"`
	Melds          [][]string `json:"melds"`
	Discards       []string   `json:"discards"`
	LatestDraw     string     `json:"latestDraw,omitempty"`
}

// AdminReplayFrame 表示录像回放中的单个画面帧（第 0 帧为发牌开局态，之后每条日志对应一帧）。
type AdminReplayFrame struct {
	Step                 int                    `json:"step"`
	Seq                  int                    `json:"seq"`
	Timestamp            string                 `json:"timestamp,omitempty"`
	SeatIndex            int                    `json:"seatIndex"`
	Nickname             string                 `json:"nickname,omitempty"`
	Source               string                 `json:"source"`
	Action               string                 `json:"action"`
	Tile                 string                 `json:"tile,omitempty"`
	Accepted             bool                   `json:"accepted"`
	RejectReason         string                 `json:"rejectReason,omitempty"`
	Detail               string                 `json:"detail,omitempty"`
	Description          string                 `json:"description"`
	Phase                string                 `json:"phase"`
	DealerSeatIndex      int                    `json:"dealerSeatIndex"`
	CurrentTurnSeatIndex int                    `json:"currentTurnSeatIndex"`
	WallRemaining        int                    `json:"wallRemaining"`
	LastDiscardSeat      int                    `json:"lastDiscardSeat"`
	LastDiscardTile      string                 `json:"lastDiscardTile,omitempty"`
	Seats                []AdminReplaySeatState `json:"seats"`
}

// AdminReplayResultSummary 表示回放结束时的精简结算摘要。
type AdminReplayResultSummary struct {
	IsLiuju      bool           `json:"isLiuju"`
	WinType      string         `json:"winType,omitempty"`
	WinnerNames  []string       `json:"winnerNames,omitempty"`
	BonusTile    string         `json:"bonusTile,omitempty"`
	BonusTiles   []string       `json:"bonusTiles,omitempty"`
	Multiplier   int            `json:"multiplier,omitempty"`
	PatternLabel string         `json:"patternLabel,omitempty"`
	ScoreDeltas  map[string]int `json:"scoreDeltas,omitempty"`
}

// AdminRoundReplay 表示一小局完整的上帝视角录像回放数据。
type AdminRoundReplay struct {
	RoomCode      string                    `json:"roomCode"`
	JoinCode      string                    `json:"joinCode,omitempty"`
	RoundIndex    int                       `json:"roundIndex"`
	RuleSet       string                    `json:"ruleSet"`
	WildcardTile  string                    `json:"wildcardTile,omitempty"`
	CreatedAt     string                    `json:"createdAt,omitempty"`
	TotalFrames   int                       `json:"totalFrames"`
	RejectedCount int                       `json:"rejectedCount"`
	TimeoutCount  int                       `json:"timeoutCount"`
	Frames        []AdminReplayFrame        `json:"frames"`
	Result        *AdminReplayResultSummary `json:"result,omitempty"`
}

// AdminPagedRooms 表示分页后的房间列表响应。
type AdminPagedRooms struct {
	Items    []AdminRoomItem `json:"rooms"`
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"pageSize"`
}

// AdminPagedReplays 表示分页后的录像列表响应。
type AdminPagedReplays struct {
	Items    []AdminReplayRoundInfo `json:"replays"`
	Total    int                    `json:"total"`
	Page     int                    `json:"page"`
	PageSize int                    `json:"pageSize"`
}

// GetAdminOverview 汇总当前服务运行指标、房间分布与用户概览。
func (s *RoomService) GetAdminOverview(wsConnections int, wsActiveRooms int, startedAt time.Time) AdminOverview {
	var overview AdminOverview
	overview.WSConnections = wsConnections
	overview.WSActiveRooms = wsActiveRooms
	overview.MySQLConnected = s.repo != nil
	overview.Goroutines = runtime.NumGoroutine()
	if !startedAt.IsZero() {
		overview.UptimeSeconds = int64(time.Since(startedAt).Seconds())
	}

	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	overview.MemoryAllocMB = int(mem.Alloc / (1024 * 1024))

	for _, room := range s.rooms {
		if room == nil {
			continue
		}
		overview.ActiveRooms++
		switch room.Status {
		case domain.RoomStatusWaiting:
			overview.WaitingRooms++
		case domain.RoomStatusPlaying:
			overview.PlayingRooms++
		case domain.RoomStatusFinished:
			overview.FinishedRooms++
		}
		if room.Solo {
			overview.SoloRooms++
		}
		if domain.NormalizeRuleSet(room.RuleSet) == domain.RuleSetHongzhong {
			overview.HongzhongRooms++
		} else {
			overview.ClassicRooms++
		}
	}

	if s.auth != nil {
		users, todayNew := s.auth.ListUsersForAdmin("")
		overview.TotalUsers = len(users)
		overview.TodayNewUsers = todayNew
		overview.ActiveSessions = s.auth.ActiveSessionCount()
	}

	if s.repo != nil {
		if adminRepo, ok := s.repo.(store.AdminRepository); ok {
			if cnt, err := adminRepo.CountRoundOpenings(); err == nil {
				overview.RecordedRounds = int(cnt)
			}
		}
	} else {
		s.logMu.Lock()
		overview.RecordedRounds = len(s.openings)
		s.logMu.Unlock()
	}
	return overview
}

// AdminListRooms 返回后台可见的全部房间列表（含活跃、已结束、已解散/超时关闭），支持按状态与关键字筛选。
func (s *RoomService) AdminListRooms(statusFilter string, query string) []AdminRoomItem {
	status := strings.ToLower(strings.TrimSpace(statusFilter))
	q := strings.ToLower(strings.TrimSpace(query))

	// 先合并内存实时房间与数据库历史/已解散房间（内存态优先覆盖同 roomCode）。
	roomMap := make(map[string]*domain.Room, len(s.rooms))
	if s.repo != nil {
		var dbModels []store.RoomModel
		if adminRepo, ok := s.repo.(store.AdminRepository); ok {
			if list, err := adminRepo.ListAllRoomsIncludingDeleted(); err == nil {
				dbModels = list
			}
		} else if list, err := s.repo.ListRooms(); err == nil {
			dbModels = list
		}
		for _, m := range dbModels {
			var seats [4]domain.Seat
			_ = json.Unmarshal(m.SeatsJSON, &seats)
			jc := ""
			if m.JoinCode != nil {
				jc = *m.JoinCode
			}
			st := domain.RoomStatus(m.Status)
			if m.DeletedAt.Valid || st == "" {
				st = domain.RoomStatusClosed
			}
			roomMap[m.RoomCode] = &domain.Room{
				RoomCode:      m.RoomCode,
				JoinCode:      jc,
				OwnerPlayerID: m.OwnerPlayerID,
				TotalRounds:   m.TotalRounds,
				CurrentRound:  m.CurrentRound,
				Status:        st,
				Solo:          m.Solo,
				RuleSet:       domain.NormalizeRuleSet(domain.RuleSet(m.RuleSet)),
				HasPassword:   m.PasswordHash != "",
				PasswordHash:  m.PasswordHash,
				CreatedAt:     m.CreatedAt,
				Seats:         seats,
			}
		}
	}
	for code, room := range s.rooms {
		if room != nil {
			roomMap[code] = room
		}
	}

	items := make([]AdminRoomItem, 0, len(roomMap))
	for _, room := range roomMap {
		if room == nil {
			continue
		}
		if status != "" && string(room.Status) != status {
			continue
		}
		seatCount := 0
		onlineCount := 0
		ownerName := ""
		matchedPlayer := false
		for _, seat := range room.Seats {
			if seat.PlayerID == "" {
				continue
			}
			seatCount++
			if seat.Online && room.Status != domain.RoomStatusClosed {
				onlineCount++
			}
			if seat.Owner || seat.PlayerID == room.OwnerPlayerID {
				ownerName = seat.Nickname
			}
			if q != "" && strings.Contains(strings.ToLower(seat.Nickname), q) {
				matchedPlayer = true
			}
		}
		if q != "" {
			codeMatch := strings.Contains(strings.ToLower(room.RoomCode), q) ||
				strings.Contains(strings.ToLower(room.JoinCode), q)
			if !codeMatch && !matchedPlayer {
				continue
			}
		}
		createdAt := ""
		if !room.CreatedAt.IsZero() {
			createdAt = room.CreatedAt.Format(time.RFC3339)
		}
		items = append(items, AdminRoomItem{
			RoomCode:     room.RoomCode,
			JoinCode:     room.JoinCode,
			Status:       string(room.Status),
			RuleSet:      domain.NormalizeRuleSet(room.RuleSet),
			Solo:         room.Solo,
			HasPassword:  room.HasPassword || room.PasswordHash != "",
			TotalRounds:  room.TotalRounds,
			CurrentRound: room.CurrentRound,
			SeatCount:    seatCount,
			OnlineCount:  onlineCount,
			OwnerName:    ownerName,
			Seats:        room.Seats,
			CreatedAt:    createdAt,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Status != items[j].Status {
			return roomStatusWeight(items[i].Status) < roomStatusWeight(items[j].Status)
		}
		return items[i].CreatedAt > items[j].CreatedAt
	})
	return items
}

func roomStatusWeight(status string) int {
	switch status {
	case string(domain.RoomStatusPlaying):
		return 0
	case string(domain.RoomStatusWaiting):
		return 1
	case string(domain.RoomStatusFinished):
		return 2
	default:
		return 3
	}
}

// AdminDismissRoom 允许管理员强制解散任意房间并清理内存与广播通知。
func (s *RoomService) AdminDismissRoom(roomCode string) error {
	room, ok := s.resolveRoom(roomCode)
	if !ok {
		return fmt.Errorf("room not found")
	}
	return s.closeExpiredRoom(room.RoomCode)
}

// AdminFinishMatchEarly 允许管理员强制提前结束正在进行的对局并广播整场结算。
func (s *RoomService) AdminFinishMatchEarly(roomCode string) (domain.MatchSummary, error) {
	room, ok := s.resolveRoom(roomCode)
	if !ok {
		return domain.MatchSummary{}, fmt.Errorf("room not found")
	}
	if room.Status != domain.RoomStatusPlaying {
		return domain.MatchSummary{}, fmt.Errorf("room not playing")
	}
	if currentRound := s.runtimes.GetOrCreate(room.RoomCode).SnapshotRound(); currentRound != nil {
		if currentRound.Result != nil {
			_ = s.saveRoundResultOnce(room.RoomCode, currentRound)
		}
		s.lastRoundDealer[room.RoomCode] = currentRound.DealerSeatIndex
		if active := currentRound.GetActiveSeatIndices(); len(active) > 0 {
			s.lastActiveSeats[room.RoomCode] = active
		}
	}
	room.Status = domain.RoomStatusFinished
	s.runtimes.Delete(room.RoomCode)
	_ = s.deleteRoomRuntime(room.RoomCode)

	summary, err := s.buildMatchSummary(room, true)
	if err != nil {
		return domain.MatchSummary{}, err
	}
	s.summaries[room.RoomCode] = summary
	if err := s.saveMatchSummary(room.RoomCode, summary); err != nil {
		return domain.MatchSummary{}, err
	}
	if err := s.saveRoom(room); err != nil {
		return domain.MatchSummary{}, err
	}
	s.broadcaster.PublishRoomSnapshot(room)
	s.broadcaster.PublishMatchSummary(room.RoomCode, summary)
	return summary, nil
}

// AdminTransferOwner 允许管理员直接将房主权限移交给指定座位。
func (s *RoomService) AdminTransferOwner(roomCode string, targetSeatIndex int) (*domain.Room, error) {
	room, ok := s.resolveRoom(roomCode)
	if !ok {
		return nil, fmt.Errorf("room not found")
	}
	if targetSeatIndex < 0 || targetSeatIndex >= len(room.Seats) {
		return nil, fmt.Errorf("invalid seat index")
	}
	target := room.Seats[targetSeatIndex]
	if target.PlayerID == "" {
		return nil, fmt.Errorf("target seat is empty")
	}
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

// AdminClearRoomPassword 允许管理员清除房间密码，将其恢复为公开房。
func (s *RoomService) AdminClearRoomPassword(roomCode string) (*domain.Room, error) {
	room, ok := s.resolveRoom(roomCode)
	if !ok {
		return nil, fmt.Errorf("room not found")
	}
	room.PasswordHash = ""
	room.HasPassword = false
	if err := s.saveRoom(room); err != nil {
		return nil, err
	}
	s.broadcaster.PublishRoomSnapshot(room)
	return room, nil
}

// AdminSweepExpiredRooms 手动清理一次所有超时房间，返回清理的数量。
func (s *RoomService) AdminSweepExpiredRooms() int {
	now := time.Now()
	expired := make([]string, 0)
	for roomCode, room := range s.rooms {
		if isRoomExpired(room, now) {
			expired = append(expired, roomCode)
		}
	}
	cleaned := 0
	for _, roomCode := range expired {
		if err := s.closeExpiredRoom(roomCode); err == nil {
			cleaned++
		}
	}
	return cleaned
}

// AdminListReplays 返回可回放的小局列表（倒序），支持按房号或玩家昵称筛选。
func (s *RoomService) AdminListReplays(query string) []AdminReplayRoundInfo {
	q := strings.ToLower(strings.TrimSpace(query))

	type replayHeader struct {
		RoomCode   string
		RoundIndex int
		CreatedAt  time.Time
		Players    []string
		NameBySeat map[int]string
	}
	var headers []replayHeader

	var adminRepo store.AdminRepository
	if s.repo != nil {
		if typed, ok := s.repo.(store.AdminRepository); ok {
			adminRepo = typed
			if rows, err := adminRepo.ListAllRoundOpeningHeaders(200); err == nil {
				headers = make([]replayHeader, 0, len(rows))
				for _, row := range rows {
					var nicknames []string
					var seatIndices []int
					_ = json.Unmarshal(row.NicknamesJSON, &nicknames)
					_ = json.Unmarshal(row.SeatIndicesJSON, &seatIndices)
					nameBySeat := make(map[int]string, len(nicknames))
					players := make([]string, 0, len(nicknames))
					for i, name := range nicknames {
						if name != "" {
							players = append(players, name)
							if i < len(seatIndices) {
								nameBySeat[seatIndices[i]] = name
							}
						}
					}
					headers = append(headers, replayHeader{
						RoomCode:   row.RoomCode,
						RoundIndex: row.RoundIndex,
						CreatedAt:  row.CreatedAt,
						Players:    players,
						NameBySeat: nameBySeat,
					})
				}
			}
		}
	} else {
		var models []store.RoundOpeningModel
		s.logMu.Lock()
		for _, opening := range s.openings {
			models = append(models, opening)
		}
		s.logMu.Unlock()
		sort.Slice(models, func(i, j int) bool {
			if !models[i].CreatedAt.Equal(models[j].CreatedAt) {
				return models[i].CreatedAt.After(models[j].CreatedAt)
			}
			if models[i].RoomCode != models[j].RoomCode {
				return models[i].RoomCode > models[j].RoomCode
			}
			return models[i].RoundIndex > models[j].RoundIndex
		})
		headers = make([]replayHeader, 0, len(models))
		for _, m := range models {
			var seats []domain.Seat
			_ = json.Unmarshal(m.SeatsJSON, &seats)
			nameBySeat := make(map[int]string, len(seats))
			players := make([]string, 0, len(seats))
			for _, seat := range seats {
				if seat.Nickname != "" {
					players = append(players, seat.Nickname)
					nameBySeat[seat.SeatIndex] = seat.Nickname
				}
			}
			headers = append(headers, replayHeader{
				RoomCode:   m.RoomCode,
				RoundIndex: m.RoundIndex,
				CreatedAt:  m.CreatedAt,
				Players:    players,
				NameBySeat: nameBySeat,
			})
		}
	}

	// 收集去重后的 roomCode，用 1 次批量 IN 查询替代全表扫描和 N+1 查询。
	roomCodeSet := make(map[string]struct{}, len(headers))
	roomCodes := make([]string, 0, len(headers))
	for _, h := range headers {
		if _, exists := roomCodeSet[h.RoomCode]; !exists {
			roomCodeSet[h.RoomCode] = struct{}{}
			roomCodes = append(roomCodes, h.RoomCode)
		}
	}

	joinByRoom := map[string]string{}
	ruleByRoom := map[string]string{}
	if adminRepo != nil && len(roomCodes) > 0 {
		if metas, err := adminRepo.ListRoomMetaByCodes(roomCodes); err == nil {
			for _, rm := range metas {
				if rm.JoinCode != nil && *rm.JoinCode != "" {
					joinByRoom[rm.RoomCode] = *rm.JoinCode
				}
				if rm.RuleSet != "" {
					ruleByRoom[rm.RoomCode] = rm.RuleSet
				}
			}
		}
	}
	for code, room := range s.rooms {
		if room == nil {
			continue
		}
		if room.JoinCode != "" {
			joinByRoom[code] = room.JoinCode
		}
		ruleByRoom[code] = string(domain.NormalizeRuleSet(room.RuleSet))
	}

	resultsByKey := map[string]*domain.RoundResult{}
	if adminRepo != nil && len(roomCodes) > 0 {
		if resModels, err := adminRepo.ListRoundResultsByRoomCodes(roomCodes); err == nil {
			for _, rm := range resModels {
				var res domain.RoundResult
				if err := json.Unmarshal(rm.ResultJSON, &res); err == nil {
					copied := res
					resultsByKey[fmt.Sprintf("%s#%d", rm.RoomCode, rm.RoundIndex)] = &copied
				}
			}
		}
	} else {
		for code, list := range s.roundResults {
			for idx := range list {
				copied := list[idx]
				resultsByKey[fmt.Sprintf("%s#%d", code, idx+1)] = &copied
			}
		}
	}

	items := make([]AdminReplayRoundInfo, 0, len(headers))
	for _, h := range headers {
		matchedPlayer := false
		if q != "" {
			for _, p := range h.Players {
				if strings.Contains(strings.ToLower(p), q) {
					matchedPlayer = true
					break
				}
			}
		}

		joinCode := joinByRoom[h.RoomCode]
		ruleSet := ruleByRoom[h.RoomCode]
		if ruleSet == "" {
			ruleSet = string(domain.RuleSetClassic)
		}

		if q != "" {
			codeMatch := strings.Contains(strings.ToLower(h.RoomCode), q) ||
				strings.Contains(strings.ToLower(joinCode), q)
			if !codeMatch && !matchedPlayer {
				continue
			}
		}

		winnerLine := ""
		if res := resultsByKey[fmt.Sprintf("%s#%d", h.RoomCode, h.RoundIndex)]; res != nil {
			if res.IsLiuju {
				winnerLine = "流局"
			} else if len(res.WinnerSeats) > 0 {
				names := make([]string, 0, len(res.WinnerSeats))
				for _, ws := range res.WinnerSeats {
					if n := h.NameBySeat[ws]; n != "" {
						names = append(names, n)
					} else {
						names = append(names, fmt.Sprintf("座位 %d", ws+1))
					}
				}
				winnerLine = strings.Join(names, "、") + " 胡牌"
			}
		}

		createdAt := ""
		if !h.CreatedAt.IsZero() {
			createdAt = h.CreatedAt.Format(time.RFC3339)
		}
		items = append(items, AdminReplayRoundInfo{
			RoomCode:   h.RoomCode,
			JoinCode:   joinCode,
			RoundIndex: h.RoundIndex,
			RuleSet:    ruleSet,
			Players:    h.Players,
			CreatedAt:  createdAt,
			WinnerLine: winnerLine,
		})
	}
	return items
}

// BuildRoundReplay 基于开局快照与操作日志逐帧重演，生成上帝视角录像回放数据。
func (s *RoomService) BuildRoundReplay(roomCode string, roundIndex int) (AdminRoundReplay, error) {
	resolvedCode := roomCode
	resolvedJoinCode := ""
	if room, ok := s.resolveRoom(roomCode); ok {
		resolvedCode = room.RoomCode
		resolvedJoinCode = room.JoinCode
	} else if s.repo != nil {
		if adminRepo, ok := s.repo.(store.AdminRepository); ok {
			if metas, err := adminRepo.ListRoomMetaByCodes([]string{roomCode}); err == nil && len(metas) > 0 {
				resolvedCode = metas[0].RoomCode
				if metas[0].JoinCode != nil {
					resolvedJoinCode = *metas[0].JoinCode
				}
			}
		}
		if resolvedJoinCode == "" {
			if allRooms, err := s.repo.ListRooms(); err == nil {
				for _, rm := range allRooms {
					jc := ""
					if rm.JoinCode != nil {
						jc = *rm.JoinCode
					}
					if rm.RoomCode == roomCode || (jc != "" && jc == roomCode) {
						resolvedCode = rm.RoomCode
						resolvedJoinCode = jc
						break
					}
				}
			}
		}
	}
	opening, err := s.loadRoundOpening(resolvedCode, roundIndex)
	if err != nil {
		return AdminRoundReplay{}, fmt.Errorf("round replay not found")
	}
	actions, err := s.loadRoundActions(resolvedCode, roundIndex)
	if err != nil {
		return AdminRoundReplay{}, err
	}

	var round domain.RoundState
	if err := json.Unmarshal(opening.SnapshotJSON, &round); err != nil {
		return AdminRoundReplay{}, fmt.Errorf("invalid opening snapshot")
	}
	var openingSeats []domain.Seat
	_ = json.Unmarshal(opening.SeatsJSON, &openingSeats)

	seatMeta := make([]domain.Seat, 4)
	for i := 0; i < 4; i++ {
		seatMeta[i] = domain.Seat{SeatIndex: i}
	}
	for _, seat := range openingSeats {
		if seat.SeatIndex >= 0 && seat.SeatIndex < 4 {
			seatMeta[seat.SeatIndex] = seat
		}
	}

	stateSeats := make([]AdminReplaySeatState, 4)
	for i := 0; i < 4; i++ {
		concealed := make([]string, 0, len(round.Hands[i].ConcealedTiles))
		for _, t := range round.Hands[i].ConcealedTiles {
			concealed = append(concealed, t.DisplayLabel())
		}
		discards := make([]string, 0, len(round.Hands[i].DiscardedTiles))
		for _, t := range round.Hands[i].DiscardedTiles {
			discards = append(discards, t.DisplayLabel())
		}
		melds := make([][]string, 0, len(round.Hands[i].Melds))
		for _, grp := range round.Hands[i].Melds {
			row := make([]string, 0, len(grp))
			for _, t := range grp {
				row = append(row, t.DisplayLabel())
			}
			melds = append(melds, row)
		}
		nickname := seatMeta[i].Nickname
		if nickname == "" {
			nickname = fmt.Sprintf("座位 %d", i+1)
		}
		avatar := seatMeta[i].Avatar
		if avatar == "" && seatMeta[i].UserID != "" && s.auth != nil {
			if user, ok := s.auth.GetUserByID(seatMeta[i].UserID); ok {
				avatar = user.Avatar
			}
		}
		stateSeats[i] = AdminReplaySeatState{
			SeatIndex:      i,
			PlayerID:       seatMeta[i].PlayerID,
			Nickname:       nickname,
			Avatar:         avatar,
			Level:          seatMeta[i].Level,
			Title:          seatMeta[i].Title,
			ConcealedTiles: concealed,
			Melds:          melds,
			Discards:       discards,
			LatestDraw:     round.Hands[i].LatestDraw.DisplayLabel(),
		}
	}

	wallRemaining := len(round.Wall)
	currentTurn := round.CurrentTurnSeatIndex
	dealerSeat := round.DealerSeatIndex
	phase := string(round.Phase)
	lastDiscardSeat := -1
	lastDiscardTile := ""

	createdAt := ""
	if !opening.CreatedAt.IsZero() {
		createdAt = opening.CreatedAt.Format(time.RFC3339)
	}

	frames := make([]AdminReplayFrame, 0, len(actions)+1)
	frames = append(frames, AdminReplayFrame{
		Step:                 0,
		Seq:                  0,
		Timestamp:            createdAt,
		SeatIndex:            dealerSeat,
		Nickname:             stateSeats[clampSeat(dealerSeat)].Nickname,
		Source:               "system",
		Action:               "opening",
		Accepted:             true,
		Description:          fmt.Sprintf("开局发牌完成 · 庄家 %s", stateSeats[clampSeat(dealerSeat)].Nickname),
		Phase:                phase,
		DealerSeatIndex:      dealerSeat,
		CurrentTurnSeatIndex: currentTurn,
		WallRemaining:        wallRemaining,
		LastDiscardSeat:      lastDiscardSeat,
		LastDiscardTile:      lastDiscardTile,
		Seats:                cloneReplaySeats(stateSeats),
	})

	rejectedCount := 0
	timeoutCount := 0

	for idx, entry := range actions {
		if !entry.Accepted {
			rejectedCount++
		}
		if entry.Source == actionSourceTimeout {
			timeoutCount++
		}

		seat := entry.SeatIndex
		tileLabel := domain.Tile(entry.Tile).DisplayLabel()
		isPostHuBonusDraw := entry.Accepted && entry.Action == actionDraw && phase == string(domain.RoundPhaseSettling)
		if entry.Accepted {
			switch entry.Action {
			case actionDraw:
				if isPostHuBonusDraw {
					// 兼容历史录像：胡牌后紧跟的 draw 日志实际是扎鸟/翻码消耗牌墙，不加入玩家手牌。
					if wallRemaining > 0 {
						wallRemaining--
					}
				} else if seat >= 0 && seat < 4 && tileLabel != "" {
					stateSeats[seat].ConcealedTiles = append(stateSeats[seat].ConcealedTiles, tileLabel)
					stateSeats[seat].LatestDraw = tileLabel
					currentTurn = seat
					if wallRemaining > 0 {
						wallRemaining--
					}
					phase = string(domain.RoundPhaseActing)
				}
			case string(domain.ActionDiscard):
				if seat >= 0 && seat < 4 && tileLabel != "" {
					stateSeats[seat].ConcealedTiles = removeTileCopies(stateSeats[seat].ConcealedTiles, tileLabel, 1)
					stateSeats[seat].Discards = append(stateSeats[seat].Discards, tileLabel)
					stateSeats[seat].LatestDraw = ""
					lastDiscardSeat = seat
					lastDiscardTile = tileLabel
					currentTurn = seat
				}
			case string(domain.ActionPong):
				if seat >= 0 && seat < 4 && tileLabel != "" {
					stateSeats[seat].ConcealedTiles = removeTileCopies(stateSeats[seat].ConcealedTiles, tileLabel, 2)
					if lastDiscardSeat >= 0 && lastDiscardSeat < 4 {
						stateSeats[lastDiscardSeat].Discards = popLastMatchingTile(stateSeats[lastDiscardSeat].Discards, tileLabel)
					}
					stateSeats[seat].Melds = append(stateSeats[seat].Melds, []string{tileLabel, tileLabel, tileLabel})
					stateSeats[seat].LatestDraw = ""
					currentTurn = seat
					phase = string(domain.RoundPhaseActing)
				}
			case string(domain.ActionMingKong):
				if seat >= 0 && seat < 4 && tileLabel != "" {
					stateSeats[seat].ConcealedTiles = removeTileCopies(stateSeats[seat].ConcealedTiles, tileLabel, 3)
					if lastDiscardSeat >= 0 && lastDiscardSeat < 4 {
						stateSeats[lastDiscardSeat].Discards = popLastMatchingTile(stateSeats[lastDiscardSeat].Discards, tileLabel)
					}
					stateSeats[seat].Melds = append(stateSeats[seat].Melds, []string{tileLabel, tileLabel, tileLabel, tileLabel})
					stateSeats[seat].LatestDraw = ""
					currentTurn = seat
				}
			case string(domain.ActionAnKong):
				if seat >= 0 && seat < 4 && tileLabel != "" {
					stateSeats[seat].ConcealedTiles = removeTileCopies(stateSeats[seat].ConcealedTiles, tileLabel, 4)
					stateSeats[seat].Melds = append(stateSeats[seat].Melds, []string{tileLabel, tileLabel, tileLabel, tileLabel})
					stateSeats[seat].LatestDraw = ""
					currentTurn = seat
				}
			case string(domain.ActionBuKong):
				if seat >= 0 && seat < 4 && tileLabel != "" {
					stateSeats[seat].ConcealedTiles = removeTileCopies(stateSeats[seat].ConcealedTiles, tileLabel, 1)
					upgraded := false
					for mIdx := range stateSeats[seat].Melds {
						meld := stateSeats[seat].Melds[mIdx]
						if len(meld) == 3 && meld[0] == tileLabel {
							stateSeats[seat].Melds[mIdx] = append(meld, tileLabel)
							upgraded = true
							break
						}
					}
					if !upgraded {
						stateSeats[seat].Melds = append(stateSeats[seat].Melds, []string{tileLabel, tileLabel, tileLabel, tileLabel})
					}
					stateSeats[seat].LatestDraw = ""
					currentTurn = seat
				}
			case string(domain.ActionHu), actionSettle:
				phase = string(domain.RoundPhaseSettling)
				if seat >= 0 && seat < 4 {
					currentTurn = seat
				}
			}
		}

		ts := ""
		if !entry.CreatedAt.IsZero() {
			ts = entry.CreatedAt.Format(time.RFC3339)
		}
		nick := entry.Nickname
		if nick == "" && seat >= 0 && seat < 4 {
			nick = stateSeats[seat].Nickname
		}
		desc := describeReplayAction(nick, entry, tileLabel)
		if isPostHuBonusDraw {
			desc = fmt.Sprintf("扎鸟/翻码 %s", tileLabel)
		}
		frames = append(frames, AdminReplayFrame{
			Step:                 idx + 1,
			Seq:                  entry.Seq,
			Timestamp:            ts,
			SeatIndex:            seat,
			Nickname:             nick,
			Source:               entry.Source,
			Action:               entry.Action,
			Tile:                 tileLabel,
			Accepted:             entry.Accepted,
			RejectReason:         entry.RejectReason,
			Detail:               entry.Detail,
			Description:          desc,
			Phase:                phase,
			DealerSeatIndex:      dealerSeat,
			CurrentTurnSeatIndex: currentTurn,
			WallRemaining:        wallRemaining,
			LastDiscardSeat:      lastDiscardSeat,
			LastDiscardTile:      lastDiscardTile,
			Seats:                cloneReplaySeats(stateSeats),
		})
	}

	var resultSummary *AdminReplayResultSummary
	if res := s.findRoundResult(resolvedCode, roundIndex); res != nil {
		winners := make([]string, 0, len(res.WinnerSeats))
		for _, ws := range res.WinnerSeats {
			winners = append(winners, seatNameFromList(openingSeats, ws))
		}
		bonusTiles := make([]string, 0, len(res.BonusTiles))
		for _, bt := range res.BonusTiles {
			bonusTiles = append(bonusTiles, bt.DisplayLabel())
		}
		deltas := map[string]int{}
		for seatIdx, delta := range res.ScoreDeltas {
			deltas[seatNameFromList(openingSeats, seatIdx)] = delta
		}
		resultSummary = &AdminReplayResultSummary{
			IsLiuju:      res.IsLiuju,
			WinType:      res.WinType,
			WinnerNames:  winners,
			BonusTile:    res.BonusTile.DisplayLabel(),
			BonusTiles:   bonusTiles,
			Multiplier:   res.AppliedMultiplier,
			PatternLabel: res.AppliedMultiplierReason,
			ScoreDeltas:  deltas,
		}
	}

	wildcard := ""
	if domain.NormalizeRuleSet(round.RuleSet) == domain.RuleSetHongzhong {
		wildcard = "中"
	}

	return AdminRoundReplay{
		RoomCode:      resolvedCode,
		JoinCode:      resolvedJoinCode,
		RoundIndex:    roundIndex,
		RuleSet:       string(domain.NormalizeRuleSet(round.RuleSet)),
		WildcardTile:  wildcard,
		CreatedAt:     createdAt,
		TotalFrames:   len(frames),
		RejectedCount: rejectedCount,
		TimeoutCount:  timeoutCount,
		Frames:        frames,
		Result:        resultSummary,
	}, nil
}

func (s *RoomService) findRoundResult(roomCode string, roundIndex int) *domain.RoundResult {
	if list, ok := s.roundResults[roomCode]; ok {
		if roundIndex >= 1 && roundIndex <= len(list) {
			copied := list[roundIndex-1]
			return &copied
		}
	}
	if s.repo != nil {
		if models, err := s.repo.ListRoundResults(roomCode); err == nil {
			for _, model := range models {
				if model.RoundIndex == roundIndex {
					var res domain.RoundResult
					if err := json.Unmarshal(model.ResultJSON, &res); err == nil {
						return &res
					}
				}
			}
		}
	}
	return nil
}

func seatNameFromList(seats []domain.Seat, seatIndex int) string {
	for _, seat := range seats {
		if seat.SeatIndex == seatIndex && seat.Nickname != "" {
			return seat.Nickname
		}
	}
	return fmt.Sprintf("座位 %d", seatIndex+1)
}

func clampSeat(seat int) int {
	if seat < 0 || seat >= 4 {
		return 0
	}
	return seat
}

func cloneReplaySeats(src []AdminReplaySeatState) []AdminReplaySeatState {
	out := make([]AdminReplaySeatState, len(src))
	for i, seat := range src {
		melds := make([][]string, len(seat.Melds))
		for mIdx, grp := range seat.Melds {
			copiedGrp := make([]string, len(grp))
			copy(copiedGrp, grp)
			melds[mIdx] = copiedGrp
		}
		concealed := make([]string, len(seat.ConcealedTiles))
		copy(concealed, seat.ConcealedTiles)
		discards := make([]string, len(seat.Discards))
		copy(discards, seat.Discards)
		out[i] = AdminReplaySeatState{
			SeatIndex:      seat.SeatIndex,
			PlayerID:       seat.PlayerID,
			Nickname:       seat.Nickname,
			Avatar:         seat.Avatar,
			Level:          seat.Level,
			Title:          seat.Title,
			ConcealedTiles: concealed,
			Melds:          melds,
			Discards:       discards,
			LatestDraw:     seat.LatestDraw,
		}
	}
	return out
}

// PaginateAdminRooms 对房间列表执行分页切片并返回分页元数据。
func PaginateAdminRooms(all []AdminRoomItem, page int, pageSize int) AdminPagedRooms {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	total := len(all)
	start := (page - 1) * pageSize
	if start >= total {
		return AdminPagedRooms{Items: []AdminRoomItem{}, Total: total, Page: page, PageSize: pageSize}
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return AdminPagedRooms{Items: all[start:end], Total: total, Page: page, PageSize: pageSize}
}

// PaginateAdminReplays 对录像列表执行分页切片并返回分页元数据。
func PaginateAdminReplays(all []AdminReplayRoundInfo, page int, pageSize int) AdminPagedReplays {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	total := len(all)
	start := (page - 1) * pageSize
	if start >= total {
		return AdminPagedReplays{Items: []AdminReplayRoundInfo{}, Total: total, Page: page, PageSize: pageSize}
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return AdminPagedReplays{Items: all[start:end], Total: total, Page: page, PageSize: pageSize}
}

func removeTileCopies(tiles []string, target string, count int) []string {
	if count <= 0 || len(tiles) == 0 {
		return tiles
	}
	out := make([]string, 0, len(tiles))
	removed := 0
	for _, t := range tiles {
		if t == target && removed < count {
			removed++
			continue
		}
		out = append(out, t)
	}
	return out
}

func popLastMatchingTile(tiles []string, target string) []string {
	for i := len(tiles) - 1; i >= 0; i-- {
		if tiles[i] == target {
			return append(tiles[:i], tiles[i+1:]...)
		}
	}
	return tiles
}

func describeReplayAction(nickname string, entry store.RoundActionLogModel, tileLabel string) string {
	actor := nickname
	if actor == "" {
		actor = "系统"
	}
	prefix := ""
	if entry.Source == actionSourceTimeout {
		prefix = "[超时托管] "
	}
	actionName := map[string]string{
		actionDraw:                    "摸牌",
		string(domain.ActionDiscard):  "出牌",
		string(domain.ActionPong):     "碰",
		string(domain.ActionMingKong): "明杠",
		string(domain.ActionAnKong):   "暗杠",
		string(domain.ActionBuKong):   "补杠",
		string(domain.ActionHu):       "胡牌",
		string(domain.ActionPass):     "过",
		actionSettle:                  "本局结算",
	}[entry.Action]
	if actionName == "" {
		actionName = entry.Action
	}
	base := fmt.Sprintf("%s%s %s", prefix, actor, actionName)
	if tileLabel != "" {
		base += " " + tileLabel
	}
	if !entry.Accepted {
		if entry.RejectReason != "" {
			return base + "（被拒绝：" + entry.RejectReason + "）"
		}
		return base + "（被拒绝）"
	}
	if entry.Detail != "" {
		base += " · " + entry.Detail
	}
	return base
}
