import { MahjongTile } from './MahjongTile'
import type { PlayerSummary } from '../types/protocol'

type Props = {
  player: PlayerSummary
  position: 'top' | 'left' | 'right' | 'self'
}

function normalizeMelds(melds: string[][] | string[]): string[][] {
  if (melds.length === 0) {
    return []
  }
  if (Array.isArray(melds[0])) {
    return melds as string[][]
  }
  return (melds as string[]).map((meld) => [meld])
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
        {normalizeMelds(player.melds).length > 0 ? (
          <div className="meld-groups">
            {normalizeMelds(player.melds).map((meld, meldIndex) => (
              <div key={`${player.seatIndex}-${meldIndex}`} className="meld-group">
                {meld.map((tile, tileIndex) => (
                  <MahjongTile key={`${tile}-${tileIndex}`} tile={tile} compact />
                ))}
              </div>
            ))}
          </div>
        ) : (
          <span>未碰杠</span>
        )}
      </div>
    </section>
  )
}
