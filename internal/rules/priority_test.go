package rules

import "testing"

func TestHigherPriorityChoosesHuOverPong(t *testing.T) {
    if ComparePriority("hu", "pong") <= 0 {
        t.Fatal("expected hu to outrank pong")
    }
}

func TestClockwiseTieBreakStartsFromNextSeat(t *testing.T) {
    winner := ResolveClockwiseTie(1, []int{3, 2}, []int{0, 1, 2, 3})
    if winner != 2 {
        t.Fatalf("expected seat 2, got %d", winner)
    }
}

func TestClockwiseTieBreakUsesActiveSeatRing(t *testing.T) {
    winner := ResolveClockwiseTie(0, []int{3, 1}, []int{0, 1, 3})
    if winner != 1 {
        t.Fatalf("expected seat 1, got %d", winner)
    }
}

func TestClockwiseTieBreakUsesSparseTwoPlayerRing(t *testing.T) {
    winner := ResolveClockwiseTie(0, []int{2}, []int{0, 2})
    if winner != 2 {
        t.Fatalf("expected seat 2, got %d", winner)
    }
}

func TestClockwiseTieBreakSkipsInactiveGapInThreePlayerRing(t *testing.T) {
    winner := ResolveClockwiseTie(3, []int{0, 2}, []int{0, 2, 3})
    if winner != 0 {
        t.Fatalf("expected seat 0, got %d", winner)
    }
}
