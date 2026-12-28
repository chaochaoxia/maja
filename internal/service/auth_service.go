package service

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maja/internal/domain"
	"maja/internal/store"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const (
	authSessionTTL         = 30 * 24 * time.Hour
	authSessionRenewWindow = 15 * 24 * time.Hour
)

type authUserRecord struct {
	UserID       string
	Username     string
	FriendCode   string
	PasswordHash string
	Nickname     string
	Avatar       string
	Role         string
	Banned       bool
	Exp          int
	RoundsPlayed       int
	HuWins             int
	ZimoWins           int
	DianpaoCount       int
	HongzhongHeldTotal int
	DrawRounds         int
	LegendAchievements map[string]string
	CreatedAt          time.Time
}

type authSessionRecord struct {
	Token     string
	UserID    string
	ExpiresAt time.Time
}

// AuthService 管理注册登录账号、自定义头像/昵称及等级经验体系。
type AuthService struct {
	mu                 sync.RWMutex
	repo               store.UserRepository
	usersByID          map[string]*authUserRecord
	userIDByName       map[string]string
	userIDByFriendCode map[string]string
	sessions           map[string]authSessionRecord
	nextUserSeq        int
}

// NewAuthService 创建用户认证与成长服务实例（repo 为空时自动运行在内存模式）。
func NewAuthService(repos ...store.UserRepository) *AuthService {
	var repo store.UserRepository
	if len(repos) > 0 {
		repo = repos[0]
	}
	return &AuthService{
		repo:               repo,
		usersByID:          map[string]*authUserRecord{},
		userIDByName:       map[string]string{},
		userIDByFriendCode: map[string]string{},
		sessions:           map[string]authSessionRecord{},
		nextUserSeq:        1,
	}
}

// RestoreFromRepository 从持久化仓储恢复注册用户与有效登录会话。
func (s *AuthService) RestoreFromRepository() error {
	if s.repo == nil {
		return nil
	}
	users, err := s.repo.ListUsers()
	if err != nil {
		return err
	}
	sessions, err := s.repo.ListAuthSessions()
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	needBackfill := make([]*authUserRecord, 0)
	for _, model := range users {
		rec := &authUserRecord{
			UserID:             model.UserID,
			Username:           model.Username,
			FriendCode:         strings.TrimSpace(model.FriendCode),
			PasswordHash:       model.PasswordHash,
			Nickname:           model.Nickname,
			Avatar:             model.Avatar,
			Role:               domain.NormalizeUserRole(model.Role),
			Banned:             model.Banned,
			Exp:                model.Exp,
			RoundsPlayed:       model.RoundsPlayed,
			HuWins:             model.HuWins,
			ZimoWins:           model.ZimoWins,
			DianpaoCount:       model.DianpaoCount,
			HongzhongHeldTotal: model.HongzhongHeldTotal,
			DrawRounds:         model.DrawRounds,
			LegendAchievements: decodeLegendAchievements(model.AchievementsJSON),
			CreatedAt:          model.CreatedAt,
		}
		s.usersByID[rec.UserID] = rec
		s.userIDByName[strings.ToLower(rec.Username)] = rec.UserID
		if rec.FriendCode != "" {
			s.userIDByFriendCode[rec.FriendCode] = rec.UserID
		} else {
			needBackfill = append(needBackfill, rec)
		}
		s.nextUserSeq++
	}
	// 为已有但尚未分配 6 位好友号的老账号自动补发并持久化
	for _, rec := range needBackfill {
		rec.FriendCode = s.generateUniqueFriendCodeLocked()
		s.userIDByFriendCode[rec.FriendCode] = rec.UserID
		_ = s.saveUserLocked(rec)
	}
	for _, model := range sessions {
		if !model.ExpiresAt.IsZero() && model.ExpiresAt.Before(now) {
			continue
		}
		if _, exists := s.usersByID[model.UserID]; !exists {
			continue
		}
		s.sessions[model.Token] = authSessionRecord{
			Token:     model.Token,
			UserID:    model.UserID,
			ExpiresAt: model.ExpiresAt,
		}
	}
	return nil
}

// RegisterInput 表示玩家注册提交的参数。
type RegisterInput struct {
	Username        string
	Password        string
	ConfirmPassword string
	Nickname        string
	Avatar          string
}

