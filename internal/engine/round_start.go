package engine

import "maja/internal/domain"

// StartRound 初始化牌墙、发牌并进入首个行动阶段。
func (e *Engine) StartRound(round *domain.RoundState) error {
    wall := make([]domain.Tile, 0, 136)
    for i := 0; i < 136; i++ {
        wall = append(wall, domain.Tile("T"))
    }

    for seat := 0; seat < 4; seat++ {
        count := 13
        if seat == round.DealerSeatIndex {
            count = 14
        }
        round.Hands[seat] = domain.HandState{ConcealedTiles: append([]domain.Tile(nil), wall[:count]...)}
        wall = wall[count:]
    }

    round.Wall = wall
    round.RemainingTileCount = len(wall)
    round.Phase = domain.RoundPhaseActing
    round.CurrentTurnSeatIndex = round.DealerSeatIndex
    return nil
}
