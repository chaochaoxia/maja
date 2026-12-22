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

func TestSelfDrawAfterKongCountsTheExtraKongTile(t *testing.T) {
	hand := domain.HandState{
		ConcealedTiles: []domain.Tile{"2W", "3W", "2B", "3B", "4B", "2T", "2T", "2T", "3T", "4T", "1W"},
		Melds:          [][]domain.Tile{{"南", "南", "南", "南"}},
		LatestDraw:     "1W",
	}
	if !CanHu(hand, "1W", true) {
		t.Fatal("123万 234筒 234条 对2条 plus a kong should self-draw on 1W")
	}
	waiting := domain.HandState{
		ConcealedTiles: []domain.Tile{"2W", "3W", "2B", "3B", "4B", "2T", "2T", "2T", "3T", "4T"},
		Melds:          [][]domain.Tile{{"南", "南", "南", "南"}},
	}
	if !CanHu(waiting, "1W", false) {
		t.Fatal("the same hand should win when someone discards 1W")
	}
}

func TestWinDependsOnlyOnRemainingTiles(t *testing.T) {
	concealed := []domain.Tile{"2W", "3W", "2B", "3B", "4B", "2T", "2T", "2T", "3T", "4T", "1W"}
	for _, melds := range [][][]domain.Tile{
		{{"南", "南", "南"}},
		{{"南", "南", "南", "南"}},
		{{"1B", "1B", "1B", "1B"}},
	} {
		hand := domain.HandState{ConcealedTiles: concealed, Melds: melds, LatestDraw: "1W"}
		if !CanHu(hand, "1W", true) {
			t.Fatalf("remaining hand should win regardless of exposed meld %#v", melds)
		}
	}
	tooManySets := domain.HandState{
		ConcealedTiles: concealed,
		Melds:          [][]domain.Tile{{"南", "南", "南"}, {"东", "东", "东"}},
		LatestDraw:     "1W",
	}
	if CanHu(tooManySets, "1W", true) {
		t.Fatal("11 tiles cannot win when two sets are already exposed")
	}
}

func TestTwoKongsAndOnePungWinOnThreeOrFourBamboo(t *testing.T) {
	melds := [][]domain.Tile{
		{"1W", "1W", "1W", "1W"},
		{"2B", "2B", "2B"},
		{"东", "东", "东", "东"},
	}
	base := []domain.Tile{"2T", "2T", "2T", "4T"}
	for _, tile := range []domain.Tile{"3T", "4T"} {
		drawn := append(append([]domain.Tile{}, base...), tile)
		hand := domain.HandState{ConcealedTiles: drawn, Melds: melds, LatestDraw: tile}
		if !CanHu(hand, tile, true) {
			t.Fatalf("self draw %s should win", tile)
		}
	}
}

func TestLuxurySevenPairsCanHuAndWait(t *testing.T) {
	cases := []struct {
		name        string
		waiting     []domain.Tile
		winningTile domain.Tile
		wantReason  string
	}{
		{
			name:        "long qi dui (luxury seven pairs with 1 quad)",
			waiting:     []domain.Tile{"3W", "3W", "5W", "5W", "6W", "6W", "1B", "1B", "2T", "2T", "3T", "3T", "3T"},
			winningTile: "3T",
			wantReason:  "hao_hua_qi_dui",
		},
		{
			name:        "shuang long qi dui (double dragon seven pairs with 2 quads)",
			waiting:     []domain.Tile{"3W", "3W", "3W", "3W", "5W", "5W", "5W", "6W", "6W", "1B", "1B", "2T", "2T"},
			winningTile: "5W",
			wantReason:  "shuang_long_qi_dui",
		},
		{
			name:        "san long qi dui (triple dragon seven pairs with 3 quads)",
			waiting:     []domain.Tile{"3W", "3W", "3W", "3W", "5W", "5W", "5W", "5W", "6W", "6W", "6W", "1B", "1B"},
			winningTile: "6W",
			wantReason:  "san_long_qi_dui",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			waitHand := domain.HandState{ConcealedTiles: append([]domain.Tile{}, tc.waiting...)}
			if !CanHu(waitHand, tc.winningTile, false) {
				t.Fatalf("discard %s should win for %s", tc.winningTile, tc.name)
			}

			drawn := append(append([]domain.Tile{}, tc.waiting...), tc.winningTile)
			drawHand := domain.HandState{ConcealedTiles: drawn, LatestDraw: tc.winningTile}
			if !CanHu(drawHand, tc.winningTile, true) {
				t.Fatalf("self draw %s should win for %s", tc.winningTile, tc.name)
			}

			round := domain.NewRound(1, 0)
			round.Hands[0].DiscardedTiles = []domain.Tile{"9W"}
			round.Hands[1] = waitHand
			waits := ListWaits(round, 1)
			found := false
			for _, w := range waits {
				if w.Tile == tc.winningTile {
					found = true
					if w.Reason != tc.wantReason || w.Multiplier != 2 {
						t.Fatalf("expected wait %s to have reason %s and multiplier 2, got %+v", tc.winningTile, tc.wantReason, w)
					}
				}
			}
			if !found {
				t.Fatalf("expected ListWaits to include %s, got %+v", tc.winningTile, waits)
			}
		})
	}

	// 5 copies of a single tile must never satisfy seven pairs.
	fiveOfAKind := domain.HandState{
		ConcealedTiles: []domain.Tile{"3W", "3W", "3W", "3W", "5W", "5W", "6W", "6W", "1B", "1B", "2T", "2T", "9T"},
	}
	if CanHu(fiveOfAKind, "3W", false) {
		t.Fatal("five copies of 3W must not win")
	}
}
