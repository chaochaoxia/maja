import { MahjongTile } from './MahjongTile'

type Props = {
  tiles: string[]
  latestDraw?: string
  actionableTiles?: string[]
  onTileSelect?: (tile: string) => void
}

export function HandTileRow({ tiles, latestDraw, actionableTiles = [], onTileSelect }: Props) {
  return (
    <div className="hand-row">
      {tiles.map((tile, index) => {
        const isLatestDraw = latestDraw !== undefined && index === tiles.length - 1
        const actionable = actionableTiles.includes(tile)
        return (
          <button
            key={`${tile}-${index}`}
            type="button"
            className={`tile-chip${isLatestDraw ? ' latest-draw' : ''}`}
            disabled={!actionable}
            onClick={() => onTileSelect?.(tile)}
          >
            <MahjongTile tile={tile} />
          </button>
        )
      })}
    </div>
  )
}
