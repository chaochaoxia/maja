package engine

import (
    "maja/internal/domain"
    "testing"
)

func TestApplyDiscardRemovesTileAndAppendsDiscardPile(t *testing.T) {
    eng := New()
    round := domain.NewRound(1, 0)
    round.Phase = domain.RoundPhaseActing
    round.CurrentTurnSeatIndex = 0
    round.Hands[0] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "2W"}}
    round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "1W"}}

    err := eng.ApplyDiscard(round, 0, domain.Tile("5T"))
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if round.LatestDiscard != domain.Tile("5T") {
        t.Fatalf("expected latest discard 5T, got %s", round.LatestDiscard)
    }
    if got := len(round.Hands[0].ConcealedTiles); got != 1 {
        t.Fatalf("expected 1 concealed tile left, got %d", got)
    }
    if round.Hands[0].ConcealedTiles[0] != domain.Tile("2W") {
        t.Fatalf("expected concealed tile 2W, got %s", round.Hands[0].ConcealedTiles[0])
    }
    if got := len(round.Hands[0].DiscardedTiles); got != 1 {
        t.Fatalf("expected 1 discarded tile, got %d", got)
    }
    if round.Hands[0].DiscardedTiles[0] != domain.Tile("5T") {
        t.Fatalf("expected discarded tile 5T, got %s", round.Hands[0].DiscardedTiles[0])
    }
}

func TestResolveReactionChoosesPongWhenNoHigherPriorityExists(t *testing.T) {
    eng := New()
    round := domain.NewRound(1, 0)
    round.Phase = domain.RoundPhaseResponding
    round.LatestDiscard = domain.Tile("5T")
    round.Hands[0] = domain.HandState{DiscardedTiles: []domain.Tile{"5T"}}
    round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "2W"}}
    round.ReactionWindow = &domain.ReactionWindow{
        WindowID:        "rw-1",
        SourceSeatIndex: 0,
        Tile:            domain.Tile("5T"),
        CandidateActionsBySeat: map[int][]domain.ActionType{
            1: {domain.ActionPong},
        },
        ResponsesBySeat: map[int]domain.ActionType{},
    }

    err := eng.ApplyReaction(round, 1, "rw-1", domain.ActionPong)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    err = eng.ResolveReactionWindow(round)
    if err != nil {
        t.Fatalf("unexpected resolve error: %v", err)
    }
    if round.CurrentTurnSeatIndex != 1 {
        t.Fatalf("expected turn to move to seat 1, got %d", round.CurrentTurnSeatIndex)
    }
    if round.Phase != domain.RoundPhaseActing {
        t.Fatalf("expected acting phase, got %s", round.Phase)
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
    if got := round.Hands[1].Melds[0]; len(got) != 3 || got[0] != domain.Tile("5T") || got[1] != domain.Tile("5T") || got[2] != domain.Tile("5T") {
        t.Fatalf("expected pong meld [5T 5T 5T], got %+v", got)
    }
    if got := len(round.Hands[0].DiscardedTiles); got != 0 {
        t.Fatalf("expected source discard pile to be empty after pong, got %d", got)
    }
}

func TestResolveReactionChoosesMingKongWhenNoHigherPriorityExists(t *testing.T) {
    eng := New()
    round := domain.NewRound(1, 0)
    round.Phase = domain.RoundPhaseResponding
    round.LatestDiscard = domain.Tile("5T")
    round.Hands[0] = domain.HandState{DiscardedTiles: []domain.Tile{"5T"}}
    round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "5T", "2W"}}
    round.ReactionWindow = &domain.ReactionWindow{
        WindowID:        "rw-1",
        SourceSeatIndex: 0,
        Tile:            domain.Tile("5T"),
        CandidateActionsBySeat: map[int][]domain.ActionType{
            1: {domain.ActionMingKong},
        },
        ResponsesBySeat: map[int]domain.ActionType{},
    }

    err := eng.ApplyReaction(round, 1, "rw-1", domain.ActionMingKong)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    err = eng.ResolveReactionWindow(round)
    if err != nil {
        t.Fatalf("unexpected resolve error: %v", err)
    }
    if round.CurrentTurnSeatIndex != 1 {
        t.Fatalf("expected turn to move to seat 1, got %d", round.CurrentTurnSeatIndex)
    }
    if round.Phase != domain.RoundPhaseActing {
        t.Fatalf("expected acting phase, got %s", round.Phase)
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
        t.Fatalf("expected ming_kong meld [5T 5T 5T 5T], got %+v", got)
    }
    if got := len(round.Hands[0].DiscardedTiles); got != 0 {
        t.Fatalf("expected source discard pile to be empty after ming_kong, got %d", got)
    }
    if round.PendingGangScoreDeltas[1] != 2 || round.PendingGangScoreDeltas[0] != -2 {
        t.Fatalf("expected ming_kong gang deltas +2/-2, got %#v", round.PendingGangScoreDeltas)
    }
}

