package store

// RoomModel 表示房间基础信息的持久化模型。
type RoomModel struct {
	// ID 表示房间记录的主键标识。
	ID uint `gorm:"primaryKey"`
	// RoomCode 表示房间对外使用的房间编码。
	RoomCode string `gorm:"type:varchar(32);uniqueIndex"`
	// TotalRounds 表示整场预设的总局数。
	TotalRounds int
	// Status 表示房间当前持久化的生命周期状态。
	Status string `gorm:"type:varchar(32)"`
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
}

// MatchSummaryModel 表示整场总结的持久化模型。
type MatchSummaryModel struct {
	// ID 表示整场总结记录的主键标识。
	ID uint `gorm:"primaryKey"`
	// RoomCode 表示该总结所属的房间编码。
	RoomCode string `gorm:"type:varchar(32);index"`
	// SummaryJSON 表示序列化后的整场总结内容。
	SummaryJSON []byte
}
