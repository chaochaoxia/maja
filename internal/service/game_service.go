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

// ValidateReactionCandidate 校验当前座位是否真的拥有该响应动作。
func (s *GameService) ValidateReactionCandidate(round *domain.RoundState, seatIndex int, action domain.ActionType) error {
	if round.ReactionWindow == nil {
		return fmt.Errorf("stale action")
	}
	candidates := round.ReactionWindow.CandidateActionsBySeat[seatIndex]
	if action == domain.ActionPass && len(candidates) > 0 {
		return nil
	}
	for _, candidate := range candidates {
		if candidate == action {
			return nil
		}
	}
	return fmt.Errorf("illegal action")
}
