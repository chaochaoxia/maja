package domain

type RoomStatus string

const (
    RoomStatusWaiting  RoomStatus = "waiting"
    RoomStatusPlaying  RoomStatus = "playing"
    RoomStatusFinished RoomStatus = "finished"
)

type Seat struct {
    SeatIndex int
    PlayerID  string
    Nickname  string
    Online    bool
    Owner     bool
}

type Room struct {
    ID            string
    RoomCode      string
    OwnerPlayerID string
    TotalRounds   int
    CurrentRound  int
    Status        RoomStatus
    Seats         [4]Seat
}
