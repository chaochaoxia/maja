package store

// Repository 定义后端当前需要的最小持久化能力。
type Repository interface {
    SaveRoom(RoomModel) error
    SaveRoundResult(RoundResultModel) error
    SaveMatchSummary(MatchSummaryModel) error
}
