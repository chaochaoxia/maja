package store

// Repository 定义后端当前需要的最小持久化能力。
type Repository interface {
	SaveRoom(RoomModel) error
	ListRooms() ([]RoomModel, error)
	DeleteRoom(roomCode string) error
	SaveRoomRuntime(RoomRuntimeModel) error
	GetRoomRuntime(roomCode string) (RoomRuntimeModel, error)
	DeleteRoomRuntime(roomCode string) error
	SaveRoundResult(RoundResultModel) error
	ListRoundResults(roomCode string) ([]RoundResultModel, error)
	SaveMatchSummary(MatchSummaryModel) error
	GetMatchSummary(roomCode string) (MatchSummaryModel, error)
	SaveSession(SessionModel) error
	ListSessions() ([]SessionModel, error)
}
