import { useEffect, useMemo, useRef, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { Check, Crown, Play, RotateCcw, Trash2, X } from 'lucide-react'
import { readAuthUser, readGuestIdentity } from '../app/auth-context'
import { clearSession, readSession } from '../app/session-context'
import { useTheme } from '../app/theme-context'
import { resolveEffectTiming } from '../components/dongfeng/CallEffectOverlay'
import { DongfengTable, type LiveAction, type TileFlyer } from '../components/dongfeng/DongfengTable'
import { type ChatBubbleMap } from '../components/dongfeng/TableCloth'
import { toDongfengTable } from '../components/dongfeng/fromTableState'
import { planTableMotion } from '../components/dongfeng/tableMotion'
import { sortDisplayTiles } from '../components/dongfeng/tileOrder'
import type { SeatDirection } from '../components/dongfeng/types'
import { MatchSummaryPage } from '../components/MatchSummaryPage'
import { ReconnectOverlay } from '../components/ReconnectOverlay'
import { RoundResultModal } from '../components/RoundResultModal'
import * as api from '../lib/api'
import { createResilientRoomSocket, type ResilientSocketController } from '../lib/resilientSocket'
import {
  playCallSound,
  playCountdownTick,
  playDiscardSound,
  playPropSound,
  playQuickChatVoice,
  playTenpaiChime,
  playTileDraw,
  playRecordedVoice,
  preloadCoreVoices,
  quickPhraseToChatKey,
  setBgmActive,
} from '../lib/sound'
import { connectRoomSocket } from '../lib/ws'
import type {
  AchievementUnlock,
  ActionType,
  ContinueVote,
  Room,
  Seat,
  TableAction,
  TableChatMessage,
  TableEffect,
  TableEvent,
  TablePropKind,
  TablePropMessage,
  TableState,
  TableStatePayload,
} from '../types/protocol'

const CONTINUE_ROUND_OPTIONS: Array<4 | 8 | 16> = [4, 8, 16]

function buildSummaryFallbackTableState(room: Room | null, playerId: string | undefined, roomCode: string): TableState {
  if (!room) {
    return {
      ...mockTableState,
      roomCode,
    }
  }
  const seats = room.seats ?? []
  const selfSeat = seats.find((seat) => seat.playerId && seat.playerId === playerId) ?? seats.find((seat) => seat.playerId)
  const selfIndex = selfSeat?.seatIndex ?? selfSeat?.index ?? 0
  const opponents = seats
    .filter((seat) => seat.playerId && seat.playerId !== selfSeat?.playerId)
    .map((seat, idx) => ({
      seatIndex: seat.seatIndex ?? seat.index ?? idx,
      nickname: seat.nickname ?? '牌友',
      avatar: seat.avatar,
      level: seat.level,
      title: seat.title,
      owner: seat.owner,
      score: 0,
      online: seat.online,
      melds: [] as string[][],
    }))

  return {
    ...mockTableState,
    roomCode: room.roomCode || roomCode,
    joinCode: room.joinCode,
    ruleSet: room.ruleSet,
    roundIndex: room.currentRound || 1,
    totalRounds: room.totalRounds || 8,
    phase: 'finished',
    phaseText: '本场已结束',
    currentEvent: '',
    opponents,
    selfPlayer: {
      seatIndex: selfIndex,
      nickname: selfSeat?.nickname ?? '你',
      avatar: selfSeat?.avatar,
      level: selfSeat?.level,
      title: selfSeat?.title,
      owner: selfSeat?.owner ?? room.ownerPlayerId === playerId,
      score: 0,
      online: true,
      melds: [],
    },
    selfMelds: [],
    handTiles: [],
    selfActions: [],
    centerDiscards: { top: [], left: [], right: [], bottom: [] },
    countdown: 0,
  }
}

function resolveCountdown(state: TableState | null): number {
  if (!state?.deadlineAt) {
    return state?.countdown ?? 0
  }
  const deadline = Date.parse(state.deadlineAt)
  if (Number.isNaN(deadline)) {
    return state.countdown
  }
  return Math.max(0, Math.ceil((deadline - Date.now()) / 1000))
}

const mockTableState: TableState = {
  roomCode: '824613',
  roundIndex: 3,
  totalRounds: 8,
  remainingTiles: 42,
  phase: 'acting',
  networkStatus: '网络正常',
  phaseText: '当前阶段：出牌中',
  currentEvent: '当前事件：阿发打出 8筒',
  opponents: [
    { seatIndex: 1, nickname: '林叔', score: 2, online: true, melds: [['5条', '5条', '5条'], ['2万', '2万', '2万']] },
    { seatIndex: 2, nickname: '阿强', score: -1, online: true, melds: [['东', '东', '东', '东']] },
    { seatIndex: 3, nickname: '阿发', score: 1, online: true, melds: [['8筒', '8筒', '8筒']], isCurrentTurn: true },
  ],
  selfPlayer: { seatIndex: 0, nickname: '你', score: -2, online: true, melds: [['1万', '1万', '1万'], ['白', '白', '白', '白']] },
  selfMelds: [['1万', '1万', '1万'], ['白', '白', '白', '白']],
  handTiles: ['1万', '2万', '3万', '5条', '5条', '5条', '7筒', '8筒', '9筒', '东', '东', '白', '白', '9万'],
  latestDraw: '9万',
  selfActions: [
    { type: 'pong', label: '碰', reactionWindowId: 'rw-1' },
    { type: 'ming_kong', label: '杠', reactionWindowId: 'rw-1' },
    { type: 'hu', label: '胡', reactionWindowId: 'rw-1' },
    { type: 'pass', label: '过', reactionWindowId: 'rw-1' },
  ],
  centerDiscards: {
    top: ['3万', '7万', '2条'],
    left: ['1筒', '5筒'],
    right: ['8筒', '9条'],
    bottom: ['东', '白'],
  },
  countdown: 9,
  timeoutAction: 'auto_discard',
  roundResult: {
    title: '本局结算',
    winnerLine: '阿强 · 点炮胡',
    deltas: [
      { nickname: '你', delta: -1 },
      { nickname: '阿强', delta: 1 },
      { nickname: '林叔', delta: 0 },
      { nickname: '阿发', delta: 0 },
    ],
    totalScores: [
      { nickname: '你', score: -3 },
      { nickname: '阿强', score: 2 },
      { nickname: '林叔', score: 1 },
      { nickname: '阿发', score: 0 },
    ],
  },
  matchSummary: {
    rankings: [
      { rank: 1, nickname: '阿强', score: 6, huCount: 4, discardLossCount: 0, winRounds: 4 },
      { rank: 2, nickname: '林叔', score: 2, huCount: 2, discardLossCount: 1, winRounds: 2 },
      { rank: 3, nickname: '阿发', score: -1, huCount: 1, discardLossCount: 2, winRounds: 1 },
      { rank: 4, nickname: '你', score: -7, huCount: 1, discardLossCount: 3, winRounds: 1 },
    ],
  },
}

type IndexedDiscardAction = {
  action: TableAction
  index: number
}

function resolveDiscardActionTileLabel(tile: string): string {
  if (tile === '东' || tile === '南' || tile === '西' || tile === '北' || tile === '中' || tile === '发' || tile === '白') {
    return tile
  }
  if (tile.length !== 2) {
    return tile
  }
  switch (tile[1]) {
    case 'W':
      return `${tile[0]}万`
    case 'T':
      return `${tile[0]}条`
    case 'B':
      return `${tile[0]}筒`
    default:
      return tile
  }
}

function resolveIndexedDiscardActions(handTiles: string[], actions: TableAction[]): IndexedDiscardAction[] {
  const indexedActions: IndexedDiscardAction[] = []

  for (const action of actions) {
    if (action.type !== 'discard') {
      continue
    }
    const label = resolveDiscardActionTileLabel(action.tile ?? '')
    handTiles.forEach((tile, index) => {
      if (tile === label) {
        indexedActions.push({ action, index })
      }
    })
  }

  return indexedActions
}

function withNetworkStatus(payload: TableStatePayload, networkStatus: string, previous?: TableState): TableState {
  return {
    ...payload,
    selfActions: payload.selfActions ?? [],
    networkStatus,
    matchSummary: previous?.matchSummary,
  }
}

function actionTone(type: ActionType): LiveAction['tone'] {
  if (type === 'pong') {
    return 'peng'
  }
  if (type === 'hu') {
    return 'hu'
  }
  if (type === 'pass') {
    return 'pass'
  }
  return 'gang'
}

function shownHand(handTiles: string[], latestDraw: string | undefined, phase: string, actions: TableAction[], wildcardTile?: string) {
  const draw = latestDraw ?? ''
  const acting = phase === 'acting' && actions.some((action) => action.type === 'discard')
  return sortDisplayTiles(handTiles, draw, acting && draw !== '' && handTiles.includes(draw), wildcardTile)
}

function findDiscardSource(phone: HTMLElement, tile: string | null, clicked: HTMLElement | null) {
  if (!tile) {
    return null
  }
  if (clicked?.isConnected && clicked.getAttribute('aria-label') === tile) {
    return clicked
  }
  const buttons = [...phone.querySelectorAll<HTMLElement>('.df-hand .df-tile')]
  return (
    buttons.find((button) => button.classList.contains('latest-draw') && button.getAttribute('aria-label') === tile) ??
    buttons.find((button) => button.getAttribute('aria-label') === tile) ??
    null
  )
}

function toPlayerAction(action: TableAction, tile?: string) {
  return {
    action: action.type,
    tile: tile ?? action.tile,
    reactionWindowId: action.reactionWindowId,
  }
}

export function TablePage({ state, example }: { state?: TableState; example?: 'settle' | 'finish' }) {
  const { roomCode = state?.roomCode ?? mockTableState.roomCode } = useParams()
  const navigate = useNavigate()
  const session = readSession()
  const sessionRoomCode = session?.roomCode
  const sessionPlayerToken = session?.playerToken
  const socketRef = useRef<WebSocket | null>(null)
  const socketControllerRef = useRef<ResilientSocketController | null>(null)
  const phoneRef = useRef<HTMLDivElement>(null)
  const riverSlotRef = useRef<HTMLDivElement>(null)
  const clickedTileRef = useRef<HTMLElement | null>(null)
  const motionTimerRef = useRef<number | null>(null)
  const bubbleTimersRef = useRef<Partial<Record<SeatDirection, number>>>({})
  const { vfxQuality, voicePack } = useTheme()
  const vfxQualityRef = useRef(vfxQuality)
  vfxQualityRef.current = vfxQuality
  const selfSeatRef = useRef(state?.selfPlayer.seatIndex ?? 0)
  const prevDiscardTrackRef = useRef<{
    roundIndex: number
    counts: Record<'top' | 'right' | 'bottom' | 'left', number>
  } | null>(null)
  const prevCountdownRef = useRef<number | null>(null)
  const prevTenpaiRef = useRef<boolean | null>(null)
  const roomRef = useRef<Room | null>(null)
  const hasMatchSummaryRef = useRef(Boolean(state?.matchSummary))
  const effectTimerRef = useRef<number | null>(null)
  const settleDelayTimerRef = useRef<number | null>(null)
  const mountedRef = useRef(true)
  const [tableState, setTableState] = useState<TableState | null>(state ?? null)
  const [activeEffect, setActiveEffect] = useState<TableEffect | null>(null)
  const [activeProps, setActiveProps] = useState<TablePropMessage[]>([])
  const [propCooldown, setPropCooldown] = useState(false)
  const [achievementToasts, setAchievementToasts] = useState<AchievementUnlock[]>([])
  const shownAchRoundRef = useRef<number | null>(null)
  const [holdingSettlement, setHoldingSettlement] = useState(false)
  const [roomSeats, setRoomSeats] = useState<Seat[]>([])
  const [continueVote, setContinueVote] = useState<ContinueVote | null>(null)
  const [selectedContinueRounds, setSelectedContinueRounds] = useState<4 | 8 | 16>(8)
  const [continueSubmitting, setContinueSubmitting] = useState(false)
  const [finishConfirmOpen, setFinishConfirmOpen] = useState(false)
  const [finishingMatch, setFinishingMatch] = useState(false)
  const [transferModalOpen, setTransferModalOpen] = useState(false)
  const [transferringOwner, setTransferringOwner] = useState(false)
  const [chatMessages, setChatMessages] = useState<TableChatMessage[]>([])
  const [chatBubbles, setChatBubbles] = useState<ChatBubbleMap>({})
  const [flyer, setFlyer] = useState<TileFlyer | null>(null)
  const [dealing, setDealing] = useState(false)
  const [holdLastDiscard, setHoldLastDiscard] = useState(false)
  const [socketDisconnected, setSocketDisconnected] = useState(false)
  const [roomExpired, setRoomExpired] = useState(false)
  const [sessionSuperseded, setSessionSuperseded] = useState(false)
  const [reconnectAttempts, setReconnectAttempts] = useState(0)
  const [actionError, setActionError] = useState('')
  const [startingNextRound, setStartingNextRound] = useState(false)
  const [visibleCountdown, setVisibleCountdown] = useState(() => resolveCountdown(state ?? null))

  useEffect(() => {
    preloadCoreVoices(voicePack)
  }, [voicePack])

  useEffect(() => {
    setBgmActive(true)
    return () => {
      setBgmActive(false)
    }
  }, [])

  useEffect(() => {
    mountedRef.current = true
    return () => {
      mountedRef.current = false
      if (motionTimerRef.current !== null) {
        window.clearTimeout(motionTimerRef.current)
      }
      if (effectTimerRef.current !== null) {
        window.clearTimeout(effectTimerRef.current)
      }
      if (settleDelayTimerRef.current !== null) {
        window.clearTimeout(settleDelayTimerRef.current)
      }
      for (const timer of Object.values(bubbleTimersRef.current)) {
        if (timer !== undefined) {
          window.clearTimeout(timer)
        }
      }
    }
  }, [])

  const pushChatMessage = (msg: TableChatMessage) => {
    setChatMessages((prev) => [...prev.slice(-29), msg])
    const hasRecordedVoice = Boolean(msg.audioUrl)
    const hasQuickVoice = !hasRecordedVoice && Boolean(quickPhraseToChatKey(msg.text))
    if (hasRecordedVoice && msg.seatIndex !== selfSeatRef.current) {
      playRecordedVoice(msg.audioUrl!)
    } else if (hasQuickVoice) {
      playQuickChatVoice(msg.text)
    }
    const distance = (msg.seatIndex - selfSeatRef.current + 4) % 4
    const direction: SeatDirection = distance === 0 ? 'self' : distance === 1 ? 'right' : distance === 2 ? 'top' : 'left'
    setChatBubbles((prev) => ({
      ...prev,
      [direction]: {
        id: msg.id,
        text: msg.text,
        nickname: msg.nickname,
        hasVoice: hasQuickVoice || hasRecordedVoice,
        audioUrl: msg.audioUrl,
        audioDurationMs: msg.audioDurationMs,
      },
    }))
    const existingTimer = bubbleTimersRef.current[direction]
    if (existingTimer !== undefined) {
      window.clearTimeout(existingTimer)
    }
    const bubbleDurationMs = hasRecordedVoice ? Math.max(5500, (msg.audioDurationMs ?? 3000) + 2500) : 4500
    bubbleTimersRef.current[direction] = window.setTimeout(() => {
      if (!mountedRef.current) {
        return
      }
      setChatBubbles((prev) => {
        if (prev[direction]?.id !== msg.id) {
          return prev
        }
        const next = { ...prev }
        delete next[direction]
        return next
      })
    }, bubbleDurationMs)
  }

  useEffect(() => {
    if (state) {
      setTableState(state)
      return
    }
    if (!sessionPlayerToken || sessionRoomCode !== roomCode) {
      setTableState(mockTableState)
      return
    }

    let disposed = false
    setRoomExpired(false)
    setSessionSuperseded(false)
    setReconnectAttempts(0)
    const controller = createResilientRoomSocket({
      connect: () => connectRoomSocket(roomCode, sessionPlayerToken),
      onSocketChange: (socket) => {
        socketRef.current = socket
      },
      onOpen: () => {
        setSocketDisconnected(false)
        setRoomExpired(false)
        setReconnectAttempts(0)
        setActionError('')
        setTableState((current) => (current ? { ...current, networkStatus: '网络正常' } : current))
      },
      onMessage: (event) => {
        const payload = JSON.parse(event.data) as TableEvent
        if (payload.type === 'room.snapshot') {
          roomRef.current = payload.data
          setRoomSeats(payload.data.seats ?? [])
          setTableState((current) => {
            if (!current) {
              return current
            }
            const seats = payload.data.seats ?? []
            const seatByIndex = new Map<number, Seat>()
            for (let i = 0; i < seats.length; i += 1) {
              const s = seats[i]
              seatByIndex.set(s.seatIndex ?? s.index ?? i, s)
            }
            const updatedSelfSeat = seatByIndex.get(current.selfPlayer.seatIndex)
            return {
              ...current,
              totalRounds: payload.data.totalRounds || current.totalRounds,
              selfPlayer: updatedSelfSeat
                ? {
                    ...current.selfPlayer,
                    owner: Boolean(updatedSelfSeat.owner),
                    trustee: Boolean(updatedSelfSeat.trustee),
                  }
                : current.selfPlayer,
              opponents: current.opponents.map((opp) => {
                const matched = seatByIndex.get(opp.seatIndex)
                return matched
                  ? {
                      ...opp,
                      owner: Boolean(matched.owner),
                      online: matched.online,
                      trustee: Boolean(matched.trustee),
                    }
                  : opp
              }),
            }
          })
          return
        }
        if (payload.type === 'room.continue_vote') {
          setContinueSubmitting(false)
          setContinueVote(payload.data.status === 'approved' ? null : payload.data)
          return
        }
        if (payload.type === 'table.effect') {
          const effect = payload.data
          playCallSound(effect.kind)
          const { durationMs, settleDelayMs } = resolveEffectTiming(effect.actorLevel, effect.kind, vfxQualityRef.current)
          if (effectTimerRef.current !== null) {
            window.clearTimeout(effectTimerRef.current)
            effectTimerRef.current = null
          }
          if (settleDelayTimerRef.current !== null) {
            window.clearTimeout(settleDelayTimerRef.current)
            settleDelayTimerRef.current = null
          }
          if (durationMs > 0) {
            setActiveEffect(effect)
            effectTimerRef.current = window.setTimeout(() => {
              if (!mountedRef.current) {
                return
              }
              setActiveEffect((current) => (current?.id === effect.id ? null : current))
              effectTimerRef.current = null
            }, durationMs)
            if (settleDelayMs > 0) {
              setHoldingSettlement(true)
              settleDelayTimerRef.current = window.setTimeout(() => {
                if (!mountedRef.current) {
                  return
                }
                setHoldingSettlement(false)
                settleDelayTimerRef.current = null
              }, settleDelayMs)
            }
          }
          return
        }
        if (payload.type === 'table.snapshot') {
          const nextCenter = payload.data.centerDiscards
          const nextCounts = {
            top: nextCenter?.top?.length ?? 0,
            right: nextCenter?.right?.length ?? 0,
            bottom: nextCenter?.bottom?.length ?? 0,
            left: nextCenter?.left?.length ?? 0,
          }
          const prevTrack = prevDiscardTrackRef.current
          let playedDiscardVoice = false
          if (prevTrack && prevTrack.roundIndex === payload.data.roundIndex) {
            const seats: Array<'bottom' | 'right' | 'top' | 'left'> = ['bottom', 'right', 'top', 'left']
            for (const seat of seats) {
              const list = nextCenter?.[seat] ?? []
              if (list.length > prevTrack.counts[seat]) {
                const newestTile = list[list.length - 1]
                if (newestTile) {
                  playDiscardSound(newestTile)
                  playedDiscardVoice = true
                }
                break
              }
            }
          }
          prevDiscardTrackRef.current = {
            roundIndex: payload.data.roundIndex,
            counts: nextCounts,
          }

          const phone = phoneRef.current
          if (phone) {
            const actions = payload.data.selfActions ?? []
            const acting = payload.data.phase === 'acting' && actions.some((action) => action.type === 'discard')
            const nextLatestDraw = payload.data.latestDraw ?? ''
            const nextWildcard = payload.data.wildcardTile || (payload.data.ruleSet === 'hongzhong' ? '中' : undefined)
            const plan = planTableMotion({
              previousHand: [...phone.querySelectorAll<HTMLElement>('.df-hand .df-tile')].map((button) => button.getAttribute('aria-label') ?? ''),
              previousDiscards: [...phone.querySelectorAll<HTMLImageElement>('.df-discards-bottom img')].map((img) => img.alt),
              nextHand: shownHand(payload.data.handTiles, nextLatestDraw, payload.data.phase, actions, nextWildcard),
              nextDiscards: payload.data.centerDiscards?.bottom ?? [],
              nextLatestDraw,
              acting,
            })
            const source = findDiscardSource(phone, plan.discardTile, clickedTileRef.current)
            const slot = riverSlotRef.current?.getBoundingClientRect()
            const phoneBox = phone.getBoundingClientRect()
            if (plan.dealDraw) {
              setDealing(true)
              if (!playedDiscardVoice) {
                playTileDraw()
              }
            }
            if (plan.discardTile && source && slot) {
              const from = source.getBoundingClientRect()
              setHoldLastDiscard(true)
              setFlyer({
                tile: plan.discardTile,
                x: from.left - phoneBox.left,
                y: from.top - phoneBox.top,
                w: from.width,
                h: from.height,
                tx: slot.left - phoneBox.left,
                ty: slot.top - phoneBox.top,
                tw: Math.max(22, slot.width),
                th: Math.max(32, slot.height),
                phase: 'start',
              })
              requestAnimationFrame(() => {
                requestAnimationFrame(() => {
                  if (mountedRef.current) {
                    setFlyer((active) => (active && active.tile === plan.discardTile ? { ...active, phase: 'go' } : active))
                  }
                })
              })
            }
            if (plan.discardTile || plan.dealDraw) {
              if (motionTimerRef.current !== null) {
                window.clearTimeout(motionTimerRef.current)
              }
              motionTimerRef.current = window.setTimeout(() => {
                if (!mountedRef.current) {
                  return
                }
                setFlyer(null)
                setHoldLastDiscard(false)
                setDealing(false)
              }, 560)
            }
          }
          setSocketDisconnected(false)
          setActionError('')
          setStartingNextRound(false)
          setContinueVote(null)
          if (!payload.data.roundResult) {
            setHoldingSettlement(false)
            if (settleDelayTimerRef.current !== null) {
              window.clearTimeout(settleDelayTimerRef.current)
              settleDelayTimerRef.current = null
            }
          }
          hasMatchSummaryRef.current = false
          const selfReward = payload.data.roundResult?.expRewards?.find(
            (r) => r.seatIndex === payload.data.selfPlayer.seatIndex && r.newAchievements && r.newAchievements.length > 0,
          )
          if (selfReward?.newAchievements && shownAchRoundRef.current !== payload.data.roundIndex) {
            shownAchRoundRef.current = payload.data.roundIndex
            const unlocked = selfReward.newAchievements
            playTenpaiChime()
            setAchievementToasts(unlocked)
            window.setTimeout(() => {
              if (mountedRef.current) {
                setAchievementToasts([])
              }
            }, 4200)
          }
          setTableState((current) => {
            const next = withNetworkStatus(payload.data, '网络正常', current ?? undefined)
            return {
              ...next,
              matchSummary: undefined,
            }
          })
          return
        }
        if (payload.type === 'match.summary') {
          setStartingNextRound(false)
          setFinishConfirmOpen(false)
          setFinishingMatch(false)
          setHoldingSettlement(false)
          setActiveEffect(null)
          hasMatchSummaryRef.current = true
          setTableState((current) => {
            const base = current ?? buildSummaryFallbackTableState(roomRef.current, session?.playerId, roomCode)
            return {
              ...base,
              matchSummary: payload.data.summary,
            }
          })
          return
        }
        if (payload.type === 'action.rejected') {
          setActionError(payload.data.message)
          return
        }
        if (payload.type === 'table.chat') {
          pushChatMessage(payload.data)
          return
        }
        if (payload.type === 'table.prop') {
          const item = payload.data
          playPropSound(item.prop)
          setActiveProps((prev) => [...prev.slice(-7), item])
          window.setTimeout(() => {
            if (mountedRef.current) {
              setActiveProps((prev) => prev.filter((p) => p.id !== item.id))
            }
          }, 1550)
          return
        }
        if (payload.type === 'room.dismissed') {
          controller.stop()
          clearSession()
          navigate(readAuthUser() || readGuestIdentity() ? '/lobby' : '/')
        }
      },
      onDisconnect: () => {
        setSocketDisconnected(true)
        setReconnectAttempts((count) => count + 1)
        setTableState((current) => (current ? { ...current, networkStatus: '正在重连' } : current))
        if (typeof api.probeRoomStatus === 'function') {
          void api
            .probeRoomStatus(
              roomCode,
              session?.playerId,
              hasMatchSummaryRef.current ? { allowFinished: true } : undefined,
            )
            .then((status) => {
              if (disposed || status !== 'expired') {
                return
              }
              controller.stop()
              clearSession()
              setRoomExpired(true)
              setTableState((current) => (current ? { ...current, networkStatus: '房间已超时' } : current))
            })
        }
      },
      onSuperseded: () => {
        setSocketDisconnected(true)
        setSessionSuperseded(true)
        setTableState((current) => (current ? { ...current, networkStatus: '已被接管' } : current))
      },
    })
    socketControllerRef.current = controller

    return () => {
      disposed = true
      if (socketControllerRef.current === controller) {
        socketControllerRef.current = null
      }
      controller.dispose()
    }
  }, [navigate, roomCode, session?.playerId, sessionRoomCode, sessionPlayerToken, state])

  useEffect(() => {
    setVisibleCountdown(resolveCountdown(tableState ?? state ?? null))

    if (!(tableState ?? state)?.deadlineAt) {
      return
    }

    const timer = window.setInterval(() => {
      setVisibleCountdown(resolveCountdown(tableState ?? state ?? null))
    }, 1000)

    return () => {
      window.clearInterval(timer)
    }
  }, [state, tableState])

  useEffect(() => {
    if (state || !tableState?.matchSummary) {
      return
    }
    navigate(`/room/${roomCode}/table`, { replace: true })
  }, [navigate, roomCode, state, tableState?.matchSummary])

  const currentState = state ?? tableState ?? mockTableState
  selfSeatRef.current = currentState.selfPlayer.seatIndex
  const discardActionList = useMemo(
    () => (currentState.selfActions ?? []).filter((action) => action.type === 'discard'),
    [currentState.selfActions],
  )
  const wildcardTile = currentState.wildcardTile || (currentState.ruleSet === 'hongzhong' ? '中' : undefined)
  const isPlayerActingTurn = currentState.phase === 'acting' && discardActionList.length > 0
  const hasAnyTenpaiNow = Boolean((currentState.waits && currentState.waits.length > 0) || (currentState.discardWaits && Object.keys(currentState.discardWaits).length > 0))

  useEffect(() => {
    if (!isPlayerActingTurn || currentState.roundResult || currentState.matchSummary) {
      prevCountdownRef.current = null
      return
    }
    if (visibleCountdown >= 1 && visibleCountdown <= 5 && prevCountdownRef.current !== visibleCountdown) {
      playCountdownTick(visibleCountdown <= 3)
    }
    prevCountdownRef.current = visibleCountdown
  }, [currentState.matchSummary, currentState.roundResult, isPlayerActingTurn, visibleCountdown])

  useEffect(() => {
    if (prevTenpaiRef.current === false && hasAnyTenpaiNow && !currentState.roundResult && !currentState.matchSummary) {
      playTenpaiChime()
    }
    prevTenpaiRef.current = hasAnyTenpaiNow
  }, [currentState.matchSummary, currentState.roundResult, hasAnyTenpaiNow])
  const displayHandTiles = useMemo(
    () => sortDisplayTiles(currentState.handTiles, currentState.latestDraw, isPlayerActingTurn, wildcardTile),
    [currentState.handTiles, currentState.latestDraw, isPlayerActingTurn, wildcardTile],
  )
  const latestDraw = currentState.latestDraw ?? ''
  const separateDraw = isPlayerActingTurn && latestDraw !== '' && currentState.handTiles.includes(latestDraw)
  const tableModel = useMemo(
    () => toDongfengTable({ state: currentState, displayHand: displayHandTiles, separateDraw, countdown: visibleCountdown }),
    [currentState, displayHandTiles, separateDraw, visibleCountdown],
  )
  const reactionActions = useMemo(
    () => (currentState.selfActions ?? []).filter((action) => action.type !== 'discard'),
    [currentState.selfActions],
  )
  const discardActions = useMemo(
    () => resolveIndexedDiscardActions(displayHandTiles, discardActionList),
    [displayHandTiles, discardActionList],
  )
  const isOwner = currentState.selfPlayer.owner ?? currentState.selfPlayer.seatIndex === 0
  const canStartNextRound = Boolean(currentState.roundResult) && !currentState.matchSummary && isOwner && !startingNextRound

  const handleAction = (action: TableAction, tile?: string) => {
    if (!sessionPlayerToken || sessionRoomCode !== roomCode || !socketRef.current || socketDisconnected) {
      return
    }
    setActionError('')
    socketRef.current.send(JSON.stringify({ type: 'player.action', data: toPlayerAction(action, tile) }))
  }

  const handleSendChat = (text: string, quick = false) => {
    const cleaned = text.trim()
    if (!cleaned) {
      return
    }
    if (sessionPlayerToken && sessionRoomCode === roomCode && socketRef.current && !socketDisconnected) {
      socketRef.current.send(JSON.stringify({ type: 'player.chat', data: { text: cleaned, quick } }))
      return
    }
    pushChatMessage({
      id: `local-${Date.now()}`,
      roomCode,
      seatIndex: currentState.selfPlayer.seatIndex,
      nickname: currentState.selfPlayer.nickname,
      text: cleaned,
      quick,
      sentAt: new Date().toISOString(),
    })
  }

  const canUseVoiceChat = Boolean(readAuthUser())
  const handleSendVoice = (clip: { audioUrl: string; durationMs: number }) => {
    if (!canUseVoiceChat || !clip.audioUrl) {
      return
    }
    const sec = Math.max(1, Math.round(clip.durationMs / 1000))
    const label = `[语音 ${sec}"]`
    if (sessionPlayerToken && sessionRoomCode === roomCode && socketRef.current && !socketDisconnected) {
      socketRef.current.send(
        JSON.stringify({
          type: 'player.chat',
          data: { text: label, audioUrl: clip.audioUrl, audioDurationMs: clip.durationMs },
        }),
      )
    }
  }

  const handleToggleTrustee = (enabled: boolean) => {
    if (sessionPlayerToken && sessionRoomCode === roomCode && socketRef.current && !socketDisconnected) {
      socketRef.current.send(JSON.stringify({ type: 'player.trustee', data: { enabled } }))
      setTableState((current) =>
        current
          ? {
              ...current,
              selfPlayer: {
                ...current.selfPlayer,
                trustee: enabled,
              },
            }
          : current,
      )
    }
  }

  const handleSendProp = (targetSeat: number, prop: TablePropKind) => {
    if (propCooldown) {
      return
    }
    setPropCooldown(true)
    window.setTimeout(() => {
      if (mountedRef.current) {
        setPropCooldown(false)
      }
    }, 1400)
    if (sessionPlayerToken && sessionRoomCode === roomCode && socketRef.current && !socketDisconnected) {
      socketRef.current.send(JSON.stringify({ type: 'player.prop', data: { targetSeat, prop } }))
      return
    }
    const localProp: TablePropMessage = {
      id: `local-prop-${Date.now()}`,
      roomCode,
      fromSeat: currentState.selfPlayer.seatIndex,
      fromName: currentState.selfPlayer.nickname,
      targetSeat,
      targetName: currentState.opponents.find((o) => o.seatIndex === targetSeat)?.nickname ?? '',
      prop,
      sentAt: new Date().toISOString(),
    }
    playPropSound(prop)
    setActiveProps((prev) => [...prev.slice(-7), localProp])
    window.setTimeout(() => {
      if (mountedRef.current) {
        setActiveProps((prev) => prev.filter((p) => p.id !== localProp.id))
      }
    }, 1550)
  }

  const handleStartNextRound = async () => {
    if (!sessionPlayerToken || sessionRoomCode !== roomCode || !canStartNextRound) {
      return
    }
    setStartingNextRound(true)
    setActionError('')
    try {
      await api.startNextRound(roomCode, sessionPlayerToken)
    } catch (err) {
      setActionError(err instanceof Error ? err.message : '开始下一局失败')
      setStartingNextRound(false)
    }
  }

  const handleBackHome = () => {
    if (currentState.matchSummary && sessionPlayerToken && sessionRoomCode === roomCode && typeof api.leaveFinishedRoom === 'function') {
      void api.leaveFinishedRoom(roomCode, sessionPlayerToken)
    }
    socketControllerRef.current?.stop()
    clearSession()
    navigate(readAuthUser() || readGuestIdentity() ? '/lobby' : '/')
  }

  const openFinishConfirm = () => {
    setActionError('')
    setFinishConfirmOpen(true)
    if (roomRef.current?.solo && sessionPlayerToken && sessionRoomCode === roomCode && typeof api.setSoloRoomPaused === 'function') {
      void api.setSoloRoomPaused(roomCode, sessionPlayerToken, true).catch(() => undefined)
    }
  }

  const closeFinishConfirm = () => {
    if (finishingMatch) {
      return
    }
    setFinishConfirmOpen(false)
    if (roomRef.current?.solo && sessionPlayerToken && sessionRoomCode === roomCode && typeof api.setSoloRoomPaused === 'function') {
      void api.setSoloRoomPaused(roomCode, sessionPlayerToken, false).catch(() => undefined)
    }
  }

  const handleFinishMatchEarly = async () => {
    if (!sessionPlayerToken || sessionRoomCode !== roomCode || !isOwner || finishingMatch || typeof api.finishMatchEarly !== 'function') {
      return
    }
    setFinishingMatch(true)
    setActionError('')
    try {
      const summary = await api.finishMatchEarly(roomCode, sessionPlayerToken)
      setFinishConfirmOpen(false)
      hasMatchSummaryRef.current = true
      setTableState((current) => (current ? { ...current, matchSummary: summary } : current))
    } catch (err) {
      const msg = err instanceof Error ? err.message : '提前解散房间失败'
      if (roomRef.current?.solo && /not found/i.test(msg)) {
        handleBackHome()
        return
      }
      setActionError(msg)
    } finally {
      setFinishingMatch(false)
    }
  }

  const handleTransferOwner = async (targetSeatIndex: number) => {
    if (!sessionPlayerToken || sessionRoomCode !== roomCode || !isOwner || transferringOwner || typeof api.transferOwner !== 'function') {
      return
    }
    setTransferringOwner(true)
    setActionError('')
    try {
      const nextRoom = await api.transferOwner(roomCode, sessionPlayerToken, targetSeatIndex)
      roomRef.current = nextRoom
      setRoomSeats(nextRoom.seats ?? [])
      setTableState((current) => {
        if (!current) {
          return current
        }
        return {
          ...current,
          selfPlayer: { ...current.selfPlayer, owner: false },
          opponents: current.opponents.map((opp) => ({
            ...opp,
            owner: opp.seatIndex === targetSeatIndex,
          })),
        }
      })
      setTransferModalOpen(false)
    } catch (err) {
      setActionError(err instanceof Error ? err.message : '转让房主失败')
    } finally {
      setTransferringOwner(false)
    }
  }

  const handleProposeContinue = async () => {
    if (!sessionPlayerToken || sessionRoomCode !== roomCode || !isOwner || continueSubmitting || typeof api.proposeContinue !== 'function') {
      return
    }
    setContinueSubmitting(true)
    setActionError('')
    try {
      const vote = await api.proposeContinue(roomCode, sessionPlayerToken, selectedContinueRounds)
      setContinueVote(vote.status === 'approved' ? null : vote)
    } catch (err) {
      setActionError(err instanceof Error ? err.message : '发起续局失败')
    } finally {
      setContinueSubmitting(false)
    }
  }

  const handleRespondContinue = async (decision: 'agree' | 'reject') => {
    if (
      !sessionPlayerToken ||
      sessionRoomCode !== roomCode ||
      !continueVote ||
      continueVote.status !== 'pending' ||
      continueSubmitting ||
      typeof api.respondContinue !== 'function'
    ) {
      return
    }
    setContinueSubmitting(true)
    setActionError('')
    try {
      const updated = await api.respondContinue(roomCode, sessionPlayerToken, continueVote.voteId, decision)
      setContinueVote(updated.status === 'approved' ? null : updated)
    } catch (err) {
      setActionError(err instanceof Error ? err.message : '提交续局确认失败')
    } finally {
      setContinueSubmitting(false)
    }
  }

  const seatNameLookup = useMemo(() => {
    const names = new Map<number, string>()
    names.set(currentState.selfPlayer.seatIndex, currentState.selfPlayer.nickname)
    for (const opp of currentState.opponents) {
      names.set(opp.seatIndex, opp.nickname)
    }
    for (let i = 0; i < roomSeats.length; i += 1) {
      const seat = roomSeats[i]
      if (seat.playerId && seat.nickname) {
        names.set(seat.seatIndex ?? seat.index ?? i, seat.nickname)
      }
    }
    return names
  }, [currentState.opponents, currentState.selfPlayer.nickname, currentState.selfPlayer.seatIndex, roomSeats])

  const isSoloRoom = Boolean(roomRef.current?.solo)
  const canTransferInTable =
    !isSoloRoom &&
    Boolean(sessionPlayerToken && sessionRoomCode === roomCode) &&
    isOwner &&
    currentState.opponents.length > 0 &&
    continueVote?.status !== 'pending'

  const nextRoundButton = isOwner ? (
    <div className="df-round-footer-actions">
      <button type="button" className="primary-button" disabled={!canStartNextRound || finishingMatch} onClick={handleStartNextRound}>
        {startingNextRound ? '正在开始下一局' : '开始下一局'}
      </button>
      {sessionPlayerToken && sessionRoomCode === roomCode ? (
        <div className="df-round-owner-secondary">
          <button
            type="button"
            className="df-btn df-btn-danger df-sheet-sub-btn"
            disabled={startingNextRound || finishingMatch}
            onClick={openFinishConfirm}
          >
            <Trash2 size={14} aria-hidden="true" />
            解散房间
          </button>
          {canTransferInTable ? (
            <button
              type="button"
              className="df-btn df-btn-ghost df-sheet-sub-btn"
              disabled={startingNextRound || finishingMatch}
              onClick={() => setTransferModalOpen(true)}
            >
              <Crown size={14} aria-hidden="true" />
              转让房主
            </button>
          ) : null}
        </div>
      ) : null}
    </div>
  ) : (
    <button type="button" className="secondary-button" disabled>
      等待房主开始下一局
    </button>
  )

  const selfDecision = continueVote?.decisions?.[String(currentState.selfPlayer.seatIndex)]
  const agreedCount = continueVote
    ? continueVote.requiredSeats.filter((seatIdx) => continueVote.decisions?.[String(seatIdx)] === 'agree').length
    : 0
  const showLiveContinue = Boolean(sessionPlayerToken && sessionRoomCode === roomCode && !example)
  const showContinueControls = showLiveContinue && !isSoloRoom

  const summaryFooter = (
    <div className="df-summary-footer-stack">
      {showContinueControls && continueVote && continueVote.status === 'pending' ? (
        <div className="df-continue-vote-box" role="region" aria-label="续局确认">
          <div className="df-continue-vote-head">
            <strong>
              <RotateCcw size={14} aria-hidden="true" />
              {continueVote.proposerName} 发起续局：再续 +{continueVote.addedRounds} 局
            </strong>
            <span>
              已确认 {agreedCount}/{continueVote.requiredSeats.length}
            </span>
          </div>
          <p className="df-continue-vote-tip">全员同意后继续，总分累积</p>
          <div className="df-continue-seat-list">
            {continueVote.requiredSeats.map((seatIdx) => {
              const dec = continueVote.decisions?.[String(seatIdx)]
              const label = seatNameLookup.get(seatIdx) ?? `座位 ${seatIdx + 1}`
              return (
                <span
                  key={seatIdx}
                  className={`df-continue-seat-chip ${dec === 'agree' ? 'is-agree' : dec === 'reject' ? 'is-reject' : 'is-wait'}`}
                >
                  <b>{label}</b>
                  <em>{dec === 'agree' ? '已同意' : dec === 'reject' ? '已拒绝' : '待确认'}</em>
                </span>
              )
            })}
          </div>
          {!selfDecision ? (
            <div className="df-continue-vote-actions">
              <button
                type="button"
                className="df-btn df-btn-primary df-sheet-sub-btn"
                disabled={continueSubmitting}
                onClick={() => void handleRespondContinue('agree')}
              >
                <Check size={14} aria-hidden="true" />
                同意续局
              </button>
              <button
                type="button"
                className="df-btn df-btn-danger df-sheet-sub-btn"
                disabled={continueSubmitting}
                onClick={() => void handleRespondContinue('reject')}
              >
                <X size={14} aria-hidden="true" />
                拒绝续局
              </button>
            </div>
          ) : (
            <p className="df-continue-waiting-tip">你已同意续局，等待其他牌友确认…</p>
          )}
        </div>
      ) : null}

      {showContinueControls && continueVote && continueVote.status === 'rejected' ? (
        <p className="df-continue-status-note is-rejected" role="status">
          {continueVote.rejectedByName ? `「${continueVote.rejectedByName}」已拒绝或离开，本次续局已取消` : '有牌友拒绝或离开，本次续局已取消'}
        </p>
      ) : null}

      {showContinueControls && continueVote && continueVote.status === 'expired' ? (
        <p className="df-continue-status-note is-rejected" role="status">
          续局确认已超时，房主可重新发起续局
        </p>
      ) : null}

      {showContinueControls && isOwner && continueVote?.status !== 'pending' ? (
        <div className="df-continue-propose-box" aria-label="续局设置">
          <div className="df-continue-rounds-row" role="group" aria-label="选择续局局数">
            {CONTINUE_ROUND_OPTIONS.map((count) => (
              <button
                key={count}
                type="button"
                className={selectedContinueRounds === count ? 'df-continue-round-pill is-selected' : 'df-continue-round-pill'}
                aria-pressed={selectedContinueRounds === count}
                disabled={continueSubmitting}
                onClick={() => setSelectedContinueRounds(count)}
              >
                +{count} 局
              </button>
            ))}
          </div>
          <button
            type="button"
            className="df-btn df-btn-primary df-sheet-sub-btn"
            disabled={continueSubmitting}
            onClick={() => void handleProposeContinue()}
          >
            <Play size={14} aria-hidden="true" />
            {continueSubmitting ? '发起中…' : `发起续局（+${selectedContinueRounds} 局）`}
          </button>
        </div>
      ) : null}

      <div className="df-summary-bottom-row">
        {canTransferInTable ? (
          <button
            type="button"
            className="df-btn df-btn-ghost df-sheet-sub-btn"
            disabled={transferringOwner}
            onClick={() => setTransferModalOpen(true)}
          >
            <Crown size={14} aria-hidden="true" />
            转让房主
          </button>
        ) : null}
        <button type="button" className="primary-button" onClick={handleBackHome}>
          返回首页
        </button>
      </div>
    </div>
  )

  const exampleNav = example ? (
    <nav className="df-example-nav" aria-label="示例页面">
      <Link to="/hall/settle" aria-current={example === 'settle' ? 'page' : undefined}>
        本局结算
      </Link>
      <Link to="/hall/finish" aria-current={example === 'finish' ? 'page' : undefined}>
        整场结束
      </Link>
    </nav>
  ) : null
  const handleSkipEffect = () => {
    if (effectTimerRef.current !== null) {
      window.clearTimeout(effectTimerRef.current)
      effectTimerRef.current = null
    }
    if (settleDelayTimerRef.current !== null) {
      window.clearTimeout(settleDelayTimerRef.current)
      settleDelayTimerRef.current = null
    }
    setActiveEffect(null)
    setHoldingSettlement(false)
  }

  const sheet = currentState.matchSummary ? (
    <div className="df-sheet">
      {exampleNav}
      <MatchSummaryPage
        summary={currentState.matchSummary}
        ruleSet={currentState.ruleSet}
        roomCode={roomRef.current?.joinCode || currentState.roomCode}
        footer={summaryFooter}
      />
    </div>
  ) : currentState.roundResult && !holdingSettlement ? (
    <div className="df-sheet">
      {exampleNav}
      <RoundResultModal open result={currentState.roundResult} footer={nextRoundButton} />
    </div>
  ) : null
  const ownerModals = (
    <>
      {finishConfirmOpen ? (
        <div
          className="df-modal-backdrop"
          role="alertdialog"
          aria-modal="true"
          aria-label="确认提前解散房间"
          onClick={closeFinishConfirm}
        >
          <div className="df-modal-panel df-confirm-modal" onClick={(event) => event.stopPropagation()}>
            <div className="df-card-heading">
              <h2>{roomRef.current?.solo ? '结束当前单人牌局？' : '解散房间并结束牌局？'}</h2>
              <p>{roomRef.current?.solo ? '牌局已暂停，确认后立即结束并结算当前战绩' : '立即结束本场并结算当前总分？'}</p>
            </div>
            {actionError ? (
              <p className="df-alert df-inline-alert" role="alert">
                {actionError}
              </p>
            ) : null}
            <div className="df-modal-actions">
              <button
                type="button"
                className="df-btn df-btn-danger"
                disabled={finishingMatch}
                onClick={() => void handleFinishMatchEarly()}
              >
                {finishingMatch ? '结算中…' : roomRef.current?.solo ? '确认结束' : '确认解散并结算'}
              </button>
              <button
                type="button"
                className="df-btn df-btn-ghost"
                disabled={finishingMatch}
                onClick={closeFinishConfirm}
              >
                {roomRef.current?.solo ? '继续游玩' : '取消'}
              </button>
            </div>
          </div>
        </div>
      ) : null}

      {transferModalOpen ? (
        <div
          className="df-modal-backdrop"
          role="dialog"
          aria-modal="true"
          aria-label="选择新房主"
          onClick={() => !transferringOwner && setTransferModalOpen(false)}
        >
          <div className="df-modal-panel df-confirm-modal" onClick={(event) => event.stopPropagation()}>
            <div className="df-card-heading">
              <h2>转让房主</h2>
            </div>
            <div className="df-transfer-list">
              {currentState.opponents.map((opp) => (
                <button
                  key={opp.seatIndex}
                  type="button"
                  className="df-transfer-target-btn"
                  disabled={transferringOwner}
                  onClick={() => void handleTransferOwner(opp.seatIndex)}
                >
                  <span>{opp.nickname}</span>
                  <em>
                    <Crown size={12} aria-hidden="true" />
                    设为房主
                  </em>
                </button>
              ))}
            </div>
            <button
              type="button"
              className="df-btn df-btn-ghost"
              disabled={transferringOwner}
              onClick={() => setTransferModalOpen(false)}
            >
              取消
            </button>
          </div>
        </div>
      ) : null}
    </>
  )
  const liveExtras = actionError || sheet || finishConfirmOpen || transferModalOpen ? (
    <>
      {actionError ? <p className="df-alert" role="alert">{actionError}</p> : null}
      {sheet}
      {ownerModals}
    </>
  ) : null

  return (
    <>
      <DongfengTable
        model={tableModel}
        phoneRef={phoneRef}
        discardSlotRef={riverSlotRef}
        dealing={dealing}
        flyer={flyer}
        holdLastDiscard={holdLastDiscard}
        onFlyerEnd={() => {
          setFlyer(null)
          setHoldLastDiscard(false)
        }}
        banner={{
          roomLabel: `房号 ${currentState.joinCode || currentState.roomCode}`,
          ruleLabel: currentState.ruleSet === 'hongzhong' ? '红中百变' : undefined,
          roundLabel: `${currentState.roundIndex}/${currentState.totalRounds}局`,
          phaseText: currentState.phaseText,
          remainingLabel: `剩余牌 ${currentState.remainingTiles}`,
          networkStatus: currentState.networkStatus,
          countdownLabel: isPlayerActingTurn ? `倒计时 ${visibleCountdown.toString().padStart(2, '0')}` : undefined,
          eventText: currentState.currentEvent,
        }}
        wildcardTile={wildcardTile}
        actions={sheet ? [] : reactionActions.map((action) => ({ label: action.label, tone: actionTone(action.type) }))}
        onAction={(index) => {
          const action = reactionActions[index]
          if (action) {
            handleAction(action)
          }
        }}
        onSelfTile={(source, index, element) => {
          clickedTileRef.current = element
          const clickedIndex = source === 'draw' ? displayHandTiles.length - 1 : index
          const discardAction = discardActions.find((action) => action.index === clickedIndex)?.action
          if (discardAction) {
            handleAction(discardAction, discardAction.tile)
          }
        }}
        selfName={currentState.selfPlayer.nickname}
        waits={currentState.waits}
        discardWaits={currentState.discardWaits}
        chatBubbles={chatBubbles}
        chatMessages={chatMessages}
        onSendChat={handleSendChat}
        onSendVoice={canUseVoiceChat && !example && !sheet ? handleSendVoice : undefined}
        activeEffect={activeEffect}
        selfSeat={currentState.selfPlayer.seatIndex}
        effectSkippable={holdingSettlement && Boolean(currentState.roundResult)}
        onSkipEffect={handleSkipEffect}
        trusteeEnabled={Boolean(currentState.selfPlayer.trustee)}
        onToggleTrustee={showLiveContinue && !sheet ? handleToggleTrustee : undefined}
        onFinishSoloMatch={Boolean(roomRef.current?.solo) && showLiveContinue && !sheet ? openFinishConfirm : undefined}
        activeProps={activeProps}
        onSendProp={!example ? handleSendProp : undefined}
        propCooldown={propCooldown}
        achievementToasts={achievementToasts}
        extras={liveExtras}
        overlay={
          roomExpired || sessionSuperseded || socketDisconnected ? (
            <ReconnectOverlay
              open
              expired={roomExpired}
              superseded={sessionSuperseded}
              failedAttempts={reconnectAttempts}
              onRetry={roomExpired || sessionSuperseded ? undefined : () => socketControllerRef.current?.reconnectNow()}
              onBackHome={handleBackHome}
            />
          ) : null
        }
      />
    </>
  )
}
