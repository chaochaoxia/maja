import { tileImage } from './dongfeng/tiles'

type Props = {
  tile: string
  compact?: boolean
}

export function MahjongTile({ tile, compact = false }: Props) {
  const asset = tileImage(tile)

  if (!asset) {
    return (
      <span className={`mahjong-tile ${compact ? 'compact' : ''}`} aria-label={tile}>
        <span className="mahjong-tile-fallback">{tile}</span>
      </span>
    )
  }

  return (
    <span className={`mahjong-tile ${compact ? 'compact' : ''}`} aria-label={tile}>
      <img className="mahjong-tile-image" src={asset} alt={tile} draggable={false} />
    </span>
  )
}
