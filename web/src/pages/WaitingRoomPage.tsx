import { useLocation, useParams } from 'react-router-dom'
import { SeatCard } from '../components/SeatCard'
import type { Room } from '../types/protocol'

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
    { index: 2, playerId: 'p3', nickname: '阿强', online: true },
    { index: 3, online: false },
  ],
}

export function WaitingRoomPage() {
  const { roomCode = mockRoom.roomCode } = useParams()
  const location = useLocation()
  const state = location.state as { totalRounds?: number; nickname?: string } | null

  const room: Room = {
    ...mockRoom,
    roomCode,
    totalRounds: state?.totalRounds ?? mockRoom.totalRounds,
    seats: state?.nickname
      ? [{ ...mockRoom.seats[0], nickname: state.nickname }, ...mockRoom.seats.slice(1)]
      : mockRoom.seats,
  }

  const occupiedSeats = room.seats.filter((seat) => seat.playerId).length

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
          </div>
        </header>

        <div className="seat-layout">
          {room.seats.map((seat) => (
            <SeatCard key={seat.index} seat={seat} />
          ))}
        </div>

        <div className="waiting-footer">
          <p>房主：{room.seats[0].nickname}</p>
          <button type="button" className="primary-button" disabled>
            开始对局
          </button>
        </div>
      </section>
    </main>
  )
}
