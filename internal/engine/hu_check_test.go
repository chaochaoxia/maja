package engine

import (
	"testing"

	"maja/internal/domain"
)

func TestWaitingFiveOrOneWan(t *testing.T) {
	waiting := []domain.Tile{"1W", "1W", "5W", "5W", "6W", "7W", "8W", "7B", "8B", "9B", "1T", "2T", "3T"}
	hand := domain.HandState{ConcealedTiles: append([]domain.Tile{}, waiting...)}
	if !CanHu(hand, "5W", false) {
		t.Fatal("discard 5W should win")
	}
	if !CanHu(hand, "1W", false) {
		t.Fatal("discard 1W should win")
	}
	for _, tile := range []domain.Tile{"5W", "1W"} {
		drawn := append(append([]domain.Tile{}, waiting...), tile)
		if !CanHu(domain.HandState{ConcealedTiles: drawn, LatestDraw: tile}, tile, true) {
			t.Fatalf("self draw %s should win", tile)
		}
	}
	withoutDraw := domain.HandState{ConcealedTiles: append([]domain.Tile{}, waiting...), LatestDraw: "5W"}
	if CanHu(withoutDraw, "5W", true) {
		t.Fatal("self draw must not win when the drawn tile is only recorded as latest draw")
	}
}
