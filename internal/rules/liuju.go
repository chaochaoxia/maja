package rules

import "maja/internal/domain"

// IsLiuju 判断当前牌局是否已经满足流局条件。
func IsLiuju(round *domain.RoundState) bool {
    return len(round.Wall) == 0
}
