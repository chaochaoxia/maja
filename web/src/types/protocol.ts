export type RoomStatus = 'waiting' | 'playing' | 'finished'

export type RuleSet = 'classic' | 'hongzhong'

export type Seat = {
  index?: number
  seatIndex?: number
  playerId?: string
  nickname?: string
  avatar?: string
  online: boolean
  owner?: boolean
}

export type Room = {
  id: string
  roomCode: string
  joinCode?: string
  ruleSet?: RuleSet
  ownerPlayerId: string
  totalRounds: number
  currentRound: number
  status: RoomStatus
  seats: Seat[]
}

export type PlayerSummary = {
  seatIndex: number
  nickname: string
  avatar?: string
  owner?: boolean
  score: number
  online: boolean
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
  sentAt: string
}

export type TableChatEvent = {
  type: 'table.chat'
  data: TableChatMessage
}

export type TableEvent = TableSnapshotEvent | MatchSummaryEvent | ActionRejectedEvent | RoomDismissedEvent | TableChatEvent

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
