package service

import (
    "fmt"
    "maja/internal/domain"
)

// GameService 负责牌局动作校验和后续编排入口。
type GameService struct{}

// NewGameService 创建新的牌局服务实例。
func NewGameService(_ any, _ any) *GameService {
    return &GameService{}
}

// ValidateReactionWindow 校验客户端提交的响应窗口是否仍然有效。
func (s *GameService) ValidateReactionWindow(round *domain.RoundState, windowID string) error {
    if round.ReactionWindow == nil || round.ReactionWindow.WindowID != windowID {
        return fmt.Errorf("stale action")
    }
    return nil
}
