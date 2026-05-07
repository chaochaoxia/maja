package runtime

import (
	"maja/internal/domain"
	"testing"
)

func TestRoomRuntimeMutateCurrentRoundSchedulesTimeout(t *testing.T) {
	runtime := &RoomRuntime{}
	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseActing
	runtime.SetCurrentRound(round)

	_, timeout, err := runtime.MutateCurrentRound(func(current *domain.RoundState) error {
		current.CurrentTurnSeatIndex = 1
		return nil
	}, func(current *domain.RoundState) TimeoutPlan {
		return TimeoutPlan{TimeoutSeconds: 15, TimeoutAction: TimeoutActionAutoDiscard}
	})
	if err != nil {
		t.Fatalf("unexpected mutate error: %v", err)
	}
	if timeout.TimeoutAction != TimeoutActionAutoDiscard {
		t.Fatalf("expected timeout action auto_discard, got %s", timeout.TimeoutAction)
	}
	if timeout.TimeoutSeconds != 15 {
		t.Fatalf("expected timeout seconds 15, got %d", timeout.TimeoutSeconds)
	}
	if timeout.Version == 0 {
		t.Fatal("expected timeout version to be assigned")
	}
	if timeout.DeadlineAt.IsZero() {
		t.Fatal("expected timeout deadline to be assigned")
	}

	snapshot := runtime.SnapshotTimeout()
	if snapshot.Version != timeout.Version {
		t.Fatalf("expected timeout version %d, got %d", timeout.Version, snapshot.Version)
	}
}

func TestRoomRuntimeApplyTimeoutMutationIgnoresStaleVersion(t *testing.T) {
	runtime := &RoomRuntime{}
	round := domain.NewRound(1, 0)
	round.Phase = domain.RoundPhaseActing
	runtime.SetCurrentRound(round)

	_, timeout, err := runtime.MutateCurrentRound(func(current *domain.RoundState) error {
		return nil
	}, func(current *domain.RoundState) TimeoutPlan {
		return TimeoutPlan{TimeoutSeconds: 15, TimeoutAction: TimeoutActionAutoDiscard}
	})
	if err != nil {
		t.Fatalf("unexpected mutate error: %v", err)
	}

	applied, _, _, err := runtime.ApplyTimeoutMutation(timeout.Version-1, func(current *domain.RoundState) error {
		current.Finished = true
		return nil
	}, func(current *domain.RoundState) TimeoutPlan {
		return TimeoutPlan{}
	})
	if err != nil {
		t.Fatalf("unexpected timeout mutate error: %v", err)
	}
	if applied {
		t.Fatal("expected stale timeout version to be ignored")
	}
	if round.Finished {
		t.Fatal("expected stale timeout mutation not to modify round")
	}
}
