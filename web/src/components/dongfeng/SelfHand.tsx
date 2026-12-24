import { useEffect, useState } from 'react'
import { playTileSelect } from '../../lib/sound'
import type { HandCard } from './types'
import { Face } from './tiles'

type Props = {
  melds: string[][]
  hand: HandCard[]
  draw: HandCard | null
  dealing?: boolean
  acting?: boolean
  wildcardTile?: string
  tenpaiTiles?: Set<string>
  highlightTile?: string | null
  onRaiseTile?: (tile: string | null) => void
  onTile?: (source: 'hand' | 'draw', index: number, element: HTMLElement) => void
}

export function SelfHand({
  melds,
  hand,
  draw,
  dealing = false,
  acting = false,
  wildcardTile,
  tenpaiTiles,
  highlightTile,
  onRaiseTile,
  onTile,
}: Props) {
  const [raisedId, setRaisedId] = useState<string | null>(null)

  useEffect(() => {
    if (!acting) {
      setRaisedId(null)
      onRaiseTile?.(null)
    }
  }, [acting, onRaiseTile])

  const isWildcard = (tile: string) => Boolean(wildcardTile && tile === wildcardTile)

  const press = (source: 'hand' | 'draw', index: number, id: string, tile: string, element: HTMLElement) => {
    if (raisedId === id) {
      onRaiseTile?.(null)
      onTile?.(source, index, element)
      return
    }
    setRaisedId(id)
    onRaiseTile?.(tile)
    playTileSelect()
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
                  <span
                    key={`${tile}-${index}`}
                    className={highlightTile && tile === highlightTile ? 'df-meld-tile is-match-highlight' : 'df-meld-tile'}
                  >
                    <Face tile={tile} variant="flat" />
                  </span>
                ))}
              </div>
            ))}
          </div>
        ) : null}

        <div className="df-hand">
          {hand.map((card, index) => {
            const wild = isWildcard(card.tile)
            const canTenpai = acting && Boolean(tenpaiTiles?.has(card.tile))
            return (
              <button
                key={card.id}
                type="button"
                className={[
                  'df-tile',
                  raisedId === card.id ? 'is-raised' : '',
                  wild ? 'is-wildcard' : '',
                  canTenpai ? 'is-tenpai-discard' : '',
                ]
                  .filter(Boolean)
                  .join(' ')}
                aria-label={card.tile}
                title={wild ? '红中为百变牌，打出需二次确认' : undefined}
                onClick={(event) => press('hand', index, card.id, card.tile, event.currentTarget)}
              >
                <Face tile={card.tile} variant="stand" />
                {wild ? (
                  <span className="df-wild-badge" aria-hidden="true">
                    赖
                  </span>
                ) : null}
                {canTenpai ? (
                  <span className="df-tenpai-pip" aria-hidden="true">
                    听
                  </span>
                ) : null}
                {card.lack ? <span className="df-lack">条</span> : null}
                {acting && raisedId === card.id ? (
                  <span className="df-tile-confirm" aria-hidden="true">
                    打出
                  </span>
                ) : null}
              </button>
            )
          })}
          {draw ? (
            (() => {
              const wild = isWildcard(draw.tile)
              const canTenpai = acting && Boolean(tenpaiTiles?.has(draw.tile))
              return (
                <button
                  type="button"
                  className={[
                    'df-tile',
                    'df-draw',
                    'latest-draw',
                    dealing ? 'is-dealing' : '',
                    raisedId === draw.id ? 'is-raised' : '',
                    wild ? 'is-wildcard' : '',
                    canTenpai ? 'is-tenpai-discard' : '',
                  ]
                    .filter(Boolean)
                    .join(' ')}
                  aria-label={draw.tile}
                  title={wild ? '红中为百变牌，打出需二次确认' : undefined}
                  onClick={(event) => press('draw', 0, draw.id, draw.tile, event.currentTarget)}
                >
                  <Face tile={draw.tile} variant="stand" />
                  {wild ? (
                    <span className="df-wild-badge" aria-hidden="true">
                      赖
                    </span>
                  ) : null}
                  {canTenpai ? (
                    <span className="df-tenpai-pip" aria-hidden="true">
                      听
                    </span>
                  ) : null}
                  {acting && raisedId === draw.id ? (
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
