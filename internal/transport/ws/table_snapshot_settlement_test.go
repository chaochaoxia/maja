package ws

import (
	"strings"
	"testing"

	"maja/internal/domain"
	"maja/internal/runtime"
)

func TestSettlementHandsFollowSeatOrderAndSeparateTheWinningTile(t *testing.T) {
	room := &domain.Room{
		RoomCode:    "824613",
		TotalRounds: 8,
		Seats: [4]domain.Seat{
			{SeatIndex: 0, PlayerID: "self", Nickname: "你"},
			{SeatIndex: 1, PlayerID: "right", Nickname: "林叔"},
			{SeatIndex: 2, PlayerID: "top", Nickname: "阿强"},
			{SeatIndex: 3, PlayerID: "left", Nickname: "阿发"},
		},
	}
	round := domain.NewRound(3, 0)
	round.Phase = domain.RoundPhaseSettling
	round.Hands[0] = domain.HandState{
		Melds:          [][]domain.Tile{{"1W", "1W", "1W"}},
		ConcealedTiles: []domain.Tile{"6B", "6B", "6B", "白"},
		LatestDraw:     "白",
	}
	round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"2W"}}
	round.Hands[2] = domain.HandState{ConcealedTiles: []domain.Tile{"3W"}}
	round.Hands[3] = domain.HandState{ConcealedTiles: []domain.Tile{"4W"}}
	round.Result = &domain.RoundResult{
		WinnerSeats: []int{0},
		PaymentType: "zimo",
		BonusTile:   "白",
		ScoreDeltas: map[int]int{0: 6, 1: -2, 2: -2, 3: -2},
	}

	snapshot, ok := BuildTableSnapshot(room, round, "self", runtime.TimeoutSnapshot{})
	if !ok || snapshot.RoundResult == nil {
		t.Fatal("expected round result")
	}
	hands := snapshot.RoundResult.Hands
	if len(hands) != 4 {
		t.Fatalf("expected 4 hands, got %d", len(hands))
	}
	if hands[0].SeatLabel != "本家" || !hands[0].Winner || hands[0].WinningTile != "白" {
		t.Fatalf("expected self winning hand, got %+v", hands[0])
	}
	if len(hands[0].Concealed) != 3 || hands[0].Concealed[0] != "6筒" {
		t.Fatalf("expected winning tile removed from concealed, got %+v", hands[0].Concealed)
	}
	if hands[1].SeatLabel != "下家" || hands[1].Nickname != "林叔" || hands[1].WinningTile != "" {
		t.Fatalf("expected right seat without a winning tile, got %+v", hands[1])
	}
	if hands[2].SeatLabel != "对家" || hands[3].SeatLabel != "上家" {
		t.Fatalf("expected opposite then previous, got %+v %+v", hands[2], hands[3])
	}
}

func TestSettlementHandsSortConcealedTilesAndMelds(t *testing.T) {
	room := &domain.Room{
		RoomCode: "824613",
		Seats: [4]domain.Seat{
			{SeatIndex: 0, PlayerID: "self", Nickname: "你"},
			{SeatIndex: 1, PlayerID: "right", Nickname: "林叔"},
		},
	}
	round := domain.NewRound(1, 0)
	round.SetActiveSeatIndices([]int{0, 1})
	round.Phase = domain.RoundPhaseSettling
	round.Hands[1] = domain.HandState{
		Melds:          [][]domain.Tile{{"3W", "1W", "2W"}},
		ConcealedTiles: []domain.Tile{"东", "3T", "2B", "1W"},
	}
	round.Result = &domain.RoundResult{
		IsLiuju:     true,
		ScoreDeltas: map[int]int{},
	}

	snapshot, ok := BuildTableSnapshot(room, round, "self", runtime.TimeoutSnapshot{})
	if !ok || snapshot.RoundResult == nil {
		t.Fatal("expected round result")
	}
	var hand TableSettlementHand
	for _, item := range snapshot.RoundResult.Hands {
		if item.Nickname == "林叔" {
			hand = item
		}
	}
	if len(hand.Melds) != 1 || strings.Join(hand.Melds[0], "") != "1万2万3万" {
		t.Fatalf("expected meld sorted as 1万2万3万, got %+v", hand.Melds)
	}
	if strings.Join(hand.Concealed, "") != "1万2筒3条东" {
		t.Fatalf("expected concealed sorted 万筒条字, got %+v", hand.Concealed)
	}
}

