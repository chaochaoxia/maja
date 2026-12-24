import type { DongfengTableModel, HandCard, SeatDirection, SeatSide } from './types'
import type { TableState } from '../../types/protocol'

type Input = {
  state: TableState
  displayHand: string[]
  separateDraw: boolean
  countdown: number
}

const SEAT_WINDS = ['东', '南', '西', '北']

function cards(tiles: string[], prefix: string): HandCard[] {
  return tiles.map((tile, index) => ({ id: `${prefix}-${index}-${tile}`, tile }))
}

function normalizeMelds(melds: string[][] | string[] | undefined): string[][] {
  if (!melds || melds.length === 0) {
    return []
  }
  if (Array.isArray(melds[0])) {
    return melds as string[][]
  }
  return (melds as string[]).map((meld) => [meld])
}

function concealedCount(melds: string[][]) {
  const exposed = melds.reduce((sum, group) => sum + Math.min(3, group.length), 0)
  return Math.max(0, 13 - exposed)
}

function wallCount(remaining: number) {
  if (remaining <= 0) {
    return 0
  }
  return Math.min(14, Math.max(1, Math.ceil(remaining / 4)))
}

function seatDistance(selfSeat: number, seat: number) {
  return (seat - selfSeat + 4) % 4
}

function detectLatestDiscardSeat(
  eventText: string | undefined,
  names: Record<SeatDirection, string>,
  discards: Record<SeatDirection, string[]>,
): SeatDirection | undefined {
  if (!eventText || !eventText.includes('打出')) {
    return undefined
  }
  const order: SeatDirection[] = ['self', 'right', 'top', 'left']
  for (const dir of order) {
    const name = names[dir]
    if (name && eventText.includes(name) && discards[dir].length > 0) {
      return dir
    }
  }
  if (eventText.includes('你打出') && discards.self.length > 0) {
    return 'self'
  }
  return undefined
}

export function toDongfengTable({ state, displayHand, separateDraw, countdown }: Input): DongfengTableModel {
  const center = state.centerDiscards ?? { top: [], left: [], right: [], bottom: [] }
  const separate = separateDraw && displayHand.length > 0
  const handTiles = separate ? displayHand.slice(0, -1) : displayHand
  const drawTile = separate ? displayHand[displayHand.length - 1] : undefined
  const walls = wallCount(state.remainingTiles)

  const seatFor = (distance: number, discards: string[]): SeatSide => {
    const player = state.opponents.find((item) => seatDistance(state.selfPlayer.seatIndex, item.seatIndex) === distance)
    if (!player) {
      return { name: '', score: '', melds: [], discards, concealed: 0 }
    }
    const melds = normalizeMelds(player.melds)
    return {
      seatIndex: player.seatIndex,
      name: player.nickname,
      score: String(player.score),
      avatar: player.avatar,
      level: player.level,
      title: player.title,
      badges: player.badges,
      badgeCount: player.badgeCount,
      wind: SEAT_WINDS[player.seatIndex % 4],
      online: player.online,
      trustee: Boolean(player.trustee),
      isDealer: player.seatIndex === 0,
      melds,
      discards,
      concealed: concealedCount(melds),
      currentTurn: Boolean(player.isCurrentTurn),
    }
  }

  // Turn order advances by seat index. The next player is 下家 and sits on the right.
  // The snapshot's left/right names follow seat offset, so they are swapped onto the table.
  const right = seatFor(1, center.left ?? [])
  const top = seatFor(2, center.top ?? [])
  const left = seatFor(3, center.right ?? [])
  const selfDiscards = center.bottom ?? []

  const activeDirection: SeatDirection | undefined = state.selfPlayer.isCurrentTurn
    ? 'self'
    : right.currentTurn
      ? 'right'
      : top.currentTurn
        ? 'top'
        : left.currentTurn
          ? 'left'
          : undefined

  const latestDiscardSeat = detectLatestDiscardSeat(
    state.currentEvent,
    {
      self: state.selfPlayer.nickname,
      right: right.name,
      top: top.name,
      left: left.name,
    },
    {
      self: selfDiscards,
      right: right.discards,
      top: top.discards,
      left: left.discards,
    },
  )

  return {
    windLabel: `${state.roundIndex}/${state.totalRounds}局`,
    countdown: String(countdown),
    centerValue: String(state.remainingTiles),
    caption: state.ruleSet === 'hongzhong' ? '红中百变' : '塞狗红中',
    captionDetail: state.ruleSet === 'hongzhong' ? '红中万能 · 仅自摸' : '',
    selfScore: String(state.selfPlayer.score),
    selfAvatar: state.selfPlayer.avatar,
    selfLevel: state.selfPlayer.level,
    selfTitle: state.selfPlayer.title,
    selfWind: SEAT_WINDS[state.selfPlayer.seatIndex % 4],
    selfIsDealer: state.selfPlayer.seatIndex === 0,
    activeDirection,
    latestDiscardSeat,
    walls: { top: walls, left: walls, right: walls, bottom: walls },
    self: {
      melds: normalizeMelds(state.selfMelds),
      hand: cards(handTiles, 'hand'),
      draw: drawTile ? { id: `draw-${drawTile}`, tile: drawTile } : null,
      discards: selfDiscards,
      currentTurn: Boolean(state.selfPlayer.isCurrentTurn),
      trustee: Boolean(state.selfPlayer.trustee),
    },
    top,
    left,
    right,
  }
}
