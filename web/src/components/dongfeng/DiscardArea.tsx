import { type RefObject } from 'react'
import { Face } from './tiles'

export type DiscardFlow = 'down' | 'up-left' | 'turn-left' | 'turn-right'

type Props = {
  tiles: string[]
  columns: number
  rows: number
  className: string
  slotRef?: RefObject<HTMLDivElement>
  flow?: DiscardFlow
  holdLast?: boolean
  highlightLast?: boolean
}

export function DiscardArea({
  tiles,
  columns,
  rows,
  className,
  slotRef,
  flow = 'down',
  holdLast = false,
  highlightLast = false,
}: Props) {
  const count = columns * rows
  const sideways = flow === 'turn-left' || flow === 'turn-right'
  const tileWidth = sideways ? 'var(--df-dh)' : 'var(--df-dw)'
  const tileHeight = sideways ? 'var(--df-dw)' : 'var(--df-dh)'

  const placeFor = (index: number) => {
    if (flow === 'up-left') {
      return {
        gridColumn: columns - (index % columns),
        gridRow: rows - Math.floor(index / columns),
      }
    }
    if (flow === 'turn-left' || flow === 'turn-right') {
      const along = index % rows
      const depth = Math.floor(index / rows)
      return {
        gridColumn: flow === 'turn-left' ? columns - depth : depth + 1,
        gridRow: flow === 'turn-right' ? rows - along : along + 1,
      }
    }
    return undefined
  }

  const lastIndex = holdLast ? tiles.length - 2 : tiles.length - 1

  return (
    <div
      className={className}
      style={{
        gridTemplateColumns: `repeat(${columns}, ${tileWidth})`,
        gridTemplateRows: `repeat(${rows}, ${tileHeight})`,
      }}
    >
      {Array.from({ length: count }, (_, index) => {
        const tile = holdLast && index === tiles.length - 1 ? undefined : tiles[index]
        const place = placeFor(index)
        if (tile) {
          const isLatest = highlightLast && index === lastIndex
          return (
            <span
              key={`${className}-${tile}-${index}`}
              className={isLatest ? 'df-discard-tile is-latest-discard' : 'df-discard-tile'}
              style={place}
            >
              <Face tile={tile} variant="flat" />
              {isLatest ? <i className="df-discard-beacon" aria-hidden="true" /> : null}
            </span>
          )
        }
        if (slotRef && index === tiles.length) {
          return <div key="slot" className="df-discard-tile df-river-slot" ref={slotRef} style={place} />
        }
        return <span key={`${className}-empty-${index}`} className="df-discard-tile" style={place} />
      })}
    </div>
  )
}
