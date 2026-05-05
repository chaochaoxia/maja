package ws

import "maja/internal/domain"

const (
    EventRoomSnapshot   = "room.snapshot"
    EventMatchStarted   = "room.match_started"
    EventTableSnapshot  = "table.snapshot"
    EventActionRejected = "action.rejected"
    EventPlayerAction   = "player.action"
)

// Event 表示服务端与客户端之间的统一消息外壳。
type Event struct {
    Type string `json:"type"`
    Data any    `json:"data"`
}

// PlayerAction 表示客户端主动提交的玩家动作。
type PlayerAction struct {
    Action           string `json:"action"`
    Tile             string `json:"tile,omitempty"`
    ReactionWindowID string `json:"reactionWindowId,omitempty"`
}

// TableSnapshot 表示牌桌当前最小可广播快照。
type TableSnapshot struct {
    RoomCode       string            `json:"roomCode"`
    RoundIndex     int               `json:"roundIndex"`
    TotalRounds    int               `json:"totalRounds"`
    RemainingTiles int               `json:"remainingTiles"`
    Phase          domain.RoundPhase `json:"phase"`
}

// ActionRejected 表示服务端对无效动作的结构化拒绝信息。
type ActionRejected struct {
    Reason  string `json:"reason"`
    Message string `json:"message"`
}
