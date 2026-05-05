import type { Seat } from '../types/protocol'

type Props = {
  seat: Seat
}

export function SeatCard({ seat }: Props) {
  return (
    <article className={`seat-card${seat.playerId ? ' occupied' : ''}${seat.owner ? ' owner' : ''}`}>
      <span className="seat-index">座位 {seat.index + 1}</span>
      <strong>{seat.nickname ?? '空座位'}</strong>
      <span>{seat.online ? '在线' : seat.playerId ? '离线' : '待加入'}</span>
      {seat.owner ? <em>房主</em> : null}
    </article>
  )
}
