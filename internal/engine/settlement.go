package engine

import "maja/internal/domain"

// settleSelfDraw 生成自摸胡的基础分数变化。
func settleSelfDraw(winnerSeat int) *domain.RoundResult {
    deltas := map[int]int{}
    for seat := 0; seat < 4; seat++ {
        if seat == winnerSeat {
            deltas[seat] = 3
            continue
        }
        deltas[seat] = -1
    }
    return &domain.RoundResult{
        WinnerSeats: []int{winnerSeat},
        WinType:     "self_draw_hu",
        ScoreDeltas: deltas,
    }
}
