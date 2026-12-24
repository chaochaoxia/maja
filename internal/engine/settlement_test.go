package engine

import (
	"maja/internal/domain"
	"testing"
)

func TestSettleSelfDrawAddsSharesForActiveSeats(t *testing.T) {
	result := settleSelfDraw(2, []int{0, 2})
	if result.ScoreDeltas[2] != 1 {
		t.Fatalf("expected winner +1, got %d", result.ScoreDeltas[2])
	}
	if result.ScoreDeltas[0] != -1 {
		t.Fatalf("expected loser -1, got %#v", result.ScoreDeltas)
	}
	if _, exists := result.ScoreDeltas[1]; exists {
		t.Fatalf("expected inactive seat 1 to be absent, got %#v", result.ScoreDeltas)
	}
	if _, exists := result.ScoreDeltas[3]; exists {
		t.Fatalf("expected inactive seat 3 to be absent, got %#v", result.ScoreDeltas)
	}
}

func TestBonusScore(t *testing.T) {
	cases := []struct {
		name string
		tile domain.Tile
		want int
	}{
		{name: "one", tile: "1W", want: 10},
		{name: "two", tile: "2W", want: 5},
		{name: "seven", tile: "7W", want: 7},
		{name: "east", tile: domain.Tile("东"), want: 5},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := bonusScore(tc.tile)
			if got != tc.want {
				t.Fatalf("expected %d, got %d", tc.want, got)
			}
		})
	}
}

func TestBuildHuResultUsesWinningTileAsBonusWhenWallIsEmpty(t *testing.T) {
	result := buildHuResult(huSettlementInput{
		winners:          []int{1},
		sourceSeat:       0,
		winType:          "discard_hu",
		paymentType:      "dianpao",
		winningTile:      domain.Tile("7W"),
		bonusTile:        "",
		bonusFromWall:    false,
		multiplier:       2,
		multiplierReason: "pengpenghu",
	})

	if result.BonusTile != domain.Tile("7W") {
		t.Fatalf("expected winning tile as bonus, got %s", result.BonusTile)
	}
	if result.BonusTileSource != "winning_tile" {
		t.Fatalf("expected winning_tile source, got %s", result.BonusTileSource)
	}
	if result.BaseScore != 8 {
		t.Fatalf("expected base score 8, got %d", result.BaseScore)
	}
	if result.ScoreDeltas[1] != 16 || result.ScoreDeltas[0] != -16 {
		t.Fatalf("unexpected score deltas: %#v", result.ScoreDeltas)
	}
}

func TestBuildHuResultUsesHighestMultiplierOnly(t *testing.T) {
	result := buildHuResult(huSettlementInput{
		winners:          []int{2},
		paymentType:      "zimo",
		winningTile:      domain.Tile("1W"),
		bonusTile:        domain.Tile("东"),
		bonusFromWall:    true,
		multiplier:       13,
		multiplierReason: "shisanyao",
	})

	if result.AppliedMultiplier != 13 {
		t.Fatalf("expected multiplier 13, got %d", result.AppliedMultiplier)
	}
	if result.AppliedMultiplierReason != "shisanyao" {
		t.Fatalf("expected shisanyao reason, got %s", result.AppliedMultiplierReason)
	}
}

func TestBuildHuResultChargesOtherActiveSeatsOnSelfDraw(t *testing.T) {
	result := buildHuResult(huSettlementInput{
		winners:          []int{2},
		activeSeats:      []int{0, 2, 3},
		paymentType:      "zimo",
		winningTile:      domain.Tile("2W"),
		bonusTile:        domain.Tile("2W"),
		bonusFromWall:    true,
		multiplier:       1,
		multiplierReason: "normal",
	})

	if result.ScoreDeltas[2] != 12 {
		t.Fatalf("expected winner +12, got %d", result.ScoreDeltas[2])
	}
	if result.ScoreDeltas[0] != -6 || result.ScoreDeltas[3] != -6 {
		t.Fatalf("unexpected loser deltas: %#v", result.ScoreDeltas)
	}
	if _, exists := result.ScoreDeltas[1]; exists {
		t.Fatalf("expected inactive seat 1 to be absent, got %#v", result.ScoreDeltas)
	}
}

func TestBuildHuResultChargesSourceForEachWinnerOnMultiHu(t *testing.T) {
	result := buildHuResult(huSettlementInput{
		winners:          []int{1, 2},
		sourceSeat:       3,
		paymentType:      "multi_hu",
		winningTile:      domain.Tile("2W"),
		bonusTile:        domain.Tile("2W"),
		bonusFromWall:    true,
		multiplier:       1,
		multiplierReason: "normal",
	})

	if result.ScoreDeltas[1] != 6 || result.ScoreDeltas[2] != 6 {
		t.Fatalf("expected each winner +6, got %#v", result.ScoreDeltas)
	}
	if result.ScoreDeltas[3] != -12 {
		t.Fatalf("expected source -12, got %d", result.ScoreDeltas[3])
	}
}

