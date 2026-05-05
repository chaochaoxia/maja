package engine

import (
    "fmt"
    "maja/internal/domain"
    "maja/internal/rules"
)

// ApplyDiscard 处理当前行动位的出牌，并在需要时创建响应窗口。
func (e *Engine) ApplyDiscard(round *domain.RoundState, seatIndex int, tile domain.Tile) error {
    if round.Phase != domain.RoundPhaseActing {
        return fmt.Errorf("invalid phase")
    }
    if round.CurrentTurnSeatIndex != seatIndex {
        return fmt.Errorf("not your turn")
    }

    // 记录当前最新弃牌，供后续响应和界面同步使用。
    round.LatestDiscard = tile

    window := &domain.ReactionWindow{
        WindowID:               "rw-1",
        SourceSeatIndex:        seatIndex,
        Tile:                   tile,
        CandidateActionsBySeat: map[int][]domain.ActionType{},
        ResponsesBySeat:        map[int]domain.ActionType{},
    }

    for otherSeat := 0; otherSeat < 4; otherSeat++ {
        if otherSeat == seatIndex {
            continue
        }
        if rules.CanPong(round.Hands[otherSeat], tile) {
            window.CandidateActionsBySeat[otherSeat] = append(window.CandidateActionsBySeat[otherSeat], domain.ActionPong)
        }
        if rules.CanMingKong(round.Hands[otherSeat], tile) {
            window.CandidateActionsBySeat[otherSeat] = append(window.CandidateActionsBySeat[otherSeat], domain.ActionMingKong)
        }
    }

    round.ReactionWindow = window
    round.Phase = domain.RoundPhaseResponding
    return nil
}

// ApplyReaction 记录响应窗口中的玩家选择，并在碰/明杠成立时切回行动阶段。
func (e *Engine) ApplyReaction(round *domain.RoundState, seatIndex int, windowID string, action domain.ActionType) error {
    if round.Phase != domain.RoundPhaseResponding {
        return fmt.Errorf("invalid phase")
    }
    if round.ReactionWindow == nil || round.ReactionWindow.WindowID != windowID {
        return fmt.Errorf("stale action")
    }

    round.ReactionWindow.ResponsesBySeat[seatIndex] = action

    highestSeat := -1
    highestAction := domain.ActionPass
    for responseSeat, responseAction := range round.ReactionWindow.ResponsesBySeat {
        if rules.ComparePriority(string(responseAction), string(highestAction)) > 0 {
            highestSeat = responseSeat
            highestAction = responseAction
        }
    }

    if highestAction == domain.ActionPong || highestAction == domain.ActionMingKong {
        round.CurrentTurnSeatIndex = highestSeat
        round.Phase = domain.RoundPhaseActing
        round.ReactionWindow.Resolved = true
    }
    return nil
}

// ResolveReactionWindow 在收齐或主动结算时处理响应窗口，优先支持多家胡牌场景。
func (e *Engine) ResolveReactionWindow(round *domain.RoundState) error {
    winners := make([]int, 0)
    for seat, action := range round.ReactionWindow.ResponsesBySeat {
        if action == domain.ActionHu {
            winners = append(winners, seat)
        }
    }
    if len(winners) > 0 {
        deltas := map[int]int{}
        for _, winner := range winners {
            deltas[winner] += 1
            deltas[round.ReactionWindow.SourceSeatIndex] -= 1
        }
        round.Result = &domain.RoundResult{
            WinnerSeats: winners,
            WinType:     "discard_hu",
            SourceSeat:  round.ReactionWindow.SourceSeatIndex,
            ScoreDeltas: deltas,
        }
        round.Phase = domain.RoundPhaseSettling
        round.ReactionWindow.Resolved = true
    }
    return nil
}
