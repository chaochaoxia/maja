import { useEffect, useState } from 'react'
import type { HandCard } from './types'
import { Face } from './tiles'

type Props = {
  melds: string[][]
  hand: HandCard[]
  draw: HandCard | null
  dealing?: boolean
  acting?: boolean
  wildcardTile?: string
  onTile?: (source: 'hand' | 'draw', index: number, element: HTMLElement) => void
}

export function SelfHand({ melds, hand, draw, dealing = false, acting = false, wildcardTile, onTile }: Props) {
  const [raisedId, setRaisedId] = useState<string | null>(null)

  useEffect(() => {
    if (!acting) {
      setRaisedId(null)
    }
  }, [acting])

  const isLockedWildcard = (tile: string) => Boolean(wildcardTile && tile === wildcardTile)

  const press = (source: 'hand' | 'draw', index: number, id: string, tile: string, element: HTMLElement) => {
    if (isLockedWildcard(tile)) {
      return
    }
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
          {hand.map((card, index) => {
            const wild = isLockedWildcard(card.tile)
            return (
              <button
                key={card.id}
                type="button"
                className={[
                  'df-tile',
                  raisedId === card.id ? 'is-raised' : '',
                  wild ? 'is-wildcard is-locked' : '',
                ]
                  .filter(Boolean)
                  .join(' ')}
                aria-label={card.tile}
                aria-disabled={wild || undefined}
                title={wild ? '红中为百变牌，不可打出' : undefined}
                onClick={(event) => press('hand', index, card.id, card.tile, event.currentTarget)}
              >
                <Face tile={card.tile} variant="stand" />
                {wild ? (
                  <span className="df-wild-badge" aria-hidden="true">
                    赖
                  </span>
                ) : null}
                {card.lack ? <span className="df-lack">条</span> : null}
                {acting && !wild && raisedId === card.id ? (
                  <span className="df-tile-confirm" aria-hidden="true">
                    打出
                  </span>
                ) : null}
              </button>
            )
          })}
          {draw ? (
            (() => {
              const wild = isLockedWildcard(draw.tile)
              return (
                <button
                  type="button"
                  className={[
                    'df-tile',
                    'df-draw',
                    'latest-draw',
                    dealing ? 'is-dealing' : '',
                    raisedId === draw.id ? 'is-raised' : '',
                    wild ? 'is-wildcard is-locked' : '',
                  ]
                    .filter(Boolean)
                    .join(' ')}
                  aria-label={draw.tile}
                  aria-disabled={wild || undefined}
                  title={wild ? '红中为百变牌，不可打出' : undefined}
                  onClick={(event) => press('draw', 0, draw.id, draw.tile, event.currentTarget)}
                >
                  <Face tile={draw.tile} variant="stand" />
                  {wild ? (
                    <span className="df-wild-badge" aria-hidden="true">
                      赖
                    </span>
                  ) : null}
                  {acting && !wild && raisedId === draw.id ? (
                    <span className="df-tile-confirm" aria-hidden="true">
                      打出
                    </span>
                  ) : null}
                </button>
              )
            })()
          ) : null}
        </div>
      </div>
    </div>
  )
}
