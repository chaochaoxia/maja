package engine

import (
	"maja/internal/domain"
	"testing"
)

func TestDiscardCreatesReactionWindowOnlyForOtherActiveSeats(t *testing.T) {
	eng := New()
	round := domain.NewRound(1, 0)
	round.SetActiveSeatIndices([]int{0, 2})
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 0
	round.Hands[0] = domain.HandState{ConcealedTiles: []domain.Tile{"5T"}}
	round.Hands[2] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "1W"}}
	round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "1W"}}

	err := eng.ApplyDiscard(round, 0, domain.Tile("5T"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if round.ReactionWindow == nil {
		t.Fatal("expected reaction window to be created")
	}
	if got := round.ReactionWindow.CandidateActionsBySeat[2]; len(got) == 0 || got[0] != domain.ActionPong {
		t.Fatalf("expected active seat 2 to have pong candidate, got %+v", got)
	}
	if _, exists := round.ReactionWindow.CandidateActionsBySeat[1]; exists {
		t.Fatalf("expected inactive seat 1 to have no candidates, got %+v", round.ReactionWindow.CandidateActionsBySeat)
	}
}

func TestSoloKongAndZimoScoreAsFullTable(t *testing.T) {
	eng := New()
	round := domain.NewRound(1, 0)
	round.SetActiveSeatIndices([]int{0})
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 0
	round.Wall = []domain.Tile{"9W", "8W"}
	round.RemainingTileCount = 2
	round.Hands[0] = domain.HandState{
		ConcealedTiles: []domain.Tile{"5T", "5T", "5T", "5T", "2W"},
		LatestDraw:     "2W",
	}

	if err := eng.ApplyAnKong(round, 0, "5T"); err != nil {
		t.Fatalf("unexpected an kong error: %v", err)
	}
	if round.PendingGangScoreDeltas[0] != 6 || len(round.PendingGangScoreDeltas) != 1 {
		t.Fatalf("expected solo an kong +6 only, got %#v", round.PendingGangScoreDeltas)
	}

	round.Hands[0].Melds = [][]domain.Tile{{"6B", "6B", "6B"}}
	round.Hands[0].ConcealedTiles = []domain.Tile{"6B", "2W"}
	if err := eng.ApplyBuKong(round, 0, "6B"); err != nil {
		t.Fatalf("unexpected bu kong error: %v", err)
	}
	if round.PendingGangScoreDeltas[0] != 9 || len(round.PendingGangScoreDeltas) != 1 {
		t.Fatalf("expected solo bu kong to add +3, got %#v", round.PendingGangScoreDeltas)
	}

	round.GangContextActive = false
	round.LatestDraw = "5W"
	round.Hands[0] = domain.HandState{
		ConcealedTiles: []domain.Tile{"1W", "1W", "5W", "5W", "5W", "6W", "7W", "8W", "7B", "8B", "9B", "1T", "2T", "3T"},
		DiscardedTiles: []domain.Tile{"9W"},
		LatestDraw:     "5W",
	}
	if err := eng.ApplySelfDrawHu(round, 0); err != nil {
		t.Fatalf("unexpected self draw error: %v", err)
	}
	if round.Result.HuScoreDeltas[0] != 18 {
		t.Fatalf("expected solo zimo hu +18, got %#v reason %s", round.Result.HuScoreDeltas, round.Result.AppliedMultiplierReason)
	}
	if round.Result.ScoreDeltas[0] != 27 {
		t.Fatalf("expected hu plus earlier kongs +27, got %#v", round.Result.ScoreDeltas)
	}
}

func TestApplyAnKongConsumesFourTilesAndAddsGangScore(t *testing.T) {
	eng := New()
	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 1
	round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "5T", "5T", "2W"}, LatestDraw: domain.Tile("5T")}

	err := eng.ApplyAnKong(round, 1, domain.Tile("5T"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if round.Phase != domain.RoundPhaseActing {
		t.Fatalf("expected acting phase, got %s", round.Phase)
	}
	if round.CurrentTurnSeatIndex != 1 {
		t.Fatalf("expected current turn seat 1, got %d", round.CurrentTurnSeatIndex)
	}
	if got := len(round.Hands[1].ConcealedTiles); got != 1 {
		t.Fatalf("expected 1 concealed tile left, got %d", got)
	}
	if round.Hands[1].ConcealedTiles[0] != domain.Tile("2W") {
		t.Fatalf("expected concealed tile 2W, got %s", round.Hands[1].ConcealedTiles[0])
	}
	if got := len(round.Hands[1].Melds); got != 1 {
		t.Fatalf("expected 1 meld, got %d", got)
	}
	if got := round.Hands[1].Melds[0]; len(got) != 4 || got[0] != domain.Tile("5T") || got[1] != domain.Tile("5T") || got[2] != domain.Tile("5T") || got[3] != domain.Tile("5T") {
		t.Fatalf("expected an_kong meld [5T 5T 5T 5T], got %+v", got)
	}
	if round.PendingGangScoreDeltas[1] != 6 {
		t.Fatalf("expected seat 1 gang delta +6, got %d", round.PendingGangScoreDeltas[1])
	}
	if round.PendingGangScoreDeltas[0] != -2 || round.PendingGangScoreDeltas[2] != -2 || round.PendingGangScoreDeltas[3] != -2 {
		t.Fatalf("expected other seats -2/-2/-2, got %#v", round.PendingGangScoreDeltas)
	}
}

func TestApplyBuKongExtendsExistingPongAndAddsGangScore(t *testing.T) {
	eng := New()
	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 1
	round.Hands[1] = domain.HandState{
		ConcealedTiles: []domain.Tile{"5T", "2W"},
		Melds:          [][]domain.Tile{{"5T", "5T", "5T"}},
		LatestDraw:     domain.Tile("5T"),
	}

	err := eng.ApplyBuKong(round, 1, domain.Tile("5T"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if round.Phase != domain.RoundPhaseActing {
		t.Fatalf("expected acting phase, got %s", round.Phase)
	}
	if round.CurrentTurnSeatIndex != 1 {
		t.Fatalf("expected current turn seat 1, got %d", round.CurrentTurnSeatIndex)
	}
	if got := len(round.Hands[1].ConcealedTiles); got != 1 {
		t.Fatalf("expected 1 concealed tile left, got %d", got)
	}
	if round.Hands[1].ConcealedTiles[0] != domain.Tile("2W") {
		t.Fatalf("expected concealed tile 2W, got %s", round.Hands[1].ConcealedTiles[0])
	}
	if got := len(round.Hands[1].Melds); got != 1 {
		t.Fatalf("expected 1 meld, got %d", got)
	}
	if got := round.Hands[1].Melds[0]; len(got) != 4 || got[0] != domain.Tile("5T") || got[1] != domain.Tile("5T") || got[2] != domain.Tile("5T") || got[3] != domain.Tile("5T") {
		t.Fatalf("expected bu_kong meld [5T 5T 5T 5T], got %+v", got)
	}
	if round.PendingGangScoreDeltas[1] != 3 {
		t.Fatalf("expected seat 1 gang delta +3, got %d", round.PendingGangScoreDeltas[1])
	}
	if round.PendingGangScoreDeltas[0] != -1 || round.PendingGangScoreDeltas[2] != -1 || round.PendingGangScoreDeltas[3] != -1 {
		t.Fatalf("expected other seats -1/-1/-1, got %#v", round.PendingGangScoreDeltas)
	}
}

func TestApplyAnKongDrawsSupplementTileFromWall(t *testing.T) {
	eng := New()
	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 1
	round.Wall = []domain.Tile{"8W", "9W"}
	round.RemainingTileCount = 2
	round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "5T", "5T", "2W"}, LatestDraw: domain.Tile("5T")}

	err := eng.ApplyAnKong(round, 1, domain.Tile("5T"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := len(round.Hands[1].ConcealedTiles); got != 2 {
		t.Fatalf("expected 2 concealed tiles after supplement draw, got %d", got)
	}
	if round.Hands[1].ConcealedTiles[1] != domain.Tile("9W") {
		t.Fatalf("expected supplement draw 9W, got %s", round.Hands[1].ConcealedTiles[1])
	}
	if round.Hands[1].LatestDraw != domain.Tile("9W") {
		t.Fatalf("expected hand latest draw 9W, got %s", round.Hands[1].LatestDraw)
	}
	if round.LatestDraw != domain.Tile("9W") {
		t.Fatalf("expected round latest draw 9W, got %s", round.LatestDraw)
	}
	if round.RemainingTileCount != 1 {
		t.Fatalf("expected remaining tile count 1, got %d", round.RemainingTileCount)
	}
}

func TestApplyDiscardSkipsInactiveSeatsWhenEvaluatingTieCandidates(t *testing.T) {
	eng := New()
	round := domain.NewRound(1, 0)
	round.SetActiveSeatIndices([]int{0, 2, 3})
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 0
	round.Hands[0] = domain.HandState{ConcealedTiles: []domain.Tile{"5T"}}
	round.Hands[2] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "1W"}}
	round.Hands[3] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "1B"}}
	round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "9W"}}

	err := eng.ApplyDiscard(round, 0, domain.Tile("5T"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if round.ReactionWindow == nil {
		t.Fatal("expected reaction window to be created")
	}
	if got := round.ReactionWindow.CandidateActionsBySeat[2]; len(got) != 1 || got[0] != domain.ActionPong {
		t.Fatalf("expected active seat 2 to have pong candidate, got %+v", got)
	}
	if got := round.ReactionWindow.CandidateActionsBySeat[3]; len(got) != 1 || got[0] != domain.ActionPong {
		t.Fatalf("expected active seat 3 to have pong candidate, got %+v", got)
	}
	if _, exists := round.ReactionWindow.CandidateActionsBySeat[1]; exists {
		t.Fatalf("expected inactive seat 1 to have no candidates, got %+v", round.ReactionWindow.CandidateActionsBySeat)
	}
}

func TestApplyBuKongCreatesQiangBuGangReactionWindowWhenOthersCanHu(t *testing.T) {
	eng := New()
	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 1
	round.Hands[1] = domain.HandState{
		ConcealedTiles: []domain.Tile{"5T", "2W"},
		Melds:          [][]domain.Tile{{"5T", "5T", "5T"}},
		LatestDraw:     domain.Tile("5T"),
	}
	round.Hands[2] = domain.HandState{
		ConcealedTiles: []domain.Tile{"3W", "3W", "4T", "6T", "5B", "5B", "5B"},
		Melds:          [][]domain.Tile{{"1W", "1W", "1W"}, {"2T", "2T", "2T"}},
	}

	err := eng.ApplyBuKong(round, 1, domain.Tile("5T"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if round.Phase != domain.RoundPhaseResponding {
		t.Fatalf("expected responding phase, got %s", round.Phase)
	}
	if round.ReactionWindow == nil {
		t.Fatal("expected qiang bu gang reaction window")
	}
	if round.ReactionWindow.SourceSeatIndex != 1 {
		t.Fatalf("expected source seat 1, got %d", round.ReactionWindow.SourceSeatIndex)
	}
	if round.ReactionWindow.Tile != domain.Tile("5T") {
		t.Fatalf("expected reaction tile 5T, got %s", round.ReactionWindow.Tile)
	}
	if got := round.ReactionWindow.CandidateActionsBySeat[2]; len(got) != 1 || got[0] != domain.ActionHu {
		t.Fatalf("expected seat 2 hu candidate, got %+v", got)
	}
}

func TestApplyDiscardWithoutReactionCandidatesAdvancesImmediately(t *testing.T) {
	eng := New()
	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 0
	round.Wall = []domain.Tile{"9W", "8W"}
	round.RemainingTileCount = 2
	round.Hands[0] = domain.HandState{ConcealedTiles: []domain.Tile{"1W"}}
	round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"2W"}}

	if err := eng.ApplyDiscard(round, 0, domain.Tile("1W")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if round.Phase != domain.RoundPhaseActing {
		t.Fatalf("expected acting phase to resume immediately, got %s", round.Phase)
	}
	if round.CurrentTurnSeatIndex != 1 {
		t.Fatalf("expected next seat 1, got %d", round.CurrentTurnSeatIndex)
	}
	if round.Hands[1].LatestDraw != domain.Tile("8W") {
		t.Fatalf("expected next seat to draw 8W, got %s", round.Hands[1].LatestDraw)
	}
}

func TestResolveBuKongWindowPassDrawsSupplementTileAndKeepsTurn(t *testing.T) {
	eng := New()
	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseResponding
	round.CurrentTurnSeatIndex = 1
	round.Wall = []domain.Tile{"8W", "2W"}
	round.RemainingTileCount = 2
	round.Hands[1] = domain.HandState{Melds: [][]domain.Tile{{"5T", "5T", "5T", "5T"}}}
	round.ReactionWindow = &domain.ReactionWindow{
		WindowID:        "rw-bu-kong",
		SourceSeatIndex: 1,
		Tile:            domain.Tile("5T"),
		CandidateActionsBySeat: map[int][]domain.ActionType{
			2: {domain.ActionPass},
		},
		ResponsesBySeat: map[int]domain.ActionType{
			2: domain.ActionPass,
		},
	}

	err := eng.ResolveReactionWindow(round)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if round.Phase != domain.RoundPhaseActing {
		t.Fatalf("expected acting phase, got %s", round.Phase)
	}
	if round.CurrentTurnSeatIndex != 1 {
		t.Fatalf("expected current turn seat 1, got %d", round.CurrentTurnSeatIndex)
	}
	if got := len(round.Hands[1].ConcealedTiles); got != 1 {
		t.Fatalf("expected 1 concealed tile after supplement draw, got %d", got)
	}
	if round.Hands[1].ConcealedTiles[0] != domain.Tile("2W") {
		t.Fatalf("expected supplement draw 2W, got %s", round.Hands[1].ConcealedTiles[0])
	}
	if round.Hands[1].LatestDraw != domain.Tile("2W") {
		t.Fatalf("expected latest draw 2W, got %s", round.Hands[1].LatestDraw)
	}
	if !round.GangContextActive || round.GangContextSeat != 1 || round.GangContextDiscarded {
		t.Fatalf("expected active gang context for seat 1, got active=%v seat=%d discarded=%v", round.GangContextActive, round.GangContextSeat, round.GangContextDiscarded)
	}
}

func TestApplySelfDrawHuUsesGangShangHuaMultiplier(t *testing.T) {
	eng := New()
	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 1
	round.LatestDraw = domain.Tile("4T")
	round.Hands[1] = domain.HandState{
		ConcealedTiles: []domain.Tile{"3W", "3W", "3W", "4T", "4T", "5B", "5B", "5B"},
		Melds:          [][]domain.Tile{{"1W", "1W", "1W"}, {"2T", "2T", "2T"}},
		LatestDraw:     domain.Tile("4T"),
	}
	round.PendingGangScoreDeltas = map[int]int{0: -1, 1: 3, 2: -1, 3: -1}
	round.GangContextActive = true
	round.GangContextSeat = 1
	round.GangContextDiscarded = false

	err := eng.ApplySelfDrawHu(round, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if round.Phase != domain.RoundPhaseSettling {
		t.Fatalf("expected settling phase, got %s", round.Phase)
	}
	if round.Result == nil {
		t.Fatal("expected round result to be created")
	}
	if round.Result.WinType != "self_draw_hu" {
		t.Fatalf("expected win type self_draw_hu, got %s", round.Result.WinType)
	}
	if round.Result.PaymentType != "zimo" {
		t.Fatalf("expected payment type zimo, got %s", round.Result.PaymentType)
	}
	if round.Result.AppliedMultiplier != 2 {
		t.Fatalf("expected multiplier 2, got %d", round.Result.AppliedMultiplier)
	}
	if round.Result.AppliedMultiplierReason != "gang_shang_hua" {
		t.Fatalf("expected reason gang_shang_hua, got %s", round.Result.AppliedMultiplierReason)
	}
}

func TestApplySelfDrawHuRejectsNonWinningHand(t *testing.T) {
	eng := New()
	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 1
	round.LatestDraw = domain.Tile("2W")
	round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"2W"}, LatestDraw: domain.Tile("2W")}

	err := eng.ApplySelfDrawHu(round, 1)
	if err == nil {
		t.Fatal("expected non-winning self draw hu to be rejected")
	}
}

func TestResolveReactionWindowUsesGangHouDianPaoMultiplier(t *testing.T) {
	eng := New()
	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseResponding
	round.PendingGangScoreDeltas = map[int]int{0: -1, 1: 3, 2: -1, 3: -1}
	round.GangContextActive = true
	round.GangContextSeat = 1
	round.GangContextDiscarded = true
	round.ReactionWindow = &domain.ReactionWindow{
		WindowID:        "rw-1",
		SourceSeatIndex: 1,
		Tile:            domain.Tile("2W"),
		CandidateActionsBySeat: map[int][]domain.ActionType{
			2: {domain.ActionHu},
		},
		ResponsesBySeat: map[int]domain.ActionType{
			2: domain.ActionHu,
		},
	}

	err := eng.ResolveReactionWindow(round)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if round.Result == nil {
		t.Fatal("expected round result to be created")
	}
	if round.Result.PaymentType != "dianpao" {
		t.Fatalf("expected payment type dianpao, got %s", round.Result.PaymentType)
	}
	if round.Result.AppliedMultiplier != 2 {
		t.Fatalf("expected multiplier 2, got %d", round.Result.AppliedMultiplier)
	}
	if round.Result.AppliedMultiplierReason != "gang_hou_dian_pao" {
		t.Fatalf("expected reason gang_hou_dian_pao, got %s", round.Result.AppliedMultiplierReason)
	}
	if round.Result.HuScoreDeltas[2] != 12 || round.Result.HuScoreDeltas[1] != -12 {
		t.Fatalf("unexpected hu score deltas: %#v", round.Result.HuScoreDeltas)
	}
	if round.Result.GangScoreDeltas[1] != 3 {
		t.Fatalf("expected source keep gang score +3, got %#v", round.Result.GangScoreDeltas)
	}
}

func TestQiangBuGangDropsOnlyTheRobbedKongScore(t *testing.T) {
	eng := New()
	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseResponding
	round.Hands[1] = domain.HandState{Melds: [][]domain.Tile{{"5T", "5T", "5T", "5T"}}}
	round.PendingGangScoreDeltas = map[int]int{0: 5, 1: 1, 2: -3, 3: -3}
	round.ReactionWindow = &domain.ReactionWindow{
		WindowID:        "rw-bu-kong",
		SourceSeatIndex: 1,
		Tile:            domain.Tile("5T"),
		CandidateActionsBySeat: map[int][]domain.ActionType{
			2: {domain.ActionHu},
		},
		ResponsesBySeat: map[int]domain.ActionType{
			2: domain.ActionHu,
		},
	}

	if err := eng.ResolveReactionWindow(round); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if round.Result.GangScoreDeltas[0] != 6 || round.Result.GangScoreDeltas[1] != -2 || round.Result.GangScoreDeltas[2] != -2 || round.Result.GangScoreDeltas[3] != -2 {
		t.Fatalf("expected earlier an kong to remain, got %#v", round.Result.GangScoreDeltas)
	}
	if round.Result.ScoreDeltas[0] != 6 {
		t.Fatalf("expected earlier kong score folded into seat 0, got %#v", round.Result.ScoreDeltas)
	}
}
