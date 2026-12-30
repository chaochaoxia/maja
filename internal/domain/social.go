package domain

const (
	FriendshipStatusPending  = "pending"
	FriendshipStatusAccepted = "accepted"

	DMTypeText       = "text"
	DMTypeVoice      = "voice"
	DMTypeRoomInvite = "room_invite"
)

// FriendProfile 表示好友列表或搜索结果中的玩家信息。
type FriendProfile struct {
	UserID        string `json:"userId"`
	Username      string `json:"username"`
	FriendCode    string `json:"friendCode"`
	Nickname      string `json:"nickname"`
	Avatar        string `json:"avatar"`
	Level         int    `json:"level"`
	Title         string `json:"title"`
	Online        bool   `json:"online"`
	InGame        bool   `json:"inGame,omitempty"`
	InRoomCode    string `json:"inRoomCode,omitempty"`
	Relation      string `json:"relation,omitempty"` // none | friend | outgoing_pending | incoming_pending | self
	UnreadCount   int    `json:"unreadCount,omitempty"`
	LastMessage   string `json:"lastMessage,omitempty"`
	LastMessageAt string `json:"lastMessageAt,omitempty"`
}

// FriendRequestItem 表示一条待处理的好友申请。
type FriendRequestItem struct {
	RequestID  uint   `json:"requestId"`
	FromUserID string `json:"fromUserId"`
	FriendCode string `json:"friendCode"`
	Username   string `json:"username"`
	Nickname   string `json:"nickname"`
	Avatar     string `json:"avatar"`
	Level      int    `json:"level"`
	Title      string `json:"title"`
	Online     bool   `json:"online"`
	CreatedAt  string `json:"createdAt"`
}

// DirectMessage 表示一条好友私聊消息（支持文字、短语音与房间邀请卡片）。
type DirectMessage struct {
	ID              uint    `json:"id"`
	SenderID        string  `json:"senderId"`
	ReceiverID      string  `json:"receiverId"`
	MsgType         string  `json:"msgType"` // text | voice | room_invite
	Content         string  `json:"content"`
	AudioURL        string  `json:"audioUrl,omitempty"`
	AudioDurationMs int     `json:"audioDurationMs,omitempty"`
	RoomCode        string  `json:"roomCode,omitempty"`
	JoinCode        string  `json:"joinCode,omitempty"`
	RuleSet         RuleSet `json:"ruleSet,omitempty"`
	TotalRounds     int     `json:"totalRounds,omitempty"`
	ReadAt          string  `json:"readAt,omitempty"`
	CreatedAt       string  `json:"createdAt"`
}

// RoomInvitePayload 表示实时推送给好友的 10 秒房间邀请弹窗数据。
type RoomInvitePayload struct {
	MessageID    uint    `json:"messageId"`
	FromUserID   string  `json:"fromUserId"`
	FromNickname string  `json:"fromNickname"`
	FromAvatar   string  `json:"fromAvatar"`
	FromCode     string  `json:"fromCode"`
	RoomCode     string  `json:"roomCode"`
	JoinCode     string  `json:"joinCode"`
	RuleSet      RuleSet `json:"ruleSet"`
	TotalRounds  int     `json:"totalRounds"`
	HasPassword  bool    `json:"hasPassword,omitempty"`
	SentAt       string  `json:"sentAt"`
}
