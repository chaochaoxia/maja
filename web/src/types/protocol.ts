export type RoomStatus = 'waiting' | 'playing' | 'finished'

export type Seat = {
  index: number
  playerId?: string
  nickname?: string
  online: boolean
  owner?: boolean
}

export type Room = {
  id: string
  roomCode: string
  ownerPlayerId: string
  totalRounds: number
  currentRound: number
  status: RoomStatus
  seats: Seat[]
}

export type PlayerSummary = {
  seatIndex: number
  nickname: string
  score: number
  online: boolean
  melds: string[]
  isCurrentTurn?: boolean
}

export type ActionType = 'pong' | 'ming_kong' | 'hu' | 'pass'

export type TableAction = {
  type: ActionType
  label: string
}

export type RoundResult = {
  title: string
  winnerLine: string
  deltas: Array<{ nickname: string; delta: number }>
  totalScores: Array<{ nickname: string; score: number }>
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

export type TableState = {
  roomCode: string
  roundIndex: number
  totalRounds: number
  remainingTiles: number
  networkStatus: string
  phaseText: string
  currentEvent: string
  topPlayer: PlayerSummary
  leftPlayer: PlayerSummary
  rightPlayer: PlayerSummary
  selfPlayer: PlayerSummary
  selfMelds: string[]
  handTiles: string[]
  latestDraw?: string
  selfActions: TableAction[]
  centerDiscards: {
    top: string[]
    left: string[]
    right: string[]
    bottom: string[]
  }
  countdown: number
  roundResult?: RoundResult
  matchSummary?: MatchSummary
}