// Register 注册新玩家账号并立即签发登录凭证。
func (s *AuthService) Register(input RegisterInput) (domain.User, string, error) {
	username := strings.TrimSpace(input.Username)
	nickname := strings.TrimSpace(input.Nickname)
	password := input.Password
	confirmPassword := input.ConfirmPassword
	avatar := strings.TrimSpace(input.Avatar)

	if err := validateUsername(username); err != nil {
		return domain.User{}, "", err
	}
	if err := validateNickname(nickname); err != nil {
		return domain.User{}, "", err
	}
	if err := validatePassword(password); err != nil {
		return domain.User{}, "", err
	}
	if confirmPassword != password {
		return domain.User{}, "", fmt.Errorf("passwords do not match")
	}
	if err := domain.ValidateAvatar(avatar); err != nil {
		return domain.User{}, "", err
	}
	if avatar == "" {
		avatar = pickRandomAvatar()
	}

	hashBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, "", err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	lowerName := strings.ToLower(username)
	if _, exists := s.userIDByName[lowerName]; exists {
		return domain.User{}, "", fmt.Errorf("username already exists")
	}

	userID := s.nextUserIDLocked()
	friendCode := s.generateUniqueFriendCodeLocked()
	rec := &authUserRecord{
		UserID:       userID,
		Username:     username,
		FriendCode:   friendCode,
		PasswordHash: string(hashBytes),
		Nickname:     nickname,
		Avatar:       avatar,
		Role:         domain.UserRolePlayer,
		CreatedAt:    time.Now(),
	}
	if err := s.saveUserLocked(rec); err != nil {
		return domain.User{}, "", err
	}
	s.usersByID[userID] = rec
	s.userIDByName[lowerName] = userID
	s.userIDByFriendCode[friendCode] = userID

	token, err := s.issueSessionLocked(userID)
	if err != nil {
		return domain.User{}, "", err
	}
	return toDomainUser(rec), token, nil
}

// Login 校验账号密码并签发登录凭证。
func (s *AuthService) Login(username string, password string) (domain.User, string, error) {
	trimmed := strings.TrimSpace(username)
	if trimmed == "" || password == "" {
		return domain.User{}, "", fmt.Errorf("invalid credentials")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	userID, exists := s.userIDByName[strings.ToLower(trimmed)]
	if !exists {
		return domain.User{}, "", fmt.Errorf("invalid credentials")
	}
	rec := s.usersByID[userID]
	if rec == nil || bcrypt.CompareHashAndPassword([]byte(rec.PasswordHash), []byte(password)) != nil {
		return domain.User{}, "", fmt.Errorf("invalid credentials")
	}
	if rec.Banned {
		return domain.User{}, "", fmt.Errorf("account is banned")
	}

	// 单端互踢：新设备登录成功时吊销该账号的所有旧登录凭证。
	s.revokeUserSessionsLocked(userID)

	token, err := s.issueSessionLocked(userID)
	if err != nil {
		return domain.User{}, "", err
	}
	return toDomainUser(rec), token, nil
}

// Logout 注销指定登录凭证。
func (s *AuthService) Logout(token string) error {
	trimmed := strings.TrimSpace(token)
	if trimmed == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.sessions, trimmed)
	if s.repo != nil {
		return s.repo.DeleteAuthSession(trimmed)
	}
	return nil
}

// Authenticate 根据登录 token 恢复已登录用户档案，并在临近半程时自动滑动续期。
func (s *AuthService) Authenticate(token string) (domain.User, bool) {
	trimmed := strings.TrimSpace(token)
	if trimmed == "" {
		return domain.User{}, false
	}

	now := time.Now()
	s.mu.RLock()
	sess, ok := s.sessions[trimmed]
	if !ok {
		s.mu.RUnlock()
		return domain.User{}, false
	}
	if !sess.ExpiresAt.IsZero() && sess.ExpiresAt.Before(now) {
		s.mu.RUnlock()
		return domain.User{}, false
	}
	rec, ok := s.usersByID[sess.UserID]
	if !ok || rec == nil || rec.Banned {
		s.mu.RUnlock()
		return domain.User{}, false
	}
	user := toDomainUser(rec)
	needsRenew := !sess.ExpiresAt.IsZero() && sess.ExpiresAt.Sub(now) < authSessionRenewWindow
	s.mu.RUnlock()

	if needsRenew {
		s.mu.Lock()
		if current, exists := s.sessions[trimmed]; exists && (!current.ExpiresAt.IsZero() && current.ExpiresAt.After(now)) {
			nextExpiry := now.Add(authSessionTTL)
			current.ExpiresAt = nextExpiry
			s.sessions[trimmed] = current
			if s.repo != nil {
				_ = s.repo.SaveAuthSession(store.AuthSessionModel{
					Token:     trimmed,
					UserID:    current.UserID,
					ExpiresAt: nextExpiry,
				})
			}
		}
		s.mu.Unlock()
	}

	return user, true
}

