import { useEffect, useMemo, useState } from 'react'
import { useLocation, useNavigate, useParams } from 'react-router-dom'
import { clearSession, readSession } from '../app/session-context'
import { SeatCard } from '../components/SeatCard'
import { dismissRoom, getRoom, leaveRoom, startMatch } from '../lib/api'
import { connectRoomSocket } from '../lib/ws'
import type { Room } from '../types/protocol'
import '../styles/dongfeng.css'

type WaitingRoomEvent = {
  type: string
  data: Room
}

const mockRoom: Room = {
  id: 'room-1',
  roomCode: '824613',
  ownerPlayerId: 'p1',
  totalRounds: 8,
  currentRound: 0,
  status: 'waiting',
  seats: [
    { index: 0, playerId: 'p1', nickname: '玩家一', online: true, owner: true },
    { index: 1, playerId: 'p2', nickname: '林叔', online: true },
    { index: 2, online: false },
    { index: 3, online: false },
  ],
}

export function WaitingRoomPage() {
  const { roomCode = mockRoom.roomCode } = useParams()
  const location = useLocation()
  const navigate = useNavigate()
  const session = readSession()
  const sessionRoomCode = session?.roomCode
  const sessionPlayerId = session?.playerId
  const sessionPlayerToken = session?.playerToken
  const state = location.state as { createdRoom?: boolean; totalRounds?: number; nickname?: string } | null
  const [room, setRoom] = useState<Room>(() => ({
    ...mockRoom,
    roomCode,
    totalRounds: state?.totalRounds ?? mockRoom.totalRounds,
    seats: state?.nickname
      ? [{ ...mockRoom.seats[0], nickname: state.nickname }, ...mockRoom.seats.slice(1)]
      : mockRoom.seats,
  }))
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    let disposed = false

    getRoom(roomCode)
      .then((nextRoom) => {
        if (!disposed) {
          setRoom(nextRoom)
        }
      })
      .catch((err) => {
        if (!disposed) {
          setError(err instanceof Error ? err.message : '加载房间失败')
        }
      })

    return () => {
      disposed = true
    }
  }, [roomCode])

  useEffect(() => {
    if (!sessionPlayerToken || sessionRoomCode !== roomCode) {
      return
    }

    let disposed = false
    let socket: WebSocket | null = null
    const connectTimer = window.setTimeout(() => {
      if (disposed) {
        return
      }
      socket = connectRoomSocket(roomCode, sessionPlayerToken)
      socket.onmessage = (event) => {
        const payload = JSON.parse(event.data) as WaitingRoomEvent
        if (payload.type === 'room.snapshot') {
          setRoom(payload.data)
          return
        }
        if (payload.type === 'room.match_started') {
          setRoom(payload.data)
          navigate(`/room/${roomCode}/table`)
          return
        }
        if (payload.type === 'room.dismissed') {
          navigate('/')
        }
      }
      socket.onerror = () => {
        if (disposed) {
          return
        }
        setError((current) => current || '房间连接已断开')
      }
    }, 0)

    return () => {
      disposed = true
      window.clearTimeout(connectTimer)
      socket?.close()
    }
  }, [navigate, roomCode, sessionPlayerToken, sessionRoomCode])

  const occupiedSeats = room.seats.filter((seat) => seat.playerId).length
  const ownerSeat = room.seats.find((seat) => seat.owner)
  const currentSeat = useMemo(
    () => room.seats.find((seat) => seat.playerId === session?.playerId),
    [room.seats, sessionPlayerId],
  )
  const canStart = Boolean(currentSeat?.owner) && occupiedSeats >= 2 && !submitting
  const canDismiss = Boolean(currentSeat?.owner) && !submitting
  const canLeave = Boolean(currentSeat?.playerId) && !submitting

  const handleStart = async () => {
    if (!session || session.roomCode !== roomCode || !canStart) {
      return
    }
    setSubmitting(true)
    setError('')
    try {
      const nextRoom = await startMatch(roomCode, session.playerToken)
      setRoom(nextRoom)
    } catch (err) {
      setError(err instanceof Error ? err.message : '开始对局失败')
    } finally {
      setSubmitting(false)
    }
  }

  const handleLeave = async () => {
    if (!session || session.roomCode !== roomCode || !canLeave) {
      return
    }
    setSubmitting(true)
    setError('')
    try {
      await leaveRoom(roomCode, session.playerToken)
      clearSession()
      navigate('/')
    } catch (err) {
      setError(err instanceof Error ? err.message : '离开房间失败')
    } finally {
      setSubmitting(false)
    }
  }

  const handleDismiss = async () => {
    if (!session || session.roomCode !== roomCode || !canDismiss) {
      return
    }
    setSubmitting(true)
    setError('')
    try {
      await dismissRoom(roomCode, session.playerToken)
      clearSession()
      navigate('/')
    } catch (err) {
      setError(err instanceof Error ? err.message : '解散房间失败')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <main className="df-stage">
      <div className="df-phone">
        <header className="df-top">
          <span className="df-menu" aria-hidden="true" />
          <span>东风厅</span>
        </header>
        <section className="df-felt df-wait" aria-label="房间等待">
          <div className="df-home-card df-wait-card">
            <div className="df-home-brand">
              <span>房间等待</span>
              <h1>房号 {room.joinCode || room.roomCode}</h1>
              <p className="df-wait-meta">
                <span>总局数 {room.totalRounds} 局</span>
                <span>已入座 {occupiedSeats}/4</span>
                <span>2-4 人可开局</span>
              </p>
            </div>

            <div className="df-seat-grid">
              {room.seats.map((seat) => (
                <SeatCard key={seat.index} seat={seat} />
              ))}
            </div>

            <p className="df-wait-owner">房主：{ownerSeat?.nickname ?? '未定'}</p>
            {error ? (
              <p className="df-alert" role="alert">
                {error}
              </p>
            ) : null}
            <div className="df-home-actions">
              <button type="button" className="df-home-join" disabled={!canStart} onClick={handleStart}>
                开始对局
              </button>
              <button type="button" className="df-home-create" disabled={!canLeave} onClick={handleLeave}>
                离开房间
              </button>
              {currentSeat?.owner ? (
                <button type="button" className="df-home-create" disabled={!canDismiss} onClick={handleDismiss}>
                  解散房间
                </button>
              ) : null}
            </div>
          </div>
        </section>
        <footer className="df-dock">
          <span className="df-avatar df-avatar-self" role="img" aria-label={currentSeat?.nickname ?? '未入座'} />
          <span className="df-home-wait">{currentSeat?.nickname ?? '候场'}</span>
        </footer>
      </div>
    </main>
  )
}
