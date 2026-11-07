package store

import (
	"time"

	"gorm.io/gorm"
)

// RoomModel 表示房间基础信息的持久化模型。
type RoomModel struct {
	// ID 表示房间记录的主键标识。
	ID uint `gorm:"primaryKey"`
	// RoomCode 表示房间在服务内部使用的房间编码。
	RoomCode string `gorm:"type:varchar(32);uniqueIndex"`
	// JoinCode 表示玩家加入房间时使用的 6 位房号。
	JoinCode *string `gorm:"type:varchar(6);uniqueIndex"`
	// OwnerPlayerID 表示当前房主的玩家标识。
	OwnerPlayerID string `gorm:"type:varchar(64)"`
	// TotalRounds 表示整场预设的总局数。
	TotalRounds int
	// CurrentRound 表示当前已推进到的小局序号。
	CurrentRound int
	// Status 表示房间当前持久化的生命周期状态。
	Status string `gorm:"type:varchar(32)"`
	// Solo 表示这间房按单人满座计分。
	Solo bool
	// SeatsJSON 表示房间座位快照的序列化内容。
	SeatsJSON []byte
	// CreatedAt 表示该房间记录的创建时间。
	CreatedAt time.Time
	// UpdatedAt 表示该房间记录的最近更新时间。
	UpdatedAt time.Time
	// DeletedAt 表示该房间记录的软删除时间。
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

// RoomRuntimeModel 表示进行中房间运行态快照的持久化模型。
type RoomRuntimeModel struct {
	// ID 表示运行态记录的主键标识。
	ID uint `gorm:"primaryKey"`
	// RoomCode 表示该运行态所属的房间编码。
	RoomCode string `gorm:"type:varchar(32);uniqueIndex"`
	// RoundJSON 表示当前活跃小局状态的序列化内容。
	RoundJSON []byte
	// TimeoutDeadlineAt 表示当前超时动作的绝对截止时间。
	TimeoutDeadlineAt *time.Time
	// TimeoutSeconds 表示当前超时窗口的固定时长秒数。
	TimeoutSeconds int
	// TimeoutAction 表示当前超时到点后将自动执行的动作。
	TimeoutAction string `gorm:"type:varchar(32)"`
	// TimeoutVersion 表示当前超时计划的版本号。
	TimeoutVersion int64
	// CreatedAt 表示该运行态记录的创建时间。
	CreatedAt time.Time
	// UpdatedAt 表示该运行态记录的最近更新时间。
	UpdatedAt time.Time
	// DeletedAt 表示该运行态记录的软删除时间。
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

// SessionModel 表示玩家会话映射的持久化模型。
type SessionModel struct {
	// ID 表示会话记录的主键标识。
	ID uint `gorm:"primaryKey"`
	// Token 表示客户端持有的重连凭证。
	Token string `gorm:"type:varchar(128);uniqueIndex"`
	// PlayerID 表示该 token 对应的玩家标识。
	PlayerID string `gorm:"type:varchar(64);index"`
	// CreatedAt 表示该会话记录的创建时间。
	CreatedAt time.Time
	// UpdatedAt 表示该会话记录的最近更新时间。
	UpdatedAt time.Time
}

// RoundResultModel 表示单局结果的持久化模型。
type RoundResultModel struct {
	// ID 表示单局结果记录的主键标识。
	ID uint `gorm:"primaryKey"`
	// RoomCode 表示该结果所属的房间编码。
	RoomCode string `gorm:"type:varchar(32);index"`
	// RoundIndex 表示该结果对应的小局序号。
	RoundIndex int
	// ResultJSON 表示序列化后的单局结算结果内容。
	ResultJSON []byte
	// CreatedAt 表示该单局结果记录的创建时间。
	CreatedAt time.Time
}

// MatchSummaryModel 表示整场总结的持久化模型。
type MatchSummaryModel struct {
	// ID 表示整场总结记录的主键标识。
	ID uint `gorm:"primaryKey"`
	// RoomCode 表示该总结所属的房间编码。
	RoomCode string `gorm:"type:varchar(32);index"`
	// SummaryJSON 表示序列化后的整场总结内容。
	SummaryJSON []byte
	// CreatedAt 表示该整场总结记录的创建时间。
	CreatedAt time.Time
}
