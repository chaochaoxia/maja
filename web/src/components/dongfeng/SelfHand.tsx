import type { HandCard } from './types'
import { Face } from './tiles'

type Props = {
  melds: string[][]
  hand: HandCard[]
  draw: HandCard | null
  dealing?: boolean
  acting?: boolean
  onTile?: (source: 'hand' | 'draw', index: number, element: HTMLElement) => void
}

export function SelfHand({ melds, hand, draw, dealing = false, acting = false, onTile }: Props) {
  return (
    <div className={acting ? 'df-rack is-acting' : 'df-rack'}>
      {acting ? <p className="df-turn-tip">轮到你出牌</p> : null}
      <div className="df-melds">
        {melds.map((group) => (
          <div key={group.join('-')} className="df-meld">
            {group.map((tile, index) => (
              <Face key={`${tile}-${index}`} tile={tile} />
            ))}
          </div>
        ))}
      </div>
      <div className="df-hand">
        {hand.map((card, index) => (
          <button key={card.id} type="button" className="df-tile" aria-label={card.tile} onClick={(event) => onTile?.('hand', index, event.currentTarget)}>
            <Face tile={card.tile} />
            {card.lack ? <span className="df-lack">条</span> : null}
          </button>
        ))}
        {draw ? (
          <button
            type="button"
            className={dealing ? 'df-tile df-draw latest-draw is-dealing' : 'df-tile df-draw latest-draw'}
            aria-label={draw.tile}
            onClick={(event) => onTile?.('draw', 0, event.currentTarget)}
          >
            <Face tile={draw.tile} />
          </button>
        ) : null}
      </div>
    </div>
  )
}
