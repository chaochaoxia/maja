package engine

import (
	"maja/internal/domain"
	"testing"
)

func TestStartRoundDealsHandsAndSetsDealerTurn(t *testing.T) {
	eng := New()
	round := domain.NewRound(1, 0)

	err := eng.StartRound(round)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if round.Phase != domain.RoundPhaseActing {
		t.Fatalf("expected acting phase, got %s", round.Phase)
	}
	if len(round.Hands[0].ConcealedTiles) != 14 {
		t.Fatalf("expected dealer to hold 14 tiles, got %d", len(round.Hands[0].ConcealedTiles))
	}
	if len(round.Hands[1].ConcealedTiles) != 13 {
		t.Fatalf("expected non-dealer to hold 13 tiles, got %d", len(round.Hands[1].ConcealedTiles))
	}
}

func TestStartRoundDealsRealTileCodes(t *testing.T) {
	eng := New()
	round := domain.NewRound(1, 0)

	if err := eng.StartRound(round); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for seatIndex, hand := range round.Hands {
		for tileIndex, tile := range hand.ConcealedTiles {
			if tile == domain.Tile("T") {
				t.Fatalf("expected real tile code at seat %d tile %d, got placeholder %q", seatIndex, tileIndex, tile)
			}
		}
	}
}

func TestStartRoundDealsOnlyActiveSeats(t *testing.T) {
	eng := New()
	round := domain.NewRound(1, 2)
	round.SetActiveSeatIndices([]int{0, 2})

	err := eng.StartRound(round)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(round.Hands[2].ConcealedTiles) != 14 {
		t.Fatalf("expected dealer seat 2 to hold 14 tiles, got %d", len(round.Hands[2].ConcealedTiles))
	}
	if len(round.Hands[0].ConcealedTiles) != 13 {
		t.Fatalf("expected active non-dealer seat 0 to hold 13 tiles, got %d", len(round.Hands[0].ConcealedTiles))
	}
	if len(round.Hands[1].ConcealedTiles) != 0 {
		t.Fatalf("expected inactive seat 1 to hold 0 tiles, got %d", len(round.Hands[1].ConcealedTiles))
	}
	if len(round.Hands[3].ConcealedTiles) != 0 {
		t.Fatalf("expected inactive seat 3 to hold 0 tiles, got %d", len(round.Hands[3].ConcealedTiles))
	}
}

func TestStartRoundShufflesOpeningHands(t *testing.T) {
	eng := New()
	seen := map[string]struct{}{}
	for i := 0; i < 5; i++ {
		round := domain.NewRound(1, 0)
		if err := eng.StartRound(round); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		key := string(round.Hands[0].ConcealedTiles[0]) + "," + string(round.Hands[0].ConcealedTiles[1]) + "," + string(round.Hands[0].ConcealedTiles[2])
		seen[key] = struct{}{}
	}
	if len(seen) == 1 {
		t.Fatal("expected shuffled opening hands, got the same first tiles in every round")
	}
}
