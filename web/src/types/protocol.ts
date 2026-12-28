export type RoomStatus = 'waiting' | 'playing' | 'finished'

export type RuleSet = 'classic' | 'hongzhong'

export type BotDifficulty = 'easy' | 'normal' | 'hard'

export type RoomRuleConfig = {
  actingTimeoutSeconds?: 15 | 30 | 60
  maxMultiplier?: 0 | 8 | 16
  disableFollowDealer?: boolean
  classicBirdCount?: 0 | 4 | 6 | 8
  hongzhongBirdCount?: 4 | 6 | 8
  disableNoWildcardDouble?: boolean
}

export type AchievementBadge = {
  id: string
  name: string
  description: string
  category: 'tiered' | 'legend'
  tier: number
  maxTier: number
  progress: number
  nextTarget: number
  unlocked: boolean
  unlockedAt?: string
}

export type AchievementUnlock = {
  id: string
  name: string
  tier: number
  upgraded?: boolean
}

export type SeatBadge = {
  id: string
  name: string
  tier: number
}

export type UserProfile = {
  userId: string
  username: string
  friendCode?: string
  nickname: string
  avatar: string
  role?: 'player' | 'admin' | string
  banned?: boolean
  exp: number
  roundsPlayed: number
  huWins: number
  level: number
  title: string
  currentLevelExp: number
  nextLevelExp: number
  maxLevel: boolean
  achievements?: AchievementBadge[]
  createdAt?: string
}

export type GuestIdentity = {
  nickname: string
  avatar: string
}

export type FriendRelation = 'none' | 'friend' | 'outgoing_pending' | 'incoming_pending' | 'self'

export type FriendProfile = {
  userId: string
  username: string
  friendCode: string
  nickname: string
  avatar: string
  level: number
  title: string
  online: boolean
  inGame?: boolean
  inRoomCode?: string
  relation?: FriendRelation
  unreadCount?: number
  lastMessage?: string
  lastMessageAt?: string
}

export type FriendRequestItem = {
  requestId: number
  fromUserId: string
  friendCode: string
  username: string
  nickname: string
  avatar: string
  level: number
  title: string
  online: boolean
  createdAt: string
}

export type DirectMessage = {
  id: number
  senderId: string
  receiverId: string
  msgType: 'text' | 'voice' | 'room_invite'
  content: string
  audioUrl?: string
  audioDurationMs?: number
  roomCode?: string
  joinCode?: string
  ruleSet?: RuleSet
  totalRounds?: number
  readAt?: string
  createdAt: string
}

export type RoomInvitePayload = {
  messageId: number
  fromUserId: string
  fromNickname: string
  fromAvatar: string
  fromCode: string
  roomCode: string
  joinCode: string
  ruleSet: RuleSet
  totalRounds: number
  hasPassword?: boolean
  sentAt: string
}

export type LeaderboardEntry = {
  rank: number
  userId: string
  nickname: string
  avatar: string
  level: number
  title: string
  value: number
  valueLabel: string
  secondary: string
  roundsPlayed: number
  isSelf?: boolean
}

export type LeaderboardBoard = {
  key: 'god' | 'dianpao' | 'hongzhong' | 'draw' | string
  title: string
  subtitle: string
  metricLabel: string
  entries: LeaderboardEntry[]
  selfEntry?: LeaderboardEntry | null
}

export type LeaderboardResponse = {
  boards: LeaderboardBoard[]
}

export type ExpReward = {
  seatIndex: number
  userId: string
  nickname: string
  gained: number
  wonHu?: boolean
  totalExp: number
  levelBefore: number
  levelAfter: number
  titleAfter: string
  leveledUp?: boolean
  newAchievements?: AchievementUnlock[]
}

export type Seat = {
  index?: number
  seatIndex?: number
  playerId?: string
  userId?: string
  nickname?: string
  avatar?: string
  level?: number
  title?: string
  badges?: SeatBadge[]
  badgeCount?: number
  online: boolean
  isBot?: boolean
  trustee?: boolean
  owner?: boolean
}

export type Room = {
  id: string
  roomCode: string
  joinCode?: string
  solo?: boolean
  botDifficulty?: BotDifficulty
  ruleSet?: RuleSet
  ruleConfig?: RoomRuleConfig
  ownerPlayerId: string
  totalRounds: number
  currentRound: number
  status: RoomStatus
  hasPassword?: boolean
  seats: Seat[]
}

