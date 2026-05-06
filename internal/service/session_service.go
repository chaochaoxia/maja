package service

import "fmt"

// SessionService 负责签发和恢复临时玩家 token。
type SessionService struct {
	// tokens 表示当前 token 到玩家标识的映射表。
	tokens map[string]string
}

// NewSessionService 创建新的会话服务实例。
func NewSessionService() *SessionService {
	return &SessionService{tokens: map[string]string{}}
}

// Issue 为指定玩家签发一个可重连使用的临时 token。
func (s *SessionService) Issue(playerID string) string {
	token := fmt.Sprintf("token-%s", playerID)
	s.tokens[token] = playerID
	return token
}

// RestorePlayerID 根据 token 恢复对应的玩家身份。
func (s *SessionService) RestorePlayerID(token string) (string, bool) {
	playerID, ok := s.tokens[token]
	return playerID, ok
}
