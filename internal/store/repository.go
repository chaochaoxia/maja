package store

import "time"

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

// AdminRoomMeta 表示后台列表反查房号与玩法所需的轻量字段（不含大字段 seats_json）。
type AdminRoomMeta struct {
	RoomCode string
	JoinCode *string
	RuleSet  string
}

// AdminRoundOpeningHeader 表示录像列表所需的超轻量开局头信息（不含 snapshot_json 与 Base64 头像）。
type AdminRoundOpeningHeader struct {
	ID              uint
	RoomCode        string
	RoundIndex      int
	NicknamesJSON   []byte
	SeatIndicesJSON []byte
	CreatedAt       time.Time
}

// AdminRepository 定义管理员后台可选的批量查询能力。
type AdminRepository interface {
	CountRoundOpenings() (int64, error)
	ListAllRoundOpeningHeaders(limit int) ([]AdminRoundOpeningHeader, error)
	ListAllRoomsIncludingDeleted() ([]RoomModel, error)
	ListRoomMetaByCodes(roomCodes []string) ([]AdminRoomMeta, error)
	ListRoundResultsByRoomCodes(roomCodes []string) ([]RoundResultModel, error)
}

// HistoryRepository 定义批量查询整场总结的可选持久化能力。
type HistoryRepository interface {
	ListMatchSummariesByRoomCodes(roomCodes []string) ([]MatchSummaryModel, error)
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

// SocialRepository 定义好友关系与私聊消息的可选持久化能力。
type SocialRepository interface {
	SaveFriendship(FriendshipModel) (FriendshipModel, error)
	DeleteFriendship(requesterID string, addresseeID string) error
	ListAllFriendships() ([]FriendshipModel, error)
	SaveDirectMessage(DirectMessageModel) (DirectMessageModel, error)
	ListDirectMessages(userA string, userB string, limit int) ([]DirectMessageModel, error)
	MarkDirectMessagesRead(senderID string, receiverID string, readAt time.Time) error
	ListRecentDirectMessagesForUser(userID string, limit int) ([]DirectMessageModel, error)
}