func TestBuildHuResultUsesTwoPlayerSharesOnSelfDraw(t *testing.T) {
	result := buildHuResult(huSettlementInput{
		winners:          []int{2},
		activeSeats:      []int{0, 2},
		paymentType:      "zimo",
		winningTile:      domain.Tile("1W"),
		bonusTile:        domain.Tile("1W"),
		bonusFromWall:    true,
		multiplier:       1,
		multiplierReason: "normal",
	})

	if result.ScoreDeltas[2] != 11 {
		t.Fatalf("expected winner +11 in two-player zimo, got %d", result.ScoreDeltas[2])
	}
	if result.ScoreDeltas[0] != -11 {
		t.Fatalf("expected loser -11 in two-player zimo, got %d", result.ScoreDeltas[0])
	}
	if _, exists := result.ScoreDeltas[1]; exists {
		t.Fatalf("expected inactive seat 1 to be absent, got %#v", result.ScoreDeltas)
	}
}

func TestBuildHuResultChargesSourceActiveSharesOnQiangBuGang(t *testing.T) {
	result := buildHuResult(huSettlementInput{
		winners:          []int{1},
		sourceSeat:       2,
		activeSeats:      []int{1, 2},
		paymentType:      "qiang_bugang",
		winningTile:      domain.Tile("2W"),
		bonusTile:        domain.Tile("2W"),
		bonusFromWall:    true,
		multiplier:       2,
		multiplierReason: "pengpenghu",
	})

	if result.ScoreDeltas[1] != 12 {
		t.Fatalf("expected winner +12, got %d", result.ScoreDeltas[1])
	}
	if result.ScoreDeltas[2] != -12 {
		t.Fatalf("expected source -12, got %d", result.ScoreDeltas[2])
	}
}