// GetUserByID 按 userID 查询用户档案。
func (s *AuthService) GetUserByID(userID string) (domain.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rec, ok := s.usersByID[userID]
	if !ok || rec == nil {
		return domain.User{}, false
	}
	return toDomainUser(rec), true
}

// UpdateProfile 修改登录用户的自定义昵称与头像（支持内置 8 头像或 ≤200KB Base64 图片）。
func (s *AuthService) UpdateProfile(token string, nickname string, avatar string) (domain.User, error) {
	trimmedToken := strings.TrimSpace(token)
	if trimmedToken == "" {
		return domain.User{}, fmt.Errorf("unauthorized")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	sess, ok := s.sessions[trimmedToken]
	if !ok || (!sess.ExpiresAt.IsZero() && sess.ExpiresAt.Before(time.Now())) {
		return domain.User{}, fmt.Errorf("unauthorized")
	}
	rec, ok := s.usersByID[sess.UserID]
	if !ok || rec == nil {
		return domain.User{}, fmt.Errorf("unauthorized")
	}

	nextNickname := strings.TrimSpace(nickname)
	if nextNickname != "" {
		if err := validateNickname(nextNickname); err != nil {
			return domain.User{}, err
		}
		rec.Nickname = nextNickname
	}

	nextAvatar := strings.TrimSpace(avatar)
	if nextAvatar != "" {
		if err := domain.ValidateAvatar(nextAvatar); err != nil {
			return domain.User{}, err
		}
		rec.Avatar = nextAvatar
	}

	if err := s.saveUserLocked(rec); err != nil {
		return domain.User{}, err
	}
	return toDomainUser(rec), nil
}

// ChangePassword 校验原密码并更新登录用户的密码哈希。
func (s *AuthService) ChangePassword(token string, oldPassword string, newPassword string, confirmPassword string) error {
	trimmedToken := strings.TrimSpace(token)
	if trimmedToken == "" {
		return fmt.Errorf("unauthorized")
	}
	if err := validatePassword(newPassword); err != nil {
		return err
	}
	if confirmPassword != newPassword {
		return fmt.Errorf("passwords do not match")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	sess, ok := s.sessions[trimmedToken]
	if !ok || (!sess.ExpiresAt.IsZero() && sess.ExpiresAt.Before(time.Now())) {
		return fmt.Errorf("unauthorized")
	}
	rec, ok := s.usersByID[sess.UserID]
	if !ok || rec == nil {
		return fmt.Errorf("unauthorized")
	}
	if bcrypt.CompareHashAndPassword([]byte(rec.PasswordHash), []byte(oldPassword)) != nil {
		return fmt.Errorf("wrong old password")
	}

	hashBytes, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	rec.PasswordHash = string(hashBytes)
	return s.saveUserLocked(rec)
}

// RoundStatsInput 表示一小局结算时同步累计到玩家档案的趣味统计增量。
type RoundStatsInput struct {
	WonHu          bool
	IsZimo         bool
	IsDianpao      bool
	IsDrawRound    bool
	HongzhongCount int
	LegendTriggers []string
}

// GrantRoundExp 为完成一小局的登录玩家发放经验（参与 +1，胡牌额外 +1）。
func (s *AuthService) GrantRoundExp(userID string, seatIndex int, wonHu bool) (domain.ExpReward, bool, error) {
	return s.GrantRoundExpWithStats(userID, seatIndex, RoundStatsInput{WonHu: wonHu})
}

// GrantRoundExpWithStats 为完成一小局的登录玩家发放经验并累计趣味榜单统计。
func (s *AuthService) GrantRoundExpWithStats(userID string, seatIndex int, stats RoundStatsInput) (domain.ExpReward, bool, error) {
	if userID == "" {
		return domain.ExpReward{}, false, nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	rec, ok := s.usersByID[userID]
	if !ok || rec == nil {
		return domain.ExpReward{}, false, nil
	}

	before := domain.ComputeLevel(rec.Exp)
	beforeBadges := domain.ComputeAchievements(userAchievementStats(rec), rec.LegendAchievements)
	beforeTierByID := make(map[string]int, len(beforeBadges))
	for _, b := range beforeBadges {
		beforeTierByID[b.ID] = b.Tier
	}

	gained := 1
	if stats.WonHu {
		gained++
		rec.HuWins++
	}
	if stats.IsZimo {
		rec.ZimoWins++
	}
	if stats.IsDianpao {
		rec.DianpaoCount++
	}
	if stats.IsDrawRound {
		rec.DrawRounds++
	}
	if stats.HongzhongCount > 0 {
		rec.HongzhongHeldTotal += stats.HongzhongCount
	}
	if len(stats.LegendTriggers) > 0 {
		if rec.LegendAchievements == nil {
			rec.LegendAchievements = map[string]string{}
		}
		nowStr := time.Now().UTC().Format(time.RFC3339)
		for _, id := range stats.LegendTriggers {
			if id != "" && rec.LegendAchievements[id] == "" {
				rec.LegendAchievements[id] = nowStr
			}
		}
	}
	rec.RoundsPlayed++
	rec.Exp += gained
	after := domain.ComputeLevel(rec.Exp)
	afterBadges := domain.ComputeAchievements(userAchievementStats(rec), rec.LegendAchievements)

	unlocked := make([]domain.AchievementUnlock, 0)
	for _, b := range afterBadges {
		prevTier := beforeTierByID[b.ID]
		if b.Tier > prevTier {
			unlocked = append(unlocked, domain.AchievementUnlock{
				ID:       b.ID,
				Name:     b.Name,
				Tier:     b.Tier,
				Upgraded: prevTier > 0,
			})
		}
	}

	if err := s.saveUserLocked(rec); err != nil {
		return domain.ExpReward{}, false, err
	}

	return domain.ExpReward{
		SeatIndex:       seatIndex,
		UserID:          rec.UserID,
		Nickname:        rec.Nickname,
		Gained:          gained,
		WonHu:           stats.WonHu,
		TotalExp:        rec.Exp,
		LevelBefore:     before.Level,
		LevelAfter:      after.Level,
		TitleAfter:      after.Title,
		LeveledUp:       after.Level > before.Level,
		NewAchievements: unlocked,
	}, true, nil
}

func (s *AuthService) saveUserLocked(rec *authUserRecord) error {
	if s.repo == nil {
		return nil
	}
	return s.repo.SaveUser(store.UserModel{
		UserID:             rec.UserID,
		Username:           rec.Username,
		FriendCode:         rec.FriendCode,
		PasswordHash:       rec.PasswordHash,
		Nickname:     rec.Nickname,
		Avatar:       rec.Avatar,
		Role:         domain.NormalizeUserRole(rec.Role),
		Banned:       rec.Banned,
		Exp:          rec.Exp,
		RoundsPlayed:       rec.RoundsPlayed,
		HuWins:             rec.HuWins,
		ZimoWins:           rec.ZimoWins,
		DianpaoCount:       rec.DianpaoCount,
		HongzhongHeldTotal: rec.HongzhongHeldTotal,
		DrawRounds:         rec.DrawRounds,
		AchievementsJSON:   encodeLegendAchievements(rec.LegendAchievements),
	})
}

// AdminUpdateUserInput 描述管理员可修改的用户字段。
type AdminUpdateUserInput struct {
	Nickname    *string
	ResetAvatar bool
	Exp         *int
	Role        *string
	Banned      *bool
}

// ListUsersForAdmin 返回注册用户列表（支持按账号/昵称关键字筛选）及今日新增统计。
func (s *AuthService) ListUsersForAdmin(query string) ([]domain.User, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	q := strings.ToLower(strings.TrimSpace(query))
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	todayNew := 0
	users := make([]domain.User, 0, len(s.usersByID))
	for _, rec := range s.usersByID {
		if rec == nil {
			continue
		}
		if !rec.CreatedAt.IsZero() && !rec.CreatedAt.Before(todayStart) {
			todayNew++
		}
		if q != "" &&
			!strings.Contains(strings.ToLower(rec.Username), q) &&
			!strings.Contains(strings.ToLower(rec.Nickname), q) &&
			!strings.Contains(strings.ToLower(rec.UserID), q) {
			continue
		}
		users = append(users, toDomainUser(rec))
	}
	sort.Slice(users, func(i, j int) bool {
		if users[i].Role != users[j].Role {
			return users[i].Role == domain.UserRoleAdmin
		}
		if users[i].Exp != users[j].Exp {
			return users[i].Exp > users[j].Exp
		}
		return users[i].Username < users[j].Username
	})
	return users, todayNew
}

// SetUserRole 直接设置账号角色（用于初始化或测试）。
func (s *AuthService) SetUserRole(userID string, role string) (domain.User, error) {
	normalized := domain.NormalizeUserRole(role)
	return s.AdminUpdateUser(userID, AdminUpdateUserInput{Role: &normalized})
}

// AdminUpdateUser 允许管理员修改玩家昵称、重置头像、调整经验、角色或封禁状态。
func (s *AuthService) AdminUpdateUser(userID string, input AdminUpdateUserInput) (domain.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rec, ok := s.usersByID[userID]
	if !ok || rec == nil {
		return domain.User{}, fmt.Errorf("user not found")
	}

	if input.Nickname != nil {
		trimmed := strings.TrimSpace(*input.Nickname)
		if err := validateNickname(trimmed); err != nil {
			return domain.User{}, err
		}
		rec.Nickname = trimmed
	}
	if input.ResetAvatar {
		rec.Avatar = "avatar-1"
	}
	if input.Exp != nil {
		if *input.Exp < 0 {
			return domain.User{}, fmt.Errorf("invalid exp")
		}
		rec.Exp = *input.Exp
	}
	if input.Role != nil {
		role := strings.ToLower(strings.TrimSpace(*input.Role))
		if role != domain.UserRolePlayer && role != domain.UserRoleAdmin {
			return domain.User{}, fmt.Errorf("invalid role")
		}
		rec.Role = role
	}
	if input.Banned != nil {
		rec.Banned = *input.Banned
		if rec.Banned {
			s.revokeUserSessionsLocked(rec.UserID)
		}
	}

	if err := s.saveUserLocked(rec); err != nil {
		return domain.User{}, err
	}
	return toDomainUser(rec), nil
}

// AdminResetPassword 允许管理员直接重置玩家密码并撤销旧登录态。
func (s *AuthService) AdminResetPassword(userID string, newPassword string) error {
	if err := validatePassword(newPassword); err != nil {
		return err
	}
	hashBytes, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	rec, ok := s.usersByID[userID]
	if !ok || rec == nil {
		return fmt.Errorf("user not found")
	}
	rec.PasswordHash = string(hashBytes)
	if err := s.saveUserLocked(rec); err != nil {
		return err
	}
	s.revokeUserSessionsLocked(rec.UserID)
	return nil
}

// AdminKickUser 强制撤销指定用户的全部登录会话。
func (s *AuthService) AdminKickUser(userID string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.usersByID[userID]; !ok {
		return 0, fmt.Errorf("user not found")
	}
	return s.revokeUserSessionsLocked(userID), nil
}

// ActiveSessionCount 返回当前有效的登录会话数。
func (s *AuthService) ActiveSessionCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	now := time.Now()
	count := 0
	for _, sess := range s.sessions {
		if sess.ExpiresAt.IsZero() || sess.ExpiresAt.After(now) {
			count++
		}
	}
	return count
}

func (s *AuthService) revokeUserSessionsLocked(userID string) int {
	removed := 0
	for token, sess := range s.sessions {
		if sess.UserID != userID {
			continue
		}
		delete(s.sessions, token)
		removed++
		if s.repo != nil {
			_ = s.repo.DeleteAuthSession(token)
		}
	}
	return removed
}

func (s *AuthService) issueSessionLocked(userID string) (string, error) {
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := "auth-" + hex.EncodeToString(raw)
	expiresAt := time.Now().Add(authSessionTTL)
	if s.repo != nil {
		if err := s.repo.SaveAuthSession(store.AuthSessionModel{
			Token:     token,
			UserID:    userID,
			ExpiresAt: expiresAt,
		}); err != nil {
			return "", err
		}
	}
	s.sessions[token] = authSessionRecord{
		Token:     token,
		UserID:    userID,
		ExpiresAt: expiresAt,
	}
	return token, nil
}

func (s *AuthService) nextUserIDLocked() string {
	for {
		candidate := fmt.Sprintf("u_%04d", s.nextUserSeq)
		s.nextUserSeq++
		if _, exists := s.usersByID[candidate]; !exists {
			return candidate
		}
	}
}

func userAchievementStats(rec *authUserRecord) domain.UserAchievementStats {
	return domain.UserAchievementStats{
		RoundsPlayed:       rec.RoundsPlayed,
		HuWins:             rec.HuWins,
		ZimoWins:           rec.ZimoWins,
		DianpaoCount:       rec.DianpaoCount,
		HongzhongHeldTotal: rec.HongzhongHeldTotal,
		DrawRounds:         rec.DrawRounds,
	}
}

func decodeLegendAchievements(raw []byte) map[string]string {
	if len(raw) == 0 {
		return nil
	}
	var m map[string]string
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil
	}
	return m
}

func encodeLegendAchievements(m map[string]string) []byte {
	if len(m) == 0 {
		return nil
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return nil
	}
	return raw
}

func toDomainUser(rec *authUserRecord) domain.User {
	progress := domain.ComputeLevel(rec.Exp)
	createdAt := ""
	if !rec.CreatedAt.IsZero() {
		createdAt = rec.CreatedAt.Format(time.RFC3339)
	}
	return domain.User{
		UserID:          rec.UserID,
		Username:        rec.Username,
		FriendCode:      rec.FriendCode,
		Nickname:        rec.Nickname,
		Avatar:          rec.Avatar,
		Role:            domain.NormalizeUserRole(rec.Role),
		Banned:          rec.Banned,
		Exp:             rec.Exp,
		RoundsPlayed:    rec.RoundsPlayed,
		HuWins:          rec.HuWins,
		Level:           progress.Level,
		Title:           progress.Title,
		CurrentLevelExp: progress.CurrentLevelExp,
		NextLevelExp:    progress.NextLevelExp,
		MaxLevel:        progress.MaxLevel,
		Achievements:    domain.ComputeAchievements(userAchievementStats(rec), rec.LegendAchievements),
		CreatedAt:       createdAt,
	}
}

func validateUsername(username string) error {
	if len(username) < 3 || len(username) > 20 {
		return fmt.Errorf("invalid username")
	}
	for _, ch := range username {
		isLetter := (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
		isDigit := ch >= '0' && ch <= '9'
		if !isLetter && !isDigit && ch != '_' {
			return fmt.Errorf("invalid username")
		}
	}
	return nil
}

func validateNickname(nickname string) error {
	count := utf8.RuneCountInString(nickname)
	if count < 1 || count > 16 {
		return fmt.Errorf("invalid nickname")
	}
	return nil
}

func validatePassword(password string) error {
	if len(password) < 6 || len(password) > 64 {
		return fmt.Errorf("invalid password")
	}
	return nil
}

func pickRandomAvatar() string {
	if len(domain.ValidAvatarIDs) == 0 {
		return "avatar-1"
	}
	buf := make([]byte, 1)
	if _, err := rand.Read(buf); err != nil {
		return domain.ValidAvatarIDs[0]
	}
	return domain.ValidAvatarIDs[int(buf[0])%len(domain.ValidAvatarIDs)]
}

func (s *AuthService) generateUniqueFriendCodeLocked() string {
	for attempt := 0; attempt < 64; attempt++ {
		var buf [4]byte
		if _, err := rand.Read(buf[:]); err == nil {
			n := 100000 + int(binary.BigEndian.Uint32(buf[:])%900000)
			code := fmt.Sprintf("%06d", n)
			if _, exists := s.userIDByFriendCode[code]; !exists {
				return code
			}
		}
	}
	// Deterministic fallback scan
	for n := 100000; n <= 999999; n++ {
		code := fmt.Sprintf("%06d", n)
		if _, exists := s.userIDByFriendCode[code]; !exists {
			return code
		}
	}
	return fmt.Sprintf("%06d", time.Now().UnixNano()%900000+100000)
}

// CheckUsernameAvailability 检测注册账号格式是否合法且未被占用。
func (s *AuthService) CheckUsernameAvailability(username string) (bool, string) {
	trimmed := strings.TrimSpace(username)
	if err := validateUsername(trimmed); err != nil {
		return false, "账号需为 3–20 位字母、数字或下划线"
	}
	s.mu.RLock()
	_, exists := s.userIDByName[strings.ToLower(trimmed)]
	s.mu.RUnlock()
	if exists {
		return false, "该账号已被注册，请换一个"
	}
	return true, "该账号可以使用"
}

// FindUserByFriendCodeOrUsername 通过 6 位好友号或登录账号精确查找注册用户。
func (s *AuthService) FindUserByFriendCodeOrUsername(query string) (domain.User, bool) {
	q := strings.TrimSpace(query)
	if q == "" {
		return domain.User{}, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if uid, ok := s.userIDByFriendCode[q]; ok {
		if rec := s.usersByID[uid]; rec != nil {
			return toDomainUser(rec), true
		}
	}
	if uid, ok := s.userIDByName[strings.ToLower(q)]; ok {
		if rec := s.usersByID[uid]; rec != nil {
			return toDomainUser(rec), true
		}
	}
	return domain.User{}, false
}
