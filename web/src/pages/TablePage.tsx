import { useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { clearSession, readSession } from '../app/session-context'
import { ActionBar } from '../components/ActionBar'
import { CenterDesk } from '../components/CenterDesk'
import { HandTileRow } from '../components/HandTileRow'
import { MatchSummaryPage } from '../components/MatchSummaryPage'
import { PlayerEdgePanel } from '../components/PlayerEdgePanel'
import { ReconnectOverlay } from '../components/ReconnectOverlay'
import { RoundResultModal } from '../components/RoundResultModal'
import { startNextRound } from '../lib/api'
import { connectRoomSocket } from '../lib/ws'
import type { TableAction, TableEvent, TableState, TableStatePayload } from '../types/protocol'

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
    { seatIndex: 1, nickname: '林叔', score: 2, online: true, melds: ['碰', '碰'] },
    { seatIndex: 2, nickname: '阿强', score: -1, online: true, melds: ['杠'] },
    { seatIndex: 3, nickname: '阿发', score: 1, online: true, melds: ['碰'], isCurrentTurn: true },
  ],
  selfPlayer: { seatIndex: 0, nickname: '你', score: -2, online: true, melds: ['碰', '杠'] },
  selfMelds: ['碰', '杠'],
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

type OpponentSlot = {
  player: TableState['opponents'][number]
  position: 'top' | 'left' | 'right'
}

function buildOpponentSlots(opponents: TableState['opponents']): OpponentSlot[] {
  if (opponents.length <= 1) {
    return opponents.map((player) => ({ player, position: 'top' }))
  }
  if (opponents.length === 2) {
    return [
      { player: opponents[0], position: 'left' },
      { player: opponents[1], position: 'right' },
    ]
  }
  return [
    { player: opponents[0], position: 'top' },
    { player: opponents[1], position: 'left' },
    { player: opponents[2], position: 'right' },
  ]
}

function withNetworkStatus(payload: TableStatePayload, networkStatus: string, previous?: TableState): TableState {
  return {
    ...payload,
    networkStatus,
    matchSummary: previous?.matchSummary,
  }
}

function toPlayerAction(action: TableAction, tile?: string) {
  return {
    action: action.type,
    tile: tile ?? action.tile,
    reactionWindowId: action.reactionWindowId,
  }
}

