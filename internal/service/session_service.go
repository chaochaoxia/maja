package service

import (
	"fmt"
	"maja/internal/store"
)

// sessionStore 约束会话服务依赖的最小持久化能力。
type sessionStore interface {
	SaveSession(store.SessionModel) error
	ListSessions() ([]store.SessionModel, error)
}

// SessionService 负责签发和恢复临时玩家 token。
type SessionService struct {
	// repo 表示用于持久化 token 映射的仓储接口。
	repo sessionStore
	// tokens 表示当前 token 到玩家标识的映射表。
	tokens map[string]string
}

// NewSessionService 创建新的会话服务实例。
func NewSessionService(repos ...sessionStore) *SessionService {
	var repo sessionStore
	if len(repos) > 0 {
		repo = repos[0]
	}
	return &SessionService{repo: repo, tokens: map[string]string{}}
}

// Issue 为指定玩家签发一个可重连使用的临时 token。
func (s *SessionService) Issue(playerID string) string {
	token := fmt.Sprintf("token-%s", playerID)
	s.tokens[token] = playerID
	if s.repo != nil {
		_ = s.repo.SaveSession(store.SessionModel{Token: token, PlayerID: playerID})
	}
	return token
}

// RestoreSessions 从仓储恢复当前全部 token 映射。
func (s *SessionService) RestoreSessions() error {
	if s.repo == nil {
		return nil
	}
	models, err := s.repo.ListSessions()
	if err != nil {
		return err
	}
	for _, model := range models {
		s.tokens[model.Token] = model.PlayerID
	}
	return nil
}

// RestorePlayerID 根据 token 恢复对应的玩家身份。
func (s *SessionService) RestorePlayerID(token string) (string, bool) {
	playerID, ok := s.tokens[token]
	return playerID, ok
}