func TestFollowDealerAwardsDealerPaymentWhenAllOtherActiveSeatsFollow(t *testing.T) {
    eng := New()
    round := domain.NewRound(1, 0)
    round.SetActiveSeatIndices([]int{0, 2, 3})
    round.Phase = domain.RoundPhaseActing
    round.CurrentTurnSeatIndex = 0
    round.Wall = []domain.Tile{"1W", "1T", "1B", "东"}
    round.RemainingTileCount = 4
    round.Hands[0] = domain.HandState{ConcealedTiles: []domain.Tile{"3W"}}
    round.Hands[2] = domain.HandState{ConcealedTiles: []domain.Tile{"3W"}}
    round.Hands[3] = domain.HandState{ConcealedTiles: []domain.Tile{"3W"}}

    if err := eng.ApplyDiscard(round, 0, domain.Tile("3W")); err != nil {
        t.Fatalf("unexpected dealer discard error: %v", err)
    }
    if err := eng.ResolveReactionWindow(round); err != nil {
        t.Fatalf("unexpected resolve after dealer discard error: %v", err)
    }

    if err := eng.ApplyDiscard(round, 2, domain.Tile("3W")); err != nil {
        t.Fatalf("unexpected seat2 discard error: %v", err)
    }
    if err := eng.ResolveReactionWindow(round); err != nil {
        t.Fatalf("unexpected resolve after seat2 discard error: %v", err)
    }

    if err := eng.ApplyDiscard(round, 3, domain.Tile("3W")); err != nil {
        t.Fatalf("unexpected seat3 discard error: %v", err)
    }
    if err := eng.ResolveReactionWindow(round); err != nil {
        t.Fatalf("unexpected resolve after seat3 discard error: %v", err)
    }

    if round.PendingFollowDealerScoreDeltas[0] != -2 {
        t.Fatalf("expected dealer -2, got %#v", round.PendingFollowDealerScoreDeltas)
    }
    if round.PendingFollowDealerScoreDeltas[2] != 1 || round.PendingFollowDealerScoreDeltas[3] != 1 {
        t.Fatalf("expected followers +1/+1, got %#v", round.PendingFollowDealerScoreDeltas)
    }
    if _, exists := round.PendingFollowDealerScoreDeltas[1]; exists {
        t.Fatalf("expected inactive seat 1 to be absent, got %#v", round.PendingFollowDealerScoreDeltas)
    }
}

func TestFollowDealerDoesNotAwardAfterMingKongInterruptsFirstCycle(t *testing.T) {
    eng := New()
    round := domain.NewRound(1, 0)
    round.Phase = domain.RoundPhaseActing
    round.CurrentTurnSeatIndex = 0
    round.Hands[0] = domain.HandState{ConcealedTiles: []domain.Tile{"5T"}}
    round.Hands[1] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "5T", "2W"}}

    if err := eng.ApplyDiscard(round, 0, domain.Tile("5T")); err != nil {
        t.Fatalf("unexpected dealer discard error: %v", err)
    }
    if err := eng.ApplyReaction(round, 1, "rw-1", domain.ActionMingKong); err != nil {
        t.Fatalf("unexpected ming_kong reaction error: %v", err)
    }
    if err := eng.ResolveReactionWindow(round); err != nil {
        t.Fatalf("unexpected resolve error: %v", err)
    }

    if len(round.PendingFollowDealerScoreDeltas) != 0 {
        t.Fatalf("expected no follow dealer score after ming_kong interrupt, got %#v", round.PendingFollowDealerScoreDeltas)
    }
    if round.FollowDealerActive {
        t.Fatal("expected follow dealer tracking to stop after ming_kong interrupt")
    }
}

