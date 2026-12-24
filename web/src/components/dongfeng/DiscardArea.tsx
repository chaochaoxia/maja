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
  highlightTile?: string | null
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
  highlightTile = null,
}: Props) {
  const sideways = flow === 'turn-left' || flow === 'turn-right'
  const slotAllowance = slotRef ? 1 : 0
  const effectiveCols = sideways ? Math.max(columns, Math.ceil((tiles.length + slotAllowance) / Math.max(1, rows))) : columns
  const effectiveRows = sideways ? rows : Math.max(rows, Math.ceil((tiles.length + slotAllowance) / Math.max(1, columns)))
  const count = effectiveCols * effectiveRows
  const tileWidth = sideways ? 'var(--df-dh)' : 'var(--df-dw)'
  const tileHeight = sideways ? 'var(--df-dw)' : 'var(--df-dh)'

  const placeFor = (index: number) => {
    if (flow === 'up-left') {
      return {
        gridColumn: effectiveCols - (index % effectiveCols),
        gridRow: effectiveRows - Math.floor(index / effectiveCols),
      }
    }
    if (flow === 'turn-left' || flow === 'turn-right') {
      const along = index % effectiveRows
      const depth = Math.floor(index / effectiveRows)
      return {
        gridColumn: flow === 'turn-left' ? effectiveCols - depth : depth + 1,
        gridRow: flow === 'turn-right' ? effectiveRows - along : along + 1,
      }
    }
    return undefined
  }

  const lastIndex = holdLast ? tiles.length - 2 : tiles.length - 1

  return (
    <div
      className={className}
      style={{
        gridTemplateColumns: `repeat(${effectiveCols}, ${tileWidth})`,
        gridTemplateRows: `repeat(${effectiveRows}, ${tileHeight})`,
      }}
    >
      {Array.from({ length: count }, (_, index) => {
        const tile = holdLast && index === tiles.length - 1 ? undefined : tiles[index]
        const place = placeFor(index)
        if (tile) {
          const isLatest = highlightLast && index === lastIndex
          const isMatched = Boolean(highlightTile && tile === highlightTile)
          return (
            <span
              key={`${className}-${tile}-${index}`}
              className={[
                'df-discard-tile',
                isLatest ? 'is-latest-discard' : '',
                isMatched ? 'is-match-highlight' : '',
              ]
                .filter(Boolean)
                .join(' ')}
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
