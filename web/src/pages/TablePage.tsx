import { useEffect, useMemo, useRef, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { readAuthUser, readGuestIdentity } from '../app/auth-context'
import { clearSession, readSession } from '../app/session-context'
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
import { connectRoomSocket } from '../lib/ws'
import type { ActionType, TableAction, TableChatMessage, TableEvent, TableState, TableStatePayload } from '../types/protocol'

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
  const selfSeatRef = useRef(state?.selfPlayer.seatIndex ?? 0)
  const mountedRef = useRef(true)
  const [tableState, setTableState] = useState<TableState | null>(state ?? null)
  const [chatMessages, setChatMessages] = useState<TableChatMessage[]>([])
  const [chatBubbles, setChatBubbles] = useState<ChatBubbleMap>({})
  const [flyer, setFlyer] = useState<TileFlyer | null>(null)
  const [dealing, setDealing] = useState(false)
  const [holdLastDiscard, setHoldLastDiscard] = useState(false)
  const [socketDisconnected, setSocketDisconnected] = useState(false)
  const [roomExpired, setRoomExpired] = useState(false)
  const [reconnectAttempts, setReconnectAttempts] = useState(0)
  const [actionError, setActionError] = useState('')
  const [startingNextRound, setStartingNextRound] = useState(false)
  const [visibleCountdown, setVisibleCountdown] = useState(() => resolveCountdown(state ?? null))

  useEffect(() => {
    mountedRef.current = true
    return () => {
      mountedRef.current = false
      if (motionTimerRef.current !== null) {
        window.clearTimeout(motionTimerRef.current)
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
    const distance = (msg.seatIndex - selfSeatRef.current + 4) % 4
    const direction: SeatDirection = distance === 0 ? 'self' : distance === 1 ? 'right' : distance === 2 ? 'top' : 'left'
    setChatBubbles((prev) => ({
      ...prev,
      [direction]: { id: msg.id, text: msg.text, nickname: msg.nickname },
    }))
    const existingTimer = bubbleTimersRef.current[direction]
    if (existingTimer !== undefined) {
      window.clearTimeout(existingTimer)
    }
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
    }, 4500)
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
        if (payload.type === 'table.snapshot') {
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
          setTableState((current) => withNetworkStatus(payload.data, '网络正常', current ?? undefined))
          return
        }
        if (payload.type === 'match.summary') {
          setStartingNextRound(false)
          setTableState((current) => {
            if (!current) {
              return null
            }
            return {
              ...current,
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
        if (payload.type === 'room.dismissed') {
          controller.stop()
          navigate(readAuthUser() || readGuestIdentity() ? '/lobby' : '/')
        }
      },
      onDisconnect: () => {
        setSocketDisconnected(true)
        setReconnectAttempts((count) => count + 1)
        setTableState((current) => (current ? { ...current, networkStatus: '正在重连' } : current))
        if (typeof api.probeRoomStatus === 'function') {
          void api.probeRoomStatus(roomCode, session?.playerId).then((status) => {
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
    socketControllerRef.current?.stop()
    clearSession()
    navigate(readAuthUser() || readGuestIdentity() ? '/lobby' : '/')
  }

  const nextRoundButton = isOwner ? (
    <button type="button" className="primary-button" disabled={!canStartNextRound} onClick={handleStartNextRound}>
      {startingNextRound ? '正在开始下一局' : '开始下一局'}
    </button>
  ) : (
    <button type="button" className="secondary-button" disabled>
      等待房主开始下一局
    </button>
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
  const sheet = currentState.matchSummary ? (
    <div className="df-sheet">
      {exampleNav}
      <MatchSummaryPage
        summary={currentState.matchSummary}
        footer={
          <button type="button" className="primary-button" onClick={handleBackHome}>
            返回首页
          </button>
        }
      />
    </div>
  ) : currentState.roundResult ? (
    <div className="df-sheet">
      {exampleNav}
      <RoundResultModal open result={currentState.roundResult} footer={nextRoundButton} />
    </div>
  ) : null
  const liveExtras = actionError || sheet ? (
    <>
      {actionError ? <p className="df-alert" role="alert">{actionError}</p> : null}
      {sheet}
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
        extras={liveExtras}
        overlay={
          roomExpired || socketDisconnected ? (
            <ReconnectOverlay
              open
              expired={roomExpired}
              failedAttempts={reconnectAttempts}
              onRetry={roomExpired ? undefined : () => socketControllerRef.current?.reconnectNow()}
              onBackHome={handleBackHome}
            />
          ) : null
        }
      />
    </>
  )
}
