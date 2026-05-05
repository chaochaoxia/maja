package rules

import (
    "maja/internal/domain"
    "testing"
)

func TestCanAnKongWithFourMatchingTiles(t *testing.T) {
    hand := domain.HandState{ConcealedTiles: []domain.Tile{"3W", "3W", "3W", "3W"}}
    if !CanAnKong(hand, domain.Tile("3W")) {
        t.Fatal("expected an kong to be allowed")
    }
}

func TestCanBuKongWithExistingPongMeldAndFourthTile(t *testing.T) {
    hand := domain.HandState{ConcealedTiles: []domain.Tile{"7T"}}
    melds := [][]domain.Tile{{"7T", "7T", "7T"}}
    if !CanBuKong(hand, melds, domain.Tile("7T")) {
        t.Fatal("expected bu kong to be allowed")
    }
}
