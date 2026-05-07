package runtime

import (
	"maja/internal/domain"
	"sync"
	"time"
)

// TimeoutAction 表示当前阶段超时后服务端将自动执行的动作类型。
type TimeoutAction string

const (
	// TimeoutActionNone 表示当前没有生效中的自动超时动作。
	TimeoutActionNone TimeoutAction = ""
	// TimeoutActionAutoPass 表示响应阶段超时后自动补 pass。
	TimeoutActionAutoPass TimeoutAction = "auto_pass"
	// TimeoutActionAutoDiscard 表示出牌阶段超时后自动弃牌。
	TimeoutActionAutoDiscard TimeoutAction = "auto_discard"
)

// TimeoutPlan 表示一次状态推进后应安排的超时计划。
type TimeoutPlan struct {
	// TimeoutSeconds 表示本次超时窗口的持续秒数。
	TimeoutSeconds int
	// TimeoutAction 表示当前超时到点后应执行的动作。
	TimeoutAction TimeoutAction
}

// TimeoutSnapshot 表示当前房间运行时可对外暴露的超时快照。
type TimeoutSnapshot struct {
	// DeadlineAt 表示当前超时动作的绝对截止时间。
	DeadlineAt time.Time
	// TimeoutSeconds 表示当前超时窗口的固定时长秒数。
	TimeoutSeconds int
	// TimeoutAction 表示当前超时到点后将自动执行的动作。
	TimeoutAction TimeoutAction
	// Version 表示当前超时计划的版本号，用于丢弃旧计划。
	Version int64
}

// RoomRuntime 表示单个房间在内存中的运行时容器。
type RoomRuntime struct {
	// mu 用于保护房间运行时状态的并发访问。
	mu sync.Mutex
	// CurrentRound 表示当前房间正在进行的活跃小局。
	CurrentRound *domain.RoundState
	// timeout 表示当前房间最近一次排定的超时快照。
	timeout TimeoutSnapshot
	// timeoutTimer 表示当前房间生效中的超时定时器。
	timeoutTimer *time.Timer
	// timeoutHandler 表示超时到点时回调上层执行自动动作的处理器。
	timeoutHandler func(version int64)
}

// SetCurrentRound 写入当前活跃牌局状态。
func (r *RoomRuntime) SetCurrentRound(round *domain.RoundState) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.CurrentRound = round
}

// SetTimeoutHandler 配置当前房间超时到点时的回调处理器。
func (r *RoomRuntime) SetTimeoutHandler(handler func(version int64)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.timeoutHandler = handler
	r.scheduleLocked()
}

// Restore 装载已持久化的小局与超时快照，并重排当前定时器。
func (r *RoomRuntime) Restore(round *domain.RoundState, timeout TimeoutSnapshot, handler func(version int64)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.CurrentRound = round
	r.timeout = timeout
	r.timeoutHandler = handler
	r.scheduleLocked()
}

// SnapshotRound 读取当前活跃牌局状态。
func (r *RoomRuntime) SnapshotRound() *domain.RoundState {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.CurrentRound
}

// SnapshotTimeout 读取当前房间最近一次排定的超时快照。
func (r *RoomRuntime) SnapshotTimeout() TimeoutSnapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.timeout
}

// MutateCurrentRound 在锁内串行修改当前小局，并同步刷新超时快照。
func (r *RoomRuntime) MutateCurrentRound(mutate func(current *domain.RoundState) error, nextTimeout func(current *domain.RoundState) TimeoutPlan) (*domain.RoundState, TimeoutSnapshot, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if err := mutate(r.CurrentRound); err != nil {
		return r.CurrentRound, r.timeout, err
	}
	r.timeout = buildNextTimeoutSnapshot(r.timeout.Version+1, nextTimeout(r.CurrentRound))
	r.scheduleLocked()
	return r.CurrentRound, r.timeout, nil
}

// ApplyTimeoutMutation 仅在版本仍匹配时执行超时动作，避免旧计划误写当前局。
func (r *RoomRuntime) ApplyTimeoutMutation(version int64, mutate func(current *domain.RoundState) error, nextTimeout func(current *domain.RoundState) TimeoutPlan) (bool, *domain.RoundState, TimeoutSnapshot, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.timeout.Version == 0 || r.timeout.Version != version {
		return false, r.CurrentRound, r.timeout, nil
	}
	if err := mutate(r.CurrentRound); err != nil {
		return false, r.CurrentRound, r.timeout, err
	}
	r.timeout = buildNextTimeoutSnapshot(r.timeout.Version+1, nextTimeout(r.CurrentRound))
	r.scheduleLocked()
	return true, r.CurrentRound, r.timeout, nil
}

func (r *RoomRuntime) scheduleLocked() {
	if r.timeoutTimer != nil {
		r.timeoutTimer.Stop()
		r.timeoutTimer = nil
	}
	if r.timeout.Version == 0 || r.timeoutHandler == nil {
		return
	}

	version := r.timeout.Version
	handler := r.timeoutHandler
	delay := time.Until(r.timeout.DeadlineAt)
	if delay < 0 {
		delay = 0
	}
	r.timeoutTimer = time.AfterFunc(delay, func() {
		handler(version)
	})
}

func buildNextTimeoutSnapshot(version int64, plan TimeoutPlan) TimeoutSnapshot {
	if plan.TimeoutSeconds <= 0 || plan.TimeoutAction == TimeoutActionNone {
		return TimeoutSnapshot{}
	}
	return TimeoutSnapshot{
		DeadlineAt:      time.Now().Add(time.Duration(plan.TimeoutSeconds) * time.Second),
		TimeoutSeconds:  plan.TimeoutSeconds,
		TimeoutAction:   plan.TimeoutAction,
		Version:         version,
	}
}
