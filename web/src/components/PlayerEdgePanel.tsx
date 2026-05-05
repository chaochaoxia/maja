import type { PlayerSummary } from '../types/protocol'

type Props = {
  player: PlayerSummary
  position: 'top' | 'left' | 'right' | 'self'
}

export function PlayerEdgePanel({ player, position }: Props) {
  return (
    <section className={`player-edge player-edge-${position}${player.isCurrentTurn ? ' active' : ''}`}>
      <div>
        <p className="player-name">{player.nickname}</p>
        <p className="player-score">{player.score >= 0 ? `+${player.score}` : player.score}</p>
      </div>
      <div className="player-meta">
        <span>{player.online ? '在线' : '离线'}</span>
        <span>{player.melds.length > 0 ? player.melds.join(' ') : '未碰杠'}</span>
      </div>
    </section>
  )
}
