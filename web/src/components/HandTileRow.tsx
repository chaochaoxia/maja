import { MahjongTile } from './MahjongTile'

type Props = {
  tiles: string[]
  latestDraw?: string
}

export function HandTileRow({ tiles, latestDraw }: Props) {
  return (
    <div className="hand-row">
      {tiles.map((tile, index) => {
        const isLatestDraw = latestDraw !== undefined && index === tiles.length - 1
        return (
          <button key={`${tile}-${index}`} type="button" className={`tile-chip${isLatestDraw ? ' latest-draw' : ''}`}>
            <MahjongTile tile={tile} />
          </button>
        )
      })}
    </div>
  )
}