export function TablePage({ state }: { state?: TableState }) {
  const { roomCode = state?.roomCode ?? mockTableState.roomCode } = useParams()
  const navigate = useNavigate()
  const session = readSession()
  const socketRef = useRef<WebSocket | null>(null)
  const [tableState, setTableState] = useState<TableState | null>(state ?? null)
  const [socketDisconnected, setSocketDisconnected] = useState(false)
  const [actionError, setActionError] = useState('')
  const [startingNextRound, setStartingNextRound] = useState(false)

  useEffect(() => {
    if (state) {
      setTableState(state)
      return
    }
    if (!session || session.roomCode !== roomCode) {
      setTableState(mockTableState)
      return
    }

    const socket = connectRoomSocket(roomCode, session.playerToken)
    socketRef.current = socket
    socket.onopen = () => {
      setSocketDisconnected(false)
      setActionError('')
      setTableState((current) => (current ? { ...current, networkStatus: '网络正常' } : current))
    }
    socket.onmessage = (event) => {
      const payload = JSON.parse(event.data) as TableEvent
      if (payload.type === 'table.snapshot') {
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
      }
    }
    socket.onerror = () => {
      socketRef.current = null
      setSocketDisconnected(true)
      setTableState((current) => (current ? { ...current, networkStatus: '连接中断' } : current))
    }
    socket.onclose = () => {
      socketRef.current = null
      setSocketDisconnected(true)
      setTableState((current) => (current ? { ...current, networkStatus: '连接中断' } : current))
    }

    return () => {
      socketRef.current = null
      socket.close()
    }
  }, [roomCode, session, state])

  useEffect(() => {
    if (tableState?.matchSummary) {
      navigate(`/room/${roomCode}/table`, { replace: true })
    }
  }, [navigate, roomCode, tableState?.matchSummary])

  const currentState = tableState ?? state ?? mockTableState
  const opponentSlots = buildOpponentSlots(currentState.opponents)
  const discardActions = useMemo(
    () => currentState.selfActions.filter((action) => action.type === 'discard').map((action) => action.tile ?? ''),
    [currentState.selfActions],
  )
  const isOwner = currentState.selfPlayer.seatIndex === 0
  const canStartNextRound = Boolean(currentState.roundResult) && !currentState.matchSummary && isOwner && !startingNextRound

  const handleAction = (action: TableAction, tile?: string) => {
    if (!session || session.roomCode !== roomCode || !socketRef.current || socketDisconnected) {
      return
    }
    setActionError('')
    socketRef.current.send(JSON.stringify({ type: 'player.action', data: toPlayerAction(action, tile) }))
  }

  const handleStartNextRound = async () => {
    if (!session || session.roomCode !== roomCode || !canStartNextRound) {
      return
    }
    setStartingNextRound(true)
    setActionError('')
    try {
      await startNextRound(roomCode, session.playerToken)
    } catch (err) {
      setActionError(err instanceof Error ? err.message : '开始下一局失败')
      setStartingNextRound(false)
    }
  }

  const handleBackHome = () => {
    clearSession()
    navigate('/')
  }

  return (
    <main className="shell-page table-page">
      <section className="table-shell">
        <header className="table-header">
          <span>房号 {currentState.roomCode}</span>
          <span>{currentState.roundIndex}/{currentState.totalRounds}局</span>
          <span>剩余牌 {currentState.remainingTiles}</span>
          <span>{currentState.networkStatus}</span>
        </header>

        <p className="table-phase-text">{currentState.phaseText}</p>

        <div className="table-layout">
          {opponentSlots.map(({ player, position }) => (
            <div key={`${position}-${player.seatIndex}`} className={`${position}-slot`}>
              <PlayerEdgePanel player={player} position={position} />
            </div>
          ))}
          <div className="center-slot">
            <CenterDesk discards={currentState.centerDiscards} currentEvent={currentState.currentEvent} />
          </div>
        </div>

        <section className="self-zone">
          <div className="self-status-row">
            <div>
              <strong>{currentState.selfPlayer.nickname}</strong>
              <span>{currentState.selfPlayer.score > 0 ? ` +${currentState.selfPlayer.score}` : ` ${currentState.selfPlayer.score}`}</span>
            </div>
            <span>倒计时 {currentState.countdown.toString().padStart(2, '0')}</span>
          </div>
          <div className="self-melds">已碰杠：{currentState.selfMelds.map((meld) => `[${meld}]`).join('')}</div>
          <HandTileRow
            tiles={currentState.handTiles}
            latestDraw={currentState.latestDraw}
            actionableTiles={discardActions}
            onTileSelect={(tile) => {
              const discardAction = currentState.selfActions.find((action) => action.type === 'discard' && action.tile === tile)
              if (discardAction) {
                handleAction(discardAction, tile)
              }
            }}
          />
          <ActionBar actions={currentState.selfActions.filter((action) => action.type !== 'discard')} onAction={handleAction} />
          {currentState.roundResult ? (
            <div className="button-row">
              {isOwner ? (
                <button type="button" className="primary-button" disabled={!canStartNextRound} onClick={handleStartNextRound}>
                  {startingNextRound ? '正在开始下一局' : '开始下一局'}
                </button>
              ) : (
                <button type="button" className="secondary-button" disabled>
                  等待房主开始下一局
                </button>
              )}
            </div>
          ) : null}
          {currentState.matchSummary ? (
            <div className="button-row">
              <button type="button" className="primary-button" onClick={handleBackHome}>
                返回首页
              </button>
            </div>
          ) : null}
          {actionError ? <p role="alert">{actionError}</p> : null}
        </section>
      </section>

      <RoundResultModal open={Boolean(currentState.roundResult)} result={currentState.roundResult} />
      <MatchSummaryPage summary={currentState.matchSummary} />
      <ReconnectOverlay open={socketDisconnected} />
    </main>
  )
}
