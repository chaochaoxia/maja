package service

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"maja/internal/domain"
	"maja/internal/store"
)

const maxDMRunes = 240

// SocialPushHub 定义用户级实时推送接口（由 ws.UserHub 实现）。
type SocialPushHub interface {
	IsUserOnline(userID string) bool
	PushToUser(userID string, eventType string, data any)
}

// SocialService 管理好友关系、申请审批、私聊消息与实时房间邀请。
type SocialService struct {
	mu          sync.RWMutex
	auth        *AuthService
	rooms       *RoomService
	repo        store.SocialRepository
	pushHub     SocialPushHub
	friendships map[string]store.FriendshipModel // key: requesterID + ":" + addresseeID
	messages    []store.DirectMessageModel
	nextFSeq    uint
	nextMSeq    uint
}

// NewSocialService 创建好友与私聊服务（repo / pushHub 可选）。
func NewSocialService(auth *AuthService, rooms *RoomService, repo store.SocialRepository, pushHub SocialPushHub) *SocialService {
	return &SocialService{
		auth:        auth,
		rooms:       rooms,
		repo:        repo,
		pushHub:     pushHub,
		friendships: map[string]store.FriendshipModel{},
		messages:    []store.DirectMessageModel{},
		nextFSeq:    1,
		nextMSeq:    1,
	}
}

// RestoreFromRepository 从数据库恢复好友关系列表。
func (s *SocialService) RestoreFromRepository() error {
	if s.repo == nil {
		return nil
	}
	list, err := s.repo.ListAllFriendships()
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, item := range list {
		s.friendships[pairKey(item.RequesterID, item.AddresseeID)] = item
		if item.ID >= s.nextFSeq {
			s.nextFSeq = item.ID + 1
		}
	}
	return nil
}

func pairKey(a string, b string) string {
	return a + ":" + b
}

func (s *SocialService) isOnline(userID string) bool {
	if s.pushHub != nil && s.pushHub.IsUserOnline(userID) {
		return true
	}
	if s.rooms != nil {
		if info, ok := s.rooms.FindActiveRoom(userID, "", ""); ok && info != nil {
			return true
		}
	}
	return false
}

func (s *SocialService) userActivity(userID string) (inGame bool, inRoomCode string) {
	if s.rooms == nil || userID == "" {
		return false, ""
	}
	info, ok := s.rooms.FindActiveRoom(userID, "", "")
	if !ok || info == nil {
		return false, ""
	}
	code := info.JoinCode
	if code == "" {
		code = info.RoomCode
	}
	return info.Status == domain.RoomStatusPlaying, code
}

func (s *SocialService) relationLocked(viewerID string, targetID string) string {
	if viewerID == targetID {
		return "self"
	}
	if f, ok := s.friendships[pairKey(viewerID, targetID)]; ok {
		if f.Status == domain.FriendshipStatusAccepted {
			return "friend"
		}
		return "outgoing_pending"
	}
	if f, ok := s.friendships[pairKey(targetID, viewerID)]; ok {
		if f.Status == domain.FriendshipStatusAccepted {
			return "friend"
		}
		return "incoming_pending"
	}
	return "none"
}

// GetRelation 返回两个登录用户之间的好友关系。
func (s *SocialService) GetRelation(viewerID string, targetID string) string {
	if viewerID == "" || targetID == "" {
		return "none"
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.relationLocked(viewerID, targetID)
}

func (s *SocialService) buildFriendProfile(viewerID string, user domain.User) domain.FriendProfile {
	inGame, inRoomCode := s.userActivity(user.UserID)
	s.mu.RLock()
	rel := s.relationLocked(viewerID, user.UserID)
	s.mu.RUnlock()
	return domain.FriendProfile{
		UserID:     user.UserID,
		Username:   user.Username,
		FriendCode: user.FriendCode,
		Nickname:   user.Nickname,
		Avatar:     user.Avatar,
		Level:      user.Level,
		Title:      user.Title,
		Online:     s.isOnline(user.UserID),
		InGame:     inGame,
		InRoomCode: inRoomCode,
		Relation:   rel,
	}
}

// SearchUser 按 6 位好友号或登录账号精确查找注册用户（游客不可被搜索）。
func (s *SocialService) SearchUser(viewerID string, query string) (*domain.FriendProfile, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, fmt.Errorf("请输入好友号或账号")
	}
	user, ok := s.auth.FindUserByFriendCodeOrUsername(q)
	if !ok || user.Banned {
		return nil, fmt.Errorf("未找到该玩家，请核对好友号或账号")
	}
	profile := s.buildFriendProfile(viewerID, user)
	return &profile, nil
}

