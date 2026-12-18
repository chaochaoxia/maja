import { useEffect, useState } from 'react'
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
  const [raisedId, setRaisedId] = useState<string | null>(null)

  useEffect(() => {
    if (!acting) {
      setRaisedId(null)
    }
  }, [acting])

  const press = (source: 'hand' | 'draw', index: number, id: string, element: HTMLElement) => {
    if (raisedId === id) {
      onTile?.(source, index, element)
      return
    }
    setRaisedId(id)
  }

  return (
    <div className={acting ? 'df-rack is-acting' : 'df-rack'}>
      {acting ? <p className="df-turn-tip">轮到你出牌</p> : null}

      <div className="df-rack-rail">
        {melds.length > 0 ? (
          <div className="df-melds">
            {melds.map((group, groupIndex) => (
              <div key={`${group.join('-')}-${groupIndex}`} className="df-meld">
                {group.map((tile, index) => (
                  <Face key={`${tile}-${index}`} tile={tile} variant="flat" />
                ))}
              </div>
            ))}
          </div>
        ) : null}

        <div className="df-hand">
          {hand.map((card, index) => (
            <button
              key={card.id}
              type="button"
              className={raisedId === card.id ? 'df-tile is-raised' : 'df-tile'}
              aria-label={card.tile}
              onClick={(event) => press('hand', index, card.id, event.currentTarget)}
            >
              <Face tile={card.tile} variant="stand" />
              {card.lack ? <span className="df-lack">条</span> : null}
              {acting && raisedId === card.id ? <span className="df-tile-confirm" aria-hidden="true">打出</span> : null}
            </button>
          ))}
          {draw ? (
            <button
              type="button"
              className={[
                'df-tile',
                'df-draw',
                'latest-draw',
                dealing ? 'is-dealing' : '',
                raisedId === draw.id ? 'is-raised' : '',
              ]
                .filter(Boolean)
                .join(' ')}
              aria-label={draw.tile}
              onClick={(event) => press('draw', 0, draw.id, event.currentTarget)}
            >
              <Face tile={draw.tile} variant="stand" />
              {acting && raisedId === draw.id ? <span className="df-tile-confirm" aria-hidden="true">打出</span> : null}
            </button>
          ) : null}
        </div>
      </div>
    </div>
  )
}