export type OnlineRoomItem = {
  roomCode: string
  joinCode?: string
  ownerNickname: string
  ownerAvatar?: string
  ownerLevel?: number
  ruleSet: RuleSet
  totalRounds: number
  seatCount: number
  maxSeats: number
  status: RoomStatus
  hasPassword: boolean
  createdAt?: string
}

export type ActiveRoomInfo = {
  roomCode: string
  joinCode?: string
  status: RoomStatus
  ruleSet?: RuleSet
  solo?: boolean
  currentRound: number
  totalRounds: number
  seatCount: number
  playerId: string
  playerToken: string
}

export type PlayerSummary = {
  seatIndex: number
  nickname: string
  avatar?: string
  level?: number
  title?: string
  badges?: SeatBadge[]
  badgeCount?: number
  owner?: boolean
  score: number
  online: boolean
  trustee?: boolean
  melds: string[][]
  isCurrentTurn?: boolean
}

export type ActionType = 'discard' | 'pong' | 'ming_kong' | 'an_kong' | 'bu_kong' | 'hu' | 'pass'

export type TimeoutAction = '' | 'auto_pass' | 'auto_discard'

export type TableAction = {
  type: ActionType
  label: string
  tile?: string
  reactionWindowId?: string
}

export type TileWait = {
  tile: string
  multiplier: number
  reason?: string
  remaining: number
}

export type SettlementHand = {
  seatLabel: string
  nickname: string
  delta: number
  melds: string[][]
  concealed: string[]
  winningTile?: string
  winner?: boolean
}

export type RoundResult = {
  title: string
  winnerLine: string
  bonusTile?: string
  bonusTiles?: string[]
  bonusHitTiles?: string[]
  bonusTileSource?: string
  patternLabel?: string
  multiplierLabel?: string
  deltas: Array<{ nickname: string; delta: number }>
  gangScores?: Array<{ nickname: string; delta: number }>
  huScores?: Array<{ nickname: string; delta: number }>
  roundScores?: Array<{ nickname: string; delta: number }>
  totalScores: Array<{ nickname: string; score: number }>
  hands?: SettlementHand[]
  expRewards?: ExpReward[]
}

export type MatchSummary = {
  rankings: Array<{
    rank: number
    nickname: string
    score: number
    huCount: number
    discardLossCount: number
    winRounds: number
  }>
  endedEarly?: boolean
  completedRounds?: number
  totalRounds?: number
}

export type UserMatchHistoryItem = {
  roomCode: string
  joinCode?: string
  ruleSet: RuleSet
  totalRounds: number
  completedRounds: number
  endedEarly?: boolean
  finishedAt: string
  myRank: number
  myScore: number
  myHuCount: number
  myDiscardLoss: number
  myWinRounds: number
  summary: MatchSummary
}

export type UserMatchHistoryResponse = {
  totalMatches: number
  totalWins: number
  totalScore: number
  bestScore: number
  items: UserMatchHistoryItem[]
}

export type ContinueVoteStatus = 'pending' | 'approved' | 'rejected' | 'expired'

export type ContinueVote = {
  voteId: string
  roomCode: string
  proposerSeat: number
  proposerName: string
  addedRounds: number
  status: ContinueVoteStatus
  requiredSeats: number[]
  decisions: Record<string, 'agree' | 'reject'>
  rejectedByName?: string
  expiresAt?: string
}

export type RoomSnapshotEvent = {
  type: 'room.snapshot'
  data: Room
}

export type ContinueVoteEvent = {
  type: 'room.continue_vote'
  data: ContinueVote
}

export type TableSnapshotEvent = {
  type: 'table.snapshot'
  data: TableStatePayload
}

export type MatchSummaryEvent = {
  type: 'match.summary'
  data: {
    roomCode: string
    summary: MatchSummary
  }
}

export type ActionRejectedEvent = {
  type: 'action.rejected'
  data: {
    reason: string
    message: string
  }
}

export type RoomDismissedEvent = {
  type: 'room.dismissed'
  data: {
    roomCode: string
  }
}

export type TableChatMessage = {
  id: string
  roomCode: string
  seatIndex: number
  nickname: string
  text: string
  quick?: boolean
  audioUrl?: string
  audioDurationMs?: number
  sentAt: string
}

export type TableChatEvent = {
  type: 'table.chat'
  data: TableChatMessage
}

export type TablePropKind = 'flower' | 'cheers' | 'clock' | 'slipper'