// SendFriendRequest 发送好友申请；若对方已发来申请则自动互加通过。
func (s *SocialService) SendFriendRequest(fromUserID string, targetUserID string) (autoAccepted bool, err error) {
	if fromUserID == "" || targetUserID == "" {
		return false, fmt.Errorf("无效的用户")
	}
	if fromUserID == targetUserID {
		return false, fmt.Errorf("不能添加自己为好友")
	}
	fromUser, ok := s.auth.GetUserByID(fromUserID)
	if !ok {
		return false, fmt.Errorf("用户不存在")
	}
	targetUser, ok := s.auth.GetUserByID(targetUserID)
	if !ok || targetUser.Banned {
		return false, fmt.Errorf("对方不是注册用户，无法添加好友")
	}

	s.mu.Lock()
	rel := s.relationLocked(fromUserID, targetUserID)
	switch rel {
	case "friend":
		s.mu.Unlock()
		return false, fmt.Errorf("你们已经是好友了")
	case "outgoing_pending":
		s.mu.Unlock()
		return false, fmt.Errorf("已发送好友申请，请等待对方确认")
	case "incoming_pending":
		// 对方已申请过，直接同意成为好友
		existing := s.friendships[pairKey(targetUserID, fromUserID)]
		existing.Status = domain.FriendshipStatusAccepted
		existing.UpdatedAt = time.Now()
		if s.repo != nil {
			saved, saveErr := s.repo.SaveFriendship(existing)
			if saveErr != nil {
				s.mu.Unlock()
				return false, saveErr
			}
			existing = saved
		}
		s.friendships[pairKey(targetUserID, fromUserID)] = existing
		s.mu.Unlock()
		if s.pushHub != nil {
			s.pushHub.PushToUser(targetUserID, "friend.accepted", s.buildFriendProfile(targetUserID, fromUser))
		}
		return true, nil
	}

	now := time.Now()
	model := store.FriendshipModel{
		RequesterID: fromUserID,
		AddresseeID: targetUserID,
		Status:      domain.FriendshipStatusPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if s.repo != nil {
		saved, saveErr := s.repo.SaveFriendship(model)
		if saveErr != nil {
			s.mu.Unlock()
			return false, saveErr
		}
		model = saved
	} else {
		model.ID = s.nextFSeq
		s.nextFSeq++
	}
	s.friendships[pairKey(fromUserID, targetUserID)] = model
	s.mu.Unlock()

	if s.pushHub != nil {
		s.pushHub.PushToUser(targetUserID, "friend.request", domain.FriendRequestItem{
			RequestID:  model.ID,
			FromUserID: fromUser.UserID,
			FriendCode: fromUser.FriendCode,
			Username:   fromUser.Username,
			Nickname:   fromUser.Nickname,
			Avatar:     fromUser.Avatar,
			Level:      fromUser.Level,
			Title:      fromUser.Title,
			Online:     true,
			CreatedAt:  model.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	return false, nil
}

// RespondFriendRequest 同意或拒绝收到的好友申请。
func (s *SocialService) RespondFriendRequest(userID string, fromUserID string, accept bool) error {
	s.mu.Lock()
	key := pairKey(fromUserID, userID)
	existing, ok := s.friendships[key]
	if !ok || existing.Status != domain.FriendshipStatusPending {
		s.mu.Unlock()
		return fmt.Errorf("该好友申请不存在或已处理")
	}

	if !accept {
		if s.repo != nil {
			if err := s.repo.DeleteFriendship(fromUserID, userID); err != nil {
				s.mu.Unlock()
				return err
			}
		}
		delete(s.friendships, key)
		s.mu.Unlock()
		return nil
	}

	existing.Status = domain.FriendshipStatusAccepted
	existing.UpdatedAt = time.Now()
	if s.repo != nil {
		saved, err := s.repo.SaveFriendship(existing)
		if err != nil {
			s.mu.Unlock()
			return err
		}
		existing = saved
	}
	s.friendships[key] = existing
	s.mu.Unlock()

	if s.pushHub != nil {
		if me, ok := s.auth.GetUserByID(userID); ok {
			s.pushHub.PushToUser(fromUserID, "friend.accepted", s.buildFriendProfile(fromUserID, me))
		}
	}
	return nil
}

// RemoveFriend 删除好友关系。
func (s *SocialService) RemoveFriend(userID string, friendID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k1 := pairKey(userID, friendID)
	k2 := pairKey(friendID, userID)
	if _, ok := s.friendships[k1]; ok {
		if s.repo != nil {
			_ = s.repo.DeleteFriendship(userID, friendID)
		}
		delete(s.friendships, k1)
	}
	if _, ok := s.friendships[k2]; ok {
		if s.repo != nil {
			_ = s.repo.DeleteFriendship(friendID, userID)
		}
		delete(s.friendships, k2)
	}
	return nil
}

// ListFriends 返回当前用户的好友列表（含在线状态、未读数、最近一条消息）与待处理申请列表。
func (s *SocialService) ListFriends(userID string) ([]domain.FriendProfile, []domain.FriendRequestItem) {
	friendIDs := make([]string, 0)
	incoming := make([]store.FriendshipModel, 0)

	s.mu.RLock()
	for _, f := range s.friendships {
		if f.Status == domain.FriendshipStatusAccepted {
			if f.RequesterID == userID {
				friendIDs = append(friendIDs, f.AddresseeID)
			} else if f.AddresseeID == userID {
				friendIDs = append(friendIDs, f.RequesterID)
			}
		} else if f.Status == domain.FriendshipStatusPending && f.AddresseeID == userID {
			incoming = append(incoming, f)
		}
	}
	s.mu.RUnlock()

	// 汇总最近私聊消息与未读数
	unreadByPeer := map[string]int{}
	lastMsgByPeer := map[string]store.DirectMessageModel{}
	var recent []store.DirectMessageModel
	if s.repo != nil {
		if rows, err := s.repo.ListRecentDirectMessagesForUser(userID, 300); err == nil {
			recent = rows
		}
	} else {
		s.mu.RLock()
		for i := len(s.messages) - 1; i >= 0; i-- {
			m := s.messages[i]
			if m.SenderID == userID || m.ReceiverID == userID {
				recent = append(recent, m)
			}
		}
		s.mu.RUnlock()
	}
	for _, m := range recent {
		peer := m.SenderID
		if peer == userID {
			peer = m.ReceiverID
		}
		if _, exists := lastMsgByPeer[peer]; !exists {
			lastMsgByPeer[peer] = m
		}
		if m.ReceiverID == userID && m.ReadAt == nil {
			unreadByPeer[peer]++
		}
	}

	friends := make([]domain.FriendProfile, 0, len(friendIDs))
	for _, fid := range friendIDs {
		user, ok := s.auth.GetUserByID(fid)
		if !ok || user.Banned {
			continue
		}
		p := s.buildFriendProfile(userID, user)
		p.Relation = "friend"
		p.UnreadCount = unreadByPeer[fid]
		if last, ok := lastMsgByPeer[fid]; ok {
			p.LastMessage = formatDMPreview(last)
			p.LastMessageAt = last.CreatedAt.UTC().Format(time.RFC3339)
		}
		friends = append(friends, p)
	}
	sort.Slice(friends, func(i, j int) bool {
		if friends[i].UnreadCount != friends[j].UnreadCount {
			return friends[i].UnreadCount > friends[j].UnreadCount
		}
		if friends[i].Online != friends[j].Online {
			return friends[i].Online
		}
		if friends[i].LastMessageAt != friends[j].LastMessageAt {
			return friends[i].LastMessageAt > friends[j].LastMessageAt
		}
		return friends[i].Nickname < friends[j].Nickname
	})

	requests := make([]domain.FriendRequestItem, 0, len(incoming))
	for _, req := range incoming {
		user, ok := s.auth.GetUserByID(req.RequesterID)
		if !ok || user.Banned {
			continue
		}
		requests = append(requests, domain.FriendRequestItem{
			RequestID:  req.ID,
			FromUserID: user.UserID,
			FriendCode: user.FriendCode,
			Username:   user.Username,
			Nickname:   user.Nickname,
			Avatar:     user.Avatar,
			Level:      user.Level,
			Title:      user.Title,
			Online:     s.isOnline(user.UserID),
			CreatedAt:  req.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	sort.Slice(requests, func(i, j int) bool {
		return requests[i].CreatedAt > requests[j].CreatedAt
	})
	return friends, requests
}

func formatDMPreview(m store.DirectMessageModel) string {
	switch m.MsgType {
	case domain.DMTypeVoice:
		sec := (m.AudioDurationMs + 500) / 1000
		if sec < 1 {
			sec = 1
		}
		return fmt.Sprintf("[语音 %d\"]", sec)
	case domain.DMTypeRoomInvite:
		return fmt.Sprintf("[牌局邀请] 房号 %s", m.JoinCode)
	default:
		return m.Content
	}
}

func toDomainDM(m store.DirectMessageModel) domain.DirectMessage {
	readAt := ""
	if m.ReadAt != nil && !m.ReadAt.IsZero() {
		readAt = m.ReadAt.UTC().Format(time.RFC3339)
	}
	return domain.DirectMessage{
		ID:              m.ID,
		SenderID:        m.SenderID,
		ReceiverID:      m.ReceiverID,
		MsgType:         m.MsgType,
		Content:         m.Content,
		AudioURL:        m.AudioURL,
		AudioDurationMs: m.AudioDurationMs,
		RoomCode:        m.RoomCode,
		JoinCode:        m.JoinCode,
		RuleSet:         domain.RuleSet(m.RuleSet),
		TotalRounds:     m.TotalRounds,
		ReadAt:          readAt,
		CreatedAt:       m.CreatedAt.UTC().Format(time.RFC3339),
	}
}

// SendDirectMessage 向好友发送文字或短语音私聊（严格要求双方互为注册好友）。
func (s *SocialService) SendDirectMessage(senderID string, receiverID string, msgType string, content string, audioURL string, audioDurationMs int) (domain.DirectMessage, error) {
	if s.GetRelation(senderID, receiverID) != "friend" {
		return domain.DirectMessage{}, fmt.Errorf("仅好友之间可发送私聊")
	}
	if _, ok := s.auth.GetUserByID(receiverID); !ok {
		return domain.DirectMessage{}, fmt.Errorf("对方不是注册用户")
	}

	now := time.Now()
	model := store.DirectMessageModel{
		SenderID:   senderID,
		ReceiverID: receiverID,
		CreatedAt:  now,
	}

	switch msgType {
	case domain.DMTypeVoice:
		cleanURL := strings.TrimSpace(audioURL)
		if !strings.HasPrefix(cleanURL, "/api/voice/files/") {
			return domain.DirectMessage{}, fmt.Errorf("无效的语音地址")
		}
		if audioDurationMs < 500 {
			audioDurationMs = 1000
		}
		if audioDurationMs > 12000 {
			audioDurationMs = 12000
		}
		sec := (audioDurationMs + 500) / 1000
		if sec < 1 {
			sec = 1
		}
		model.MsgType = domain.DMTypeVoice
		model.AudioURL = cleanURL
		model.AudioDurationMs = audioDurationMs
		model.Content = fmt.Sprintf("[语音 %d\"]", sec)
	default:
		trimmed := strings.TrimSpace(content)
		if trimmed == "" {
			return domain.DirectMessage{}, fmt.Errorf("消息内容不能为空")
		}
		if utf8.RuneCountInString(trimmed) > maxDMRunes {
			trimmed = string([]rune(trimmed)[:maxDMRunes])
		}
		model.MsgType = domain.DMTypeText
		model.Content = trimmed
	}

	saved, err := s.persistDirectMessage(model)
	if err != nil {
		return domain.DirectMessage{}, err
	}
	msg := toDomainDM(saved)
	if s.pushHub != nil {
		s.pushHub.PushToUser(receiverID, "dm.message", msg)
	}
	return msg, nil
}

// ListDirectMessages 查询与指定好友的私聊历史，并自动将对方发来的未读消息标为已读。
func (s *SocialService) ListDirectMessages(userID string, friendID string, limit int) ([]domain.DirectMessage, error) {
	if s.GetRelation(userID, friendID) != "friend" {
		return nil, fmt.Errorf("仅可查看好友私聊记录")
	}
	if limit <= 0 {
		limit = 60
	}
	if limit > 150 {
		limit = 150
	}

	now := time.Now()
	var rows []store.DirectMessageModel
	if s.repo != nil {
		_ = s.repo.MarkDirectMessagesRead(friendID, userID, now)
		list, err := s.repo.ListDirectMessages(userID, friendID, limit)
		if err != nil {
			return nil, err
		}
		rows = list
	} else {
		s.mu.Lock()
		for i := range s.messages {
			m := &s.messages[i]
			if m.SenderID == friendID && m.ReceiverID == userID && m.ReadAt == nil {
				t := now
				m.ReadAt = &t
			}
			if (m.SenderID == userID && m.ReceiverID == friendID) || (m.SenderID == friendID && m.ReceiverID == userID) {
				rows = append(rows, *m)
			}
		}
		s.mu.Unlock()
		if len(rows) > limit {
			rows = rows[len(rows)-limit:]
		}
	}

	out := make([]domain.DirectMessage, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainDM(row))
	}
	return out, nil
}

// SendRoomInvite 向好友发送实时房间邀请（同时写入双方私聊记录并推送 10 秒实时邀请弹窗）。
func (s *SocialService) SendRoomInvite(senderID string, receiverID string, roomCode string) (domain.DirectMessage, domain.RoomInvitePayload, error) {
	if s.GetRelation(senderID, receiverID) != "friend" {
		return domain.DirectMessage{}, domain.RoomInvitePayload{}, fmt.Errorf("仅可邀请好友加入房间")
	}
	sender, ok := s.auth.GetUserByID(senderID)
	if !ok {
		return domain.DirectMessage{}, domain.RoomInvitePayload{}, fmt.Errorf("用户不存在")
	}
	if _, ok := s.auth.GetUserByID(receiverID); !ok {
		return domain.DirectMessage{}, domain.RoomInvitePayload{}, fmt.Errorf("对方不是注册用户")
	}
	if s.rooms == nil {
		return domain.DirectMessage{}, domain.RoomInvitePayload{}, fmt.Errorf("房间服务不可用")
	}
	room, err := s.rooms.GetRoom(roomCode)
	if err != nil || room == nil {
		return domain.DirectMessage{}, domain.RoomInvitePayload{}, fmt.Errorf("房间不存在或已解散")
	}
	if room.Solo {
		return domain.DirectMessage{}, domain.RoomInvitePayload{}, fmt.Errorf("单人房间不支持邀请好友")
	}
	if room.Status != domain.RoomStatusWaiting {
		return domain.DirectMessage{}, domain.RoomInvitePayload{}, fmt.Errorf("房间已开局或已结束，无法邀请")
	}

	// 检查发送者是否在房内、房间是否已满、目标好友是否已在当前房间
	senderInRoom := false
	occupied := 0
	for _, seat := range room.Seats {
		if seat.PlayerID != "" {
			occupied++
		}
		if seat.UserID != "" && seat.UserID == senderID {
			senderInRoom = true
		}
		if seat.UserID != "" && seat.UserID == receiverID {
			return domain.DirectMessage{}, domain.RoomInvitePayload{}, fmt.Errorf("该好友已在当前房间中")
		}
	}
	if !senderInRoom {
		return domain.DirectMessage{}, domain.RoomInvitePayload{}, fmt.Errorf("你不在当前房间中")
	}
	if occupied >= len(room.Seats) {
		return domain.DirectMessage{}, domain.RoomInvitePayload{}, fmt.Errorf("当前房间已满员")
	}

	// 检查目标好友是否正在当前房间或进行中的牌局（在其他候场室时允许邀请）
	if active, hasActive := s.rooms.FindActiveRoom(receiverID, "", ""); hasActive && active != nil {
		if active.RoomCode == room.RoomCode {
			return domain.DirectMessage{}, domain.RoomInvitePayload{}, fmt.Errorf("该好友已在当前房间中")
		}
		if active.Status == domain.RoomStatusPlaying {
			return domain.DirectMessage{}, domain.RoomInvitePayload{}, fmt.Errorf("该用户目前正在游戏中")
		}
	}

	joinCode := room.JoinCode
	if joinCode == "" {
		joinCode = room.RoomCode
	}
	ruleSet := domain.NormalizeRuleSet(room.RuleSet)
	ruleLabel := "经典东风"
	if ruleSet == domain.RuleSetHongzhong {
		ruleLabel = "红中百变"
	}

	now := time.Now()
	saved, err := s.persistDirectMessage(store.DirectMessageModel{
		SenderID:    senderID,
		ReceiverID:  receiverID,
		MsgType:     domain.DMTypeRoomInvite,
		Content:     fmt.Sprintf("邀请你加入 %s · %d局（房号 %s）", ruleLabel, room.TotalRounds, joinCode),
		RoomCode:    room.RoomCode,
		JoinCode:    joinCode,
		RuleSet:     string(ruleSet),
		TotalRounds: room.TotalRounds,
		CreatedAt:   now,
	})
	if err != nil {
		return domain.DirectMessage{}, domain.RoomInvitePayload{}, err
	}

	msg := toDomainDM(saved)
	invite := domain.RoomInvitePayload{
		MessageID:    saved.ID,
		FromUserID:   sender.UserID,
		FromNickname: sender.Nickname,
		FromAvatar:   sender.Avatar,
		FromCode:     sender.FriendCode,
		RoomCode:     room.RoomCode,
		JoinCode:     joinCode,
		RuleSet:      ruleSet,
		TotalRounds:  room.TotalRounds,
		HasPassword:  room.HasPassword,
		SentAt:       now.UTC().Format(time.RFC3339),
	}

	if s.pushHub != nil {
		s.pushHub.PushToUser(receiverID, "dm.message", msg)
		s.pushHub.PushToUser(receiverID, "room.invite", invite)
	}
	return msg, invite, nil
}

func (s *SocialService) persistDirectMessage(model store.DirectMessageModel) (store.DirectMessageModel, error) {
	if s.repo != nil {
		return s.repo.SaveDirectMessage(model)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	model.ID = s.nextMSeq
	s.nextMSeq++
	s.messages = append(s.messages, model)
	if len(s.messages) > 2000 {
		s.messages = s.messages[len(s.messages)-2000:]
	}
	return model, nil
}
