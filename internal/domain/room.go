package domain

type RoomStatus string

const (
    RoomStatusWaiting  RoomStatus = "waiting"
    RoomStatusPlaying  RoomStatus = "playing"
    RoomStatusFinished RoomStatus = "finished"
)

// Seat 表示房间中的一个座位状态。
type Seat struct {
    SeatIndex int    `json:"seatIndex"`
    PlayerID  string `json:"playerId"`
    Nickname  string `json:"nickname"`
    Online    bool   `json:"online"`
    Owner     bool   `json:"owner"`
}

// Room 表示房间的对外可见基础信息。
type Room struct {
    ID            string     `json:"id"`
    RoomCode      string     `json:"roomCode"`
    OwnerPlayerID string     `json:"ownerPlayerId"`
    TotalRounds   int        `json:"totalRounds"`
    CurrentRound  int        `json:"currentRound"`
    Status        RoomStatus `json:"status"`
    Seats         [4]Seat    `json:"seats"`
}