export type TablePropMessage = {
  id: string
  roomCode: string
  fromSeat: number
  fromName: string
  targetSeat: number
  targetName: string
  prop: TablePropKind
  sentAt: string
}

export type TablePropEvent = {
  type: 'table.prop'
  data: TablePropMessage
}

export type TableEffectKind = 'peng' | 'gang' | 'dianpao' | 'zimo'

export type TableEffect = {
  id: string
  roomCode: string
  kind: TableEffectKind
  subLabel?: string
  actorSeat: number
  actorSeats?: number[]
  actorName: string
  actorAvatar?: string
  actorLevel: number
  actorTitle?: string
  sourceSeat?: number
  sourceName?: string
  tile?: string
  patternLabel?: string
  multiplier?: number
}

export type TableEffectEvent = {
  type: 'table.effect'
  data: TableEffect
}

export type TableEvent =
  | RoomSnapshotEvent
  | TableSnapshotEvent
  | MatchSummaryEvent
  | ContinueVoteEvent
  | ActionRejectedEvent
  | RoomDismissedEvent
  | TableChatEvent
  | TablePropEvent
  | TableEffectEvent

export type TableStatePayload = {
  roomCode: string
  joinCode?: string
  ruleSet?: RuleSet
  wildcardTile?: string
  roundIndex: number
  totalRounds: number
  remainingTiles: number
  phase: string
  phaseText: string
  currentEvent: string
  opponents: PlayerSummary[]
  selfPlayer: PlayerSummary
  selfMelds: string[][]
  handTiles: string[]
  latestDraw?: string
  selfActions: TableAction[]
  waits?: TileWait[]
  discardWaits?: Record<string, TileWait[]>
  centerDiscards: {
    top: string[]
    left: string[]
    right: string[]
    bottom: string[]
  }
  countdown: number
  deadlineAt?: string
  timeoutSeconds?: number
  timeoutAction?: TimeoutAction
  roundResult?: RoundResult
}

export type TableState = TableStatePayload & {
  networkStatus: string
  matchSummary?: MatchSummary
}

export type AdminOverview = {
  wsConnections: number
  wsActiveRooms: number
  activeRooms: number
  waitingRooms: number
  playingRooms: number
  finishedRooms: number
  soloRooms: number
  classicRooms: number
  hongzhongRooms: number
  totalUsers: number
  todayNewUsers: number
  activeSessions: number
  recordedRounds: number
  uptimeSeconds: number
  goroutines: number
  memoryAllocMb: number
  mysqlConnected: boolean
}

export type AdminRoomItem = {
  roomCode: string
  joinCode: string
  status: string
  ruleSet: RuleSet
  solo: boolean
  hasPassword: boolean
  totalRounds: number
  currentRound: number
  seatCount: number
  onlineCount: number
  ownerName: string
  seats: Seat[]
  createdAt?: string
}

export type AdminReplayRoundInfo = {
  roomCode: string
  joinCode?: string
  roundIndex: number
  ruleSet?: string
  players: string[]
  createdAt?: string
  winnerLine?: string
}

export type AdminReplaySeatState = {
  seatIndex: number
  playerId?: string
  nickname: string
  avatar?: string
  level?: number
  title?: string
  concealedTiles: string[]
  melds: string[][]
  discards: string[]
  latestDraw?: string
}

export type AdminReplayFrame = {
  step: number
  seq: number
  timestamp?: string
  seatIndex: number
  nickname?: string
  source: string
  action: string
  tile?: string
  accepted: boolean
  rejectReason?: string
  detail?: string
  description: string
  phase: string
  dealerSeatIndex: number
  currentTurnSeatIndex: number
  wallRemaining: number
  lastDiscardSeat: number
  lastDiscardTile?: string
  seats: AdminReplaySeatState[]
}

export type AdminReplayResultSummary = {
  isLiuju: boolean
  winType?: string
  winnerNames?: string[]
  bonusTile?: string
  bonusTiles?: string[]
  multiplier?: number
  patternLabel?: string
  scoreDeltas?: Record<string, number>
}

export type AdminRoundReplay = {
  roomCode: string
  joinCode?: string
  roundIndex: number
  ruleSet: string
  wildcardTile?: string
  createdAt?: string
  totalFrames: number
  rejectedCount: number
  timeoutCount: number
  frames: AdminReplayFrame[]
  result?: AdminReplayResultSummary
}
