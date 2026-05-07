import { useEffect, useMemo, useState } from 'react'
import { useLocation, useNavigate, useParams } from 'react-router-dom'
import { readSession } from '../app/session-context'
import { SeatCard } from '../components/SeatCard'
import { getRoom } from '../lib/api'
import { connectRoomSocket } from '../lib/ws'
import type { Room } from '../types/protocol'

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
    if (!session || session.roomCode !== roomCode) {
      return
    }

    const socket = connectRoomSocket(roomCode, session.playerToken)
    socket.onmessage = (event) => {
      const payload = JSON.parse(event.data) as WaitingRoomEvent
      if (payload.type === 'room.snapshot') {
        setRoom(payload.data)
        return
      }
      if (payload.type === 'room.match_started') {
        setRoom(payload.data)
        navigate(`/room/${roomCode}/table`)
      }
    }
    socket.onerror = () => {
      setError((current) => current || '房间连接已断开')
    }

    return () => {
      socket.close()
    }
  }, [navigate, roomCode, session])

  const occupiedSeats = room.seats.filter((seat) => seat.playerId).length
  const ownerSeat = room.seats.find((seat) => seat.owner)
  const currentSeat = useMemo(
    () => room.seats.find((seat) => seat.playerId === session?.playerId),
    [room.seats, session?.playerId],
  )
  const canStart = Boolean(currentSeat?.owner) && occupiedSeats >= 2

  return (
    <main className="shell-page waiting-page">
      <section className="panel waiting-panel">
        <header className="waiting-header">
          <div>
            <p className="eyebrow">房间等待</p>
            <h1>房号 {room.roomCode}</h1>
          </div>
          <div className="waiting-meta">
            <span>总局数 {room.totalRounds} 局</span>
            <span>已入座 {occupiedSeats}/4</span>
            <span>2-4 人可开局</span>
          </div>
        </header>

        <div className="seat-layout">
          {room.seats.map((seat) => (
            <SeatCard key={seat.index} seat={seat} />
          ))}
        </div>

        <div className="waiting-footer">
          <p>房主：{ownerSeat?.nickname ?? '未定'}</p>
          <button type="button" className="primary-button" disabled={!canStart}>
            开始对局
          </button>
        </div>
        {error ? <p role="alert">{error}</p> : null}
      </section>
    </main>
  )
}
