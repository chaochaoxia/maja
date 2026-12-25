import type { SeatBadge } from '../../types/protocol'

export type HandCard = {
  id: string
  tile: string
  lack?: boolean
}

export type SeatDirection = 'self' | 'right' | 'top' | 'left'

export type SeatSide = {
  seatIndex?: number
  name: string
  score: string
  avatar?: string
  level?: number
  title?: string
  badges?: SeatBadge[]
  badgeCount?: number
  badge?: string
  wind?: string
  online?: boolean
  trustee?: boolean
  isDealer?: boolean
  melds: string[][]
  discards: string[]
  concealed: number
  currentTurn?: boolean
}

export type DongfengTableModel = {
  windLabel: string
  countdown: string
  centerValue: string
  caption: string
  captionDetail: string
  selfScore: string
  selfAvatar?: string
  selfLevel?: number
  selfTitle?: string
  selfWind?: string
  selfIsDealer?: boolean
  activeDirection?: SeatDirection
  latestDiscardSeat?: SeatDirection
  walls: {
    top: number
    left: number
    right: number
    bottom: number
  }
  self: {
    melds: string[][]
    hand: HandCard[]
    draw: HandCard | null
    discards: string[]
    currentTurn?: boolean
    trustee?: boolean
  }
  top: SeatSide
  left: SeatSide
  right: SeatSide
}
