export type HandCard = {
  id: string
  tile: string
  lack?: boolean
}

export type SeatSide = {
  name: string
  score: string
  badge?: string
  melds: string[][]
  discards: string[]
  currentTurn?: boolean
}

export type DongfengTableModel = {
  windLabel: string
  countdown: string
  centerValue: string
  caption: string
  captionDetail: string
  selfScore: string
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
  }
  top: SeatSide & {
    concealed: number
  }
  left: SeatSide
  right: SeatSide
}
