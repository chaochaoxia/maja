package rules

import "testing"

func TestHigherPriorityChoosesHuOverPong(t *testing.T) {
    if ComparePriority("hu", "pong") <= 0 {
        t.Fatal("expected hu to outrank pong")
    }
}

func TestClockwiseTieBreakStartsFromNextSeat(t *testing.T) {
    winner := ResolveClockwiseTie(1, []int{3, 2})
    if winner != 2 {
        t.Fatalf("expected seat 2, got %d", winner)
    }
}
