package store

// RoomModel 表示房间基础信息的持久化模型。
type RoomModel struct {
    ID          uint   `gorm:"primaryKey"`
    RoomCode    string `gorm:"type:varchar(32);uniqueIndex"`
    TotalRounds int
    Status      string `gorm:"type:varchar(32)"`
}

// RoundResultModel 表示单局结果的持久化模型。
type RoundResultModel struct {
    ID         uint   `gorm:"primaryKey"`
    RoomCode   string `gorm:"type:varchar(32);index"`
    RoundIndex int
    ResultJSON []byte
}

// MatchSummaryModel 表示整场总结的持久化模型。
type MatchSummaryModel struct {
    ID          uint   `gorm:"primaryKey"`
    RoomCode    string `gorm:"type:varchar(32);index"`
    SummaryJSON []byte
}
