package engine

import (
	"maja/internal/domain"
	"math/rand"
	"time"
)

var baseWall = []domain.Tile{
	"1W", "1W", "1W", "1W", "2W", "2W", "2W", "2W", "3W", "3W", "3W", "3W", "4W", "4W", "4W", "4W", "5W", "5W", "5W", "5W", "6W", "6W", "6W", "6W", "7W", "7W", "7W", "7W", "8W", "8W", "8W", "8W", "9W", "9W", "9W", "9W",
	"1T", "1T", "1T", "1T", "2T", "2T", "2T", "2T", "3T", "3T", "3T", "3T", "4T", "4T", "4T", "4T", "5T", "5T", "5T", "5T", "6T", "6T", "6T", "6T", "7T", "7T", "7T", "7T", "8T", "8T", "8T", "8T", "9T", "9T", "9T", "9T",
	"1B", "1B", "1B", "1B", "2B", "2B", "2B", "2B", "3B", "3B", "3B", "3B", "4B", "4B", "4B", "4B", "5B", "5B", "5B", "5B", "6B", "6B", "6B", "6B", "7B", "7B", "7B", "7B", "8B", "8B", "8B", "8B", "9B", "9B", "9B", "9B",
	"东", "东", "东", "东", "南", "南", "南", "南", "西", "西", "西", "西", "北", "北", "北", "北", "中", "中", "中", "中", "发", "发", "发", "发", "白", "白", "白", "白",
}

var hongzhongWall = []domain.Tile{
	"1W", "1W", "1W", "1W", "2W", "2W", "2W", "2W", "3W", "3W", "3W", "3W", "4W", "4W", "4W", "4W", "5W", "5W", "5W", "5W", "6W", "6W", "6W", "6W", "7W", "7W", "7W", "7W", "8W", "8W", "8W", "8W", "9W", "9W", "9W", "9W",
	"1T", "1T", "1T", "1T", "2T", "2T", "2T", "2T", "3T", "3T", "3T", "3T", "4T", "4T", "4T", "4T", "5T", "5T", "5T", "5T", "6T", "6T", "6T", "6T", "7T", "7T", "7T", "7T", "8T", "8T", "8T", "8T", "9T", "9T", "9T", "9T",
	"1B", "1B", "1B", "1B", "2B", "2B", "2B", "2B", "3B", "3B", "3B", "3B", "4B", "4B", "4B", "4B", "5B", "5B", "5B", "5B", "6B", "6B", "6B", "6B", "7B", "7B", "7B", "7B", "8B", "8B", "8B", "8B", "9B", "9B", "9B", "9B",
	"中", "中", "中", "中",
}

func wallForRuleSet(ruleSet domain.RuleSet) []domain.Tile {
	if domain.NormalizeRuleSet(ruleSet) == domain.RuleSetHongzhong {
		return append([]domain.Tile(nil), hongzhongWall...)
	}
	return append([]domain.Tile(nil), baseWall...)
}

var wallRand = rand.New(rand.NewSource(time.Now().UnixNano()))

// StartRound 初始化牌墙、发牌并进入首个行动阶段。
func (e *Engine) StartRound(round *domain.RoundState) error {
	wall := wallForRuleSet(round.EffectiveRuleSet())
	wallRand.Shuffle(len(wall), func(i int, j int) {
		wall[i], wall[j] = wall[j], wall[i]
	})

	for _, seat := range round.GetActiveSeatIndices() {
		count := 13
		if seat == round.DealerSeatIndex {
			count = 14
		}
		dealt := append([]domain.Tile(nil), wall[:count]...)
		hand := domain.HandState{ConcealedTiles: dealt}
		if seat == round.DealerSeatIndex && len(dealt) > 0 {
			hand.LatestDraw = dealt[len(dealt)-1]
			round.LatestDraw = dealt[len(dealt)-1]
		}
		round.Hands[seat] = hand
		wall = wall[count:]
	}

	round.Wall = wall
	round.RemainingTileCount = len(wall)
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = round.DealerSeatIndex
	round.ActingPromptPassed = false
	return nil
}