func TestResolveReactionPicksNextSeatInSparseRingForSamePriorityResponses(t *testing.T) {
    eng := New()
    round := domain.NewRound(1, 3)
    round.SetActiveSeatIndices([]int{0, 2, 3})
    round.Phase = domain.RoundPhaseResponding
    round.CurrentTurnSeatIndex = 3
    round.LatestDiscard = domain.Tile("5T")
    round.Hands[3] = domain.HandState{DiscardedTiles: []domain.Tile{"5T"}}
    round.Hands[0] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "1W"}}
    round.Hands[2] = domain.HandState{ConcealedTiles: []domain.Tile{"5T", "5T", "1B"}}
    round.ReactionWindow = &domain.ReactionWindow{
        WindowID:        "rw-1",
        SourceSeatIndex: 3,
        Tile:            domain.Tile("5T"),
        CandidateActionsBySeat: map[int][]domain.ActionType{
            0: {domain.ActionPong},
            2: {domain.ActionPong},
        },
        ResponsesBySeat: map[int]domain.ActionType{
            0: domain.ActionPong,
            2: domain.ActionPong,
        },
    }

    err := eng.ResolveReactionWindow(round)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if round.CurrentTurnSeatIndex != 0 {
        t.Fatalf("expected clockwise next active seat 0 to win tie, got %d", round.CurrentTurnSeatIndex)
    }
    if got := len(round.Hands[0].Melds); got != 1 {
        t.Fatalf("expected seat 0 to claim pong meld, got %d melds", got)
    }
    if got := len(round.Hands[2].Melds); got != 0 {
        t.Fatalf("expected seat 2 to lose tie and keep 0 melds, got %d", got)
    }
}

func TestResolveReactionAdvancesTurnWithinActiveSeatRingWhenAllCandidatesPass(t *testing.T) {
    eng := New()
    round := domain.NewRound(1, 0)
    round.SetActiveSeatIndices([]int{0, 2})
    round.Phase = domain.RoundPhaseResponding
    round.CurrentTurnSeatIndex = 0
    round.Wall = []domain.Tile{"3W", "8T"}
    round.RemainingTileCount = 2
    round.Hands[2] = domain.HandState{ConcealedTiles: []domain.Tile{"1W", "2W"}}
    round.ReactionWindow = &domain.ReactionWindow{
        WindowID:        "rw-1",
        SourceSeatIndex: 0,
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
    if round.CurrentTurnSeatIndex != 2 {
        t.Fatalf("expected turn to move to seat 2, got %d", round.CurrentTurnSeatIndex)
    }
    if round.ReactionWindow == nil || !round.ReactionWindow.Resolved {
        t.Fatal("expected reaction window to be resolved")
    }
    if round.Result != nil {
        t.Fatal("expected round result to remain nil")
    }
    if got := round.Hands[2].LatestDraw; got != domain.Tile("8T") {
        t.Fatalf("expected seat 2 latest draw 8T, got %s", got)
    }
    if got := len(round.Hands[2].ConcealedTiles); got != 3 {
        t.Fatalf("expected seat 2 concealed tiles 3 after draw, got %d", got)
    }
    if round.RemainingTileCount != 1 {
        t.Fatalf("expected remaining tile count 1, got %d", round.RemainingTileCount)
    }
}

func TestResolveReactionSettlesLiujuWhenWallIsEmptyAfterAllCandidatesPass(t *testing.T) {
    eng := New()
    round := domain.NewRound(1, 0)
    round.Phase = domain.RoundPhaseResponding
    round.CurrentTurnSeatIndex = 0
    round.Wall = []domain.Tile{}
    round.RemainingTileCount = 0
    round.ReactionWindow = &domain.ReactionWindow{
        WindowID:        "rw-1",
        SourceSeatIndex: 0,
        Tile:            domain.Tile("5T"),
        CandidateActionsBySeat: map[int][]domain.ActionType{
            1: {domain.ActionPass},
            2: {domain.ActionPass},
            3: {domain.ActionPass},
        },
        ResponsesBySeat: map[int]domain.ActionType{
            1: domain.ActionPass,
            2: domain.ActionPass,
            3: domain.ActionPass,
        },
    }

    err := eng.ResolveReactionWindow(round)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if round.Phase != domain.RoundPhaseSettling {
        t.Fatalf("expected settling phase, got %s", round.Phase)
    }
    if round.Result == nil {
        t.Fatal("expected liuju result to be created")
    }
    if !round.Result.IsLiuju {
        t.Fatal("expected result to be liuju")
    }
    if len(round.Result.WinnerSeats) != 0 {
        t.Fatalf("expected no winners on liuju, got %#v", round.Result.WinnerSeats)
    }
}
