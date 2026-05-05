package rules

import "maja/internal/domain"

// CanPong 判断手牌是否具备碰指定牌的条件。
func CanPong(hand domain.HandState, tile domain.Tile) bool {
    count := 0
    for _, candidate := range hand.ConcealedTiles {
        if candidate == tile {
            count++
        }
    }
    return count >= 2
}

// CanMingKong 判断手牌是否具备明杠指定牌的条件。
func CanMingKong(hand domain.HandState, tile domain.Tile) bool {
    count := 0
    for _, candidate := range hand.ConcealedTiles {
        if candidate == tile {
            count++
        }
    }
    return count >= 3
}
