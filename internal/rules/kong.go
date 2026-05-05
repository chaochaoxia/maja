package rules

import "maja/internal/domain"

// CanAnKong 判断手牌是否具备暗杠指定牌的条件。
func CanAnKong(hand domain.HandState, tile domain.Tile) bool {
    count := 0
    for _, candidate := range hand.ConcealedTiles {
        if candidate == tile {
            count++
        }
    }
    return count >= 4
}

// CanBuKong 判断玩家是否可以将已有碰组补成杠。
func CanBuKong(hand domain.HandState, melds [][]domain.Tile, tile domain.Tile) bool {
    hasTile := false
    for _, candidate := range hand.ConcealedTiles {
        if candidate == tile {
            hasTile = true
            break
        }
    }
    if !hasTile {
        return false
    }

    for _, meld := range melds {
        if len(meld) == 3 && meld[0] == tile && meld[1] == tile && meld[2] == tile {
            return true
        }
    }
    return false
}
