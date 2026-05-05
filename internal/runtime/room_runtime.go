package runtime

import (
    "maja/internal/domain"
    "sync"
)

// RoomRuntime 表示单个房间在内存中的运行时容器。
type RoomRuntime struct {
    mu           sync.Mutex
    CurrentRound *domain.RoundState
}

// SetCurrentRound 写入当前活跃牌局状态。
func (r *RoomRuntime) SetCurrentRound(round *domain.RoundState) {
    r.mu.Lock()
    defer r.mu.Unlock()
    r.CurrentRound = round
}

// SnapshotRound 读取当前活跃牌局状态。
func (r *RoomRuntime) SnapshotRound() *domain.RoundState {
    r.mu.Lock()
    defer r.mu.Unlock()
    return r.CurrentRound
}
