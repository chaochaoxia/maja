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
	SaveRoundOpening(RoundOpeningModel) error
	GetRoundOpening(roomCode string, roundIndex int) (RoundOpeningModel, error)
	AppendRoundAction(RoundActionLogModel) error
	ListRoundActions(roomCode string, roundIndex int) ([]RoundActionLogModel, error)
	MaxRoundActionSeq(roomCode string, roundIndex int) (int, error)
}

// AdminRepository 定义管理员后台可选的批量查询能力。
type AdminRepository interface {
	ListAllRoundOpenings(limit int) ([]RoundOpeningModel, error)
	ListAllRoomsIncludingDeleted() ([]RoomModel, error)
}

// UserRepository 定义用户账号与登录会话的持久化能力。
type UserRepository interface {
	SaveUser(UserModel) error
	GetUserByID(userID string) (UserModel, error)
	GetUserByUsername(username string) (UserModel, error)
	ListUsers() ([]UserModel, error)
	SaveAuthSession(AuthSessionModel) error
	GetAuthSession(token string) (AuthSessionModel, error)
	DeleteAuthSession(token string) error
	ListAuthSessions() ([]AuthSessionModel, error)
}
