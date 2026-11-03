import { MahjongTile } from './MahjongTile'

type Props = {
  tiles: string[]
  latestDraw?: string
  highlightLatestDraw?: boolean
  actionableTiles?: Array<{ tile: string; index: number }>
  onTileSelect?: (tile: string, index: number) => void
}

export function HandTileRow({ tiles, latestDraw, highlightLatestDraw = false, actionableTiles = [], onTileSelect }: Props) {
  return (
    <div className="hand-row">
      {tiles.map((tile, index) => {
        const isLatestDraw = highlightLatestDraw && latestDraw !== undefined && index === tiles.length - 1
        const actionable = actionableTiles.some((candidate) => candidate.tile === tile && candidate.index === index)
        return (
          <button
            key={`${tile}-${index}`}
            type="button"
            className={`tile-chip${isLatestDraw ? ' latest-draw' : ''}`}
            disabled={!actionable}
            onClick={() => onTileSelect?.(tile, index)}
          >
            <MahjongTile tile={tile} />
          </button>
        )
      })}
    </div>
  )
}