func TestResolveHuMultiplierDetectsSpecialPatterns(t *testing.T) {
	cases := []struct {
		name        string
		round       *domain.RoundState
		seatIndex   int
		winningTile domain.Tile
		selfDraw    bool
		wantMulti   int
		wantReason  string
	}{
		{
			name: "tian hu",
			round: func() *domain.RoundState {
				round := domain.NewRound(1, 0)
				round.Hands[0] = domain.HandState{ConcealedTiles: []domain.Tile{"1W", "1W", "1W", "2W", "2W", "2W", "3W", "3W", "3W", "4T", "4T", "4T", "5B", "5B"}, LatestDraw: domain.Tile("5B")}
				return round
			}(),
			seatIndex:   0,
			winningTile: domain.Tile("5B"),
			selfDraw:    true,
			wantMulti:   10,
			wantReason:  "tian_hu",
		},
		{
			name: "di hu",
			round: func() *domain.RoundState {
				round := domain.NewRound(1, 0)
				round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"1W", "1W", "1W", "2W", "2W", "2W", "3W", "3W", "3W", "4T", "4T", "4T", "5B", "5B"}, LatestDraw: domain.Tile("5B")}
				return round
			}(),
			seatIndex:   1,
			winningTile: domain.Tile("5B"),
			selfDraw:    true,
			wantMulti:   10,
			wantReason:  "di_hu",
		},
		{
			name: "shi san yao",
			round: func() *domain.RoundState {
				round := domain.NewRound(1, 0)
				round.Hands[0].DiscardedTiles = []domain.Tile{"7W"}
				round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"1W", "9W", "1T", "9T", "1B", "9B", "东", "南", "西", "北", "中", "发", "白", "白"}, LatestDraw: domain.Tile("白")}
				return round
			}(),
			seatIndex:   1,
			winningTile: domain.Tile("白"),
			selfDraw:    true,
			wantMulti:   13,
			wantReason:  "shisanyao",
		},
		{
			name: "da si xi",
			round: func() *domain.RoundState {
				round := domain.NewRound(1, 0)
				round.Hands[0].DiscardedTiles = []domain.Tile{"7W"}
				round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"东", "东", "东", "南", "南", "南", "西", "西", "西", "北", "北", "北", "1W", "1W"}, LatestDraw: domain.Tile("1W")}
				return round
			}(),
			seatIndex:   1,
			winningTile: domain.Tile("1W"),
			selfDraw:    true,
			wantMulti:   2,
			wantReason:  "si_xi",
		},
		{
			name: "da san yuan",
			round: func() *domain.RoundState {
				round := domain.NewRound(1, 0)
				round.Hands[0].DiscardedTiles = []domain.Tile{"7W"}
				round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"中", "中", "中", "发", "发", "发", "白", "白", "白", "1W", "1W", "2T", "2T", "2T"}, LatestDraw: domain.Tile("2T")}
				return round
			}(),
			seatIndex:   1,
			winningTile: domain.Tile("2T"),
			selfDraw:    true,
			wantMulti:   2,
			wantReason:  "san_yuan",
		},
		{
			name: "qi xiao dui",
			round: func() *domain.RoundState {
				round := domain.NewRound(1, 0)
				round.Hands[0].DiscardedTiles = []domain.Tile{"7W"}
				round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"1W", "1W", "2W", "2W", "3T", "3T", "4T", "4T", "5B", "5B", "东", "东", "白", "白"}, LatestDraw: domain.Tile("白")}
				return round
			}(),
			seatIndex:   1,
			winningTile: domain.Tile("白"),
			selfDraw:    true,
			wantMulti:   2,
			wantReason:  "qi_xiao_dui",
		},
		{
			name: "hao hua qi dui (long qi dui)",
			round: func() *domain.RoundState {
				round := domain.NewRound(1, 0)
				round.Hands[0].DiscardedTiles = []domain.Tile{"7W"}
				round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"3W", "3W", "5W", "5W", "6W", "6W", "1B", "1B", "2T", "2T", "3T", "3T", "3T", "3T"}, LatestDraw: domain.Tile("3T")}
				return round
			}(),
			seatIndex:   1,
			winningTile: domain.Tile("3T"),
			selfDraw:    true,
			wantMulti:   2,
			wantReason:  "hao_hua_qi_dui",
		},
		{
			name: "shuang long qi dui",
			round: func() *domain.RoundState {
				round := domain.NewRound(1, 0)
				round.Hands[0].DiscardedTiles = []domain.Tile{"7W"}
				round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"3W", "3W", "3W", "3W", "5W", "5W", "5W", "5W", "6W", "6W", "1B", "1B", "2T", "2T"}, LatestDraw: domain.Tile("5W")}
				return round
			}(),
			seatIndex:   1,
			winningTile: domain.Tile("5W"),
			selfDraw:    true,
			wantMulti:   2,
			wantReason:  "shuang_long_qi_dui",
		},
		{
			name: "san long qi dui",
			round: func() *domain.RoundState {
				round := domain.NewRound(1, 0)
				round.Hands[0].DiscardedTiles = []domain.Tile{"7W"}
				round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"3W", "3W", "3W", "3W", "5W", "5W", "5W", "5W", "6W", "6W", "6W", "6W", "1B", "1B"}, LatestDraw: domain.Tile("6W")}
				return round
			}(),
			seatIndex:   1,
			winningTile: domain.Tile("6W"),
			selfDraw:    true,
			wantMulti:   2,
			wantReason:  "san_long_qi_dui",
		},
		{
			name: "hun yi se",
			round: func() *domain.RoundState {
				round := domain.NewRound(1, 0)
				round.Hands[0].DiscardedTiles = []domain.Tile{"7W"}
				round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"1W", "1W", "2W", "3W", "4W", "5W", "6W", "7W", "8W", "8W", "8W", "东", "东", "9W"}, LatestDraw: domain.Tile("9W")}
				return round
			}(),
			seatIndex:   1,
			winningTile: domain.Tile("9W"),
			selfDraw:    true,
			wantMulti:   2,
			wantReason:  "hun_yi_se",
		},
		{
			name: "peng peng hu",
			round: func() *domain.RoundState {
				round := domain.NewRound(1, 0)
				round.Hands[0].DiscardedTiles = []domain.Tile{"7W"}
				round.Hands[1] = domain.HandState{
					ConcealedTiles: []domain.Tile{"3W", "3W", "3W", "4T", "4T", "5B", "5B", "5B"},
					Melds:          [][]domain.Tile{{"1W", "1W", "1W"}, {"2T", "2T", "2T"}},
					LatestDraw:     domain.Tile("4T"),
				}
				return round
			}(),
			seatIndex:   1,
			winningTile: domain.Tile("4T"),
			selfDraw:    true,
			wantMulti:   2,
			wantReason:  "pengpenghu",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotMulti, gotReason := resolveHuMultiplier(tc.round, tc.seatIndex, tc.winningTile, tc.selfDraw)
			if gotMulti != tc.wantMulti {
				t.Fatalf("expected multiplier %d, got %d", tc.wantMulti, gotMulti)
			}
			if gotReason != tc.wantReason {
				t.Fatalf("expected reason %s, got %s", tc.wantReason, gotReason)
			}
		})
	}
}

