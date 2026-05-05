package rules

import (
    "maja/internal/domain"
    "testing"
)

func TestCanPongWithTwoMatchingTilesInHand(t *testing.T) {
    hand := domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "1W"}}
    if !CanPong(hand, domain.Tile("5T")) {
        t.Fatal("expected pong to be allowed")
    }
}

func TestCanMingKongWithThreeMatchingTilesInHand(t *testing.T) {
    hand := domain.HandState{ConcealedTiles: []domain.Tile{"9B", "9B", "9B", "1W"}}
    if !CanMingKong(hand, domain.Tile("9B")) {
        t.Fatal("expected ming kong to be allowed")
    }
}
