package service

import (
	"maja/internal/domain"
	"testing"
	"time"
)

func TestRoomServiceTrusteeAutoActsOnActingTurn(t *testing.T) {
	sessions := NewSessionService()
	svc := NewRoomService(sessions, nil, nil)
	svc.SetTrusteeDelay(25 * time.Millisecond)

	createdRoom, _, ownerToken, err := svc.CreateRoom("房主", 4)
	if err != nil {
		t.Fatalf("CreateRoom failed: %v", err)
	}
	if _, _, _, err := svc.JoinRoom(createdRoom.RoomCode, "玩家2"); err != nil {
		t.Fatalf("JoinRoom failed: %v", err)
	}

	roundBefore, err := svc.StartMatchByToken(createdRoom.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("StartMatchByToken failed: %v", err)
	}
	dealerSeat := roundBefore.CurrentTurnSeatIndex
	dealerPlayerID := createdRoom.Seats[dealerSeat].PlayerID
	initialDiscardCount := len(roundBefore.Hands[dealerSeat].DiscardedTiles)

	room, changed, err := svc.SetSeatTrustee(createdRoom.RoomCode, dealerPlayerID, true)
	if err != nil {
		t.Fatalf("SetSeatTrustee failed: %v", err)
	}
	if !changed || !room.Seats[dealerSeat].Trustee {
		t.Fatalf("expected seat %d trustee=true, got changed=%v trustee=%v", dealerSeat, changed, room.Seats[dealerSeat].Trustee)
	}

	deadline := time.Now().Add(800 * time.Millisecond)
	for time.Now().Before(deadline) {
		current, err := svc.GetCurrentRound(createdRoom.RoomCode)
		if err != nil {
			t.Fatalf("GetCurrentRound failed: %v", err)
		}
		if current.Result != nil || current.CurrentTurnSeatIndex != dealerSeat || len(current.Hands[dealerSeat].DiscardedTiles) > initialDiscardCount {
			return
		}
		time.Sleep(15 * time.Millisecond)
	}

	t.Fatalf("expected trustee to auto-play within timeout, but turn stayed on seat %d", dealerSeat)
}

func TestRoomServiceTrusteeToggleOffCancelsScheduledAction(t *testing.T) {
	sessions := NewSessionService()
	svc := NewRoomService(sessions, nil, nil)
	svc.SetTrusteeDelay(120 * time.Millisecond)

	createdRoom, _, ownerToken, err := svc.CreateRoom("房主", 4)
	if err != nil {
		t.Fatalf("CreateRoom failed: %v", err)
	}
	if _, _, _, err := svc.JoinRoom(createdRoom.RoomCode, "玩家2"); err != nil {
		t.Fatalf("JoinRoom failed: %v", err)
	}

	roundBefore, err := svc.StartMatchByToken(createdRoom.RoomCode, ownerToken)
	if err != nil {
		t.Fatalf("StartMatchByToken failed: %v", err)
	}
	dealerSeat := roundBefore.CurrentTurnSeatIndex
	dealerPlayerID := createdRoom.Seats[dealerSeat].PlayerID

	if _, _, err := svc.SetSeatTrustee(createdRoom.RoomCode, dealerPlayerID, true); err != nil {
		t.Fatalf("SetSeatTrustee(true) failed: %v", err)
	}
	if _, _, err := svc.SetSeatTrustee(createdRoom.RoomCode, dealerPlayerID, false); err != nil {
		t.Fatalf("SetSeatTrustee(false) failed: %v", err)
	}

	time.Sleep(220 * time.Millisecond)

	current, err := svc.GetCurrentRound(createdRoom.RoomCode)
	if err != nil {
		t.Fatalf("GetCurrentRound failed: %v", err)
	}
	if current.Phase != domain.RoundPhaseActing || current.CurrentTurnSeatIndex != dealerSeat || len(current.Hands[dealerSeat].DiscardedTiles) != 0 {
		t.Fatalf("expected cancelled trustee not to discard, got phase=%s seat=%d discards=%d", current.Phase, current.CurrentTurnSeatIndex, len(current.Hands[dealerSeat].DiscardedTiles))
	}
}