func TestListWaitsShowsWinningTilesAndMultiplier(t *testing.T) {
	round := domain.NewRound(1, 0)
	round.Hands[0] = domain.HandState{ConcealedTiles: []domain.Tile{
		"1W", "1W", "5W", "5W", "6W", "7W", "8W", "7B", "8B", "9B", "1T", "2T", "3T",
	}}

	round.Hands[1].ConcealedTiles = []domain.Tile{"1W"}
	waits := ListWaits(round, 0)
	if len(waits) != 2 || waits[0].Tile != "1W" || waits[0].Multiplier != 1 || waits[0].Remaining != 2 || waits[1].Tile != "5W" || waits[1].Multiplier != 1 || waits[1].Remaining != 2 {
		t.Fatalf("unexpected waits %#v", waits)
	}

	round.Hands[1].DiscardedTiles = []domain.Tile{"1W"}
	round.Hands[2].Melds = [][]domain.Tile{{"5W", "5W", "5W"}}
	waits = ListWaits(round, 0)
	if waits[0].Remaining != 1 || waits[1].Remaining != 0 {
		t.Fatalf("unexpected remaining %#v", waits)
	}

	round.Hands[0].ConcealedTiles = append(round.Hands[0].ConcealedTiles, "9T")
	if ListWaits(round, 0) != nil {
		t.Fatal("a 14-tile hand is not tenpai")
	}
}

func TestListWaitsUsesPatternMultiplier(t *testing.T) {
	round := domain.NewRound(1, 0)
	round.Hands[0] = domain.HandState{ConcealedTiles: []domain.Tile{
		"1W", "1W", "1W", "2W", "2W", "2W", "3W", "3W", "3W", "4W", "4W", "5B", "5B",
	}}

	waits := ListWaits(round, 0)
	got := map[domain.Tile]Wait{}
	for _, wait := range waits {
		got[wait.Tile] = wait
	}
	if got["4W"].Multiplier != 2 || got["4W"].Reason != "pengpenghu" || got["5B"].Multiplier != 2 || got["5B"].Reason != "pengpenghu" || got["1W"].Multiplier != 1 {
		t.Fatalf("unexpected waits %#v", waits)
	}
}

func TestClassicHuSupportsCustomBirdCatching(t *testing.T) {
	eng := New()
	round := domain.NewRound(1, 0)
	round.RuleSet = domain.RuleSetClassic
	round.RuleConfig = domain.RoomRuleConfig{ClassicBirdCount: 4}
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 0
	round.ActiveSeatIndices = []int{0, 1}
	// 碰碰胡 2倍 + 牌墙尾部放 4 张码牌：1W(中), 中(经典不中), 东(中), 5T(中) => 共中 3 码
	round.Hands[0] = domain.HandState{
		ConcealedTiles: []domain.Tile{"1W", "1W", "1W", "2T", "2T", "2T", "3B", "3B", "3B", "4W", "4W", "4W", "5B", "5B"},
		DiscardedTiles: []domain.Tile{"9B"},
		LatestDraw:     "5B",
	}
	round.LatestDraw = "5B"
	round.Wall = []domain.Tile{"3B", "5T", "东", "中", "1W"}
	round.RemainingTileCount = len(round.Wall)

	if err := eng.ApplySelfDrawHu(round, 0); err != nil {
		t.Fatalf("ApplySelfDrawHu failed: %v", err)
	}
	if round.Result == nil {
		t.Fatal("expected non-nil round.Result")
	}
	if len(round.Result.BonusTiles) != 4 {
		t.Fatalf("expected 4 bird tiles, got %d (%v)", len(round.Result.BonusTiles), round.Result.BonusTiles)
	}
	if len(round.Result.BonusHitTiles) != 3 {
		t.Fatalf("expected 3 hit bird tiles (1W/东/5T, excluding 中), got %d (%v)", len(round.Result.BonusHitTiles), round.Result.BonusHitTiles)
	}
	// baseScore = 1 + 3 = 4, 碰碰胡 multiplier = 2 => huUnit = 8
	if round.Result.BaseScore != 4 || round.Result.AppliedMultiplier != 2 || round.Result.HuScoreDeltas[0] != 8 || round.Result.HuScoreDeltas[1] != -8 {
		t.Fatalf("unexpected bird settlement: base=%d mult=%d deltas=%#v", round.Result.BaseScore, round.Result.AppliedMultiplier, round.Result.HuScoreDeltas)
	}
}