func TestDiscardWinShowsTheClaimedTileWithoutRemovingItFromTheHand(t *testing.T) {
	room := &domain.Room{
		RoomCode: "824613",
		Seats: [4]domain.Seat{
			{SeatIndex: 0, PlayerID: "self", Nickname: "你"},
			{SeatIndex: 1, PlayerID: "right", Nickname: "林叔"},
		},
	}
	round := domain.NewRound(1, 0)
	round.SetActiveSeatIndices([]int{0, 1})
	round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T"}}
	round.Result = &domain.RoundResult{
		WinnerSeats: []int{1},
		PaymentType: "dianpao",
		BonusTile:   "5T",
		ScoreDeltas: map[int]int{1: 2},
	}

	snapshot, ok := BuildTableSnapshot(room, round, "self", runtime.TimeoutSnapshot{})
	if !ok || snapshot.RoundResult == nil {
		t.Fatal("expected round result")
	}
	var winner TableSettlementHand
	for _, hand := range snapshot.RoundResult.Hands {
		if hand.Winner {
			winner = hand
		}
	}
	if winner.SeatLabel != "下家" || winner.WinningTile != "5条" {
		t.Fatalf("expected right player win on 5条, got %+v", winner)
	}
	if len(winner.Concealed) != 2 {
		t.Fatalf("expected claimed tile to stay out of the closed hand, got %+v", winner.Concealed)
	}
}

func TestActingLuxurySevenPairsOffersBothHuAndAnKong(t *testing.T) {
	room := &domain.Room{
		RoomCode: "935814",
		RuleSet:  domain.RuleSetClassic,
		Seats: [4]domain.Seat{
			{SeatIndex: 0, PlayerID: "self", Nickname: "回归基本功"},
		},
	}
	round := domain.NewRound(1, 0)
	round.SetActiveSeatIndices([]int{0})
	round.Phase = domain.RoundPhaseActing
	round.CurrentTurnSeatIndex = 0
	round.RemainingTileCount = 66
	round.Hands[0] = domain.HandState{
		ConcealedTiles: []domain.Tile{"3W", "3W", "5W", "5W", "6W", "6W", "1B", "1B", "2T", "2T", "3T", "3T", "3T", "3T"},
		LatestDraw:     "3T",
	}

	snapshot, ok := BuildTableSnapshot(room, round, "self", runtime.TimeoutSnapshot{})
	if !ok {
		t.Fatal("expected table snapshot")
	}
	var hasHu, hasAnKong bool
	for _, action := range snapshot.SelfActions {
		if action.Type == string(domain.ActionHu) {
			hasHu = true
		}
		if action.Type == string(domain.ActionAnKong) {
			hasAnKong = true
		}
	}
	if !hasHu || !hasAnKong {
		t.Fatalf("expected both hu and an_kong actions for luxury seven pairs, got %+v", snapshot.SelfActions)
	}
	if got := multiplierReasonLabel("hao_hua_qi_dui"); got != "豪华七小对" {
		t.Fatalf("expected 豪华七小对, got %s", got)
	}
	if got := multiplierReasonLabel("shuang_long_qi_dui"); got != "双龙七对" {
		t.Fatalf("expected 双龙七对, got %s", got)
	}
	if got := multiplierReasonLabel("san_long_qi_dui"); got != "三龙七对" {
		t.Fatalf("expected 三龙七对, got %s", got)
	}
}
