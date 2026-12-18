export const TILE_SRC: Record<string, string> = {
  '1万': '/mahjong-default/1m.png',
  '2万': '/mahjong-default/2m.png',
  '3万': '/mahjong-default/3m.png',
  '4万': '/mahjong-default/4m.png',
  '5万': '/mahjong-default/5m.png',
  '6万': '/mahjong-default/6m.png',
  '7万': '/mahjong-default/7m.png',
  '8万': '/mahjong-default/8m.png',
  '9万': '/mahjong-default/9m.png',
  '1筒': '/mahjong-default/1p.png',
  '2筒': '/mahjong-default/2p.png',
  '3筒': '/mahjong-default/3p.png',
  '4筒': '/mahjong-default/4p.png',
  '5筒': '/mahjong-default/5p.png',
  '6筒': '/mahjong-default/6p.png',
  '7筒': '/mahjong-default/7p.png',
  '8筒': '/mahjong-default/8p.png',
  '9筒': '/mahjong-default/9p.png',
  '1条': '/mahjong-default/1s.png',
  '2条': '/mahjong-default/2s.png',
  '3条': '/mahjong-default/3s.png',
  '4条': '/mahjong-default/4s.png',
  '5条': '/mahjong-default/5s.png',
  '6条': '/mahjong-default/6s.png',
  '7条': '/mahjong-default/7s.png',
  '8条': '/mahjong-default/8s.png',
  '9条': '/mahjong-default/9s.png',
  东: '/mahjong-default/1z.png',
  南: '/mahjong-default/2z.png',
  西: '/mahjong-default/3z.png',
  北: '/mahjong-default/4z.png',
  中: '/mahjong-default/7z.png',
  发: '/mahjong-default/6z.png',
  白: '/mahjong-default/5z.png',
}

const WHITE_DRAGON_SVG =
  "data:image/svg+xml;utf8,<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 64 88'><rect x='9' y='9' width='46' height='70' rx='6' fill='none' stroke='%231d4c8f' stroke-width='3.8'/><rect x='15' y='15' width='34' height='58' rx='3' fill='none' stroke='%231d4c8f' stroke-width='1.8' stroke-dasharray='6 3'/></svg>"

export const TILE_GLYPH_SRC: Record<string, string> = {
  '1万': '/mahjong-svg/1m.svg',
  '2万': '/mahjong-svg/2m.svg',
  '3万': '/mahjong-svg/3m.svg',
  '4万': '/mahjong-svg/4m.svg',
  '5万': '/mahjong-svg/5m.svg',
  '6万': '/mahjong-svg/6m.svg',
  '7万': '/mahjong-svg/7m.svg',
  '8万': '/mahjong-svg/8m.svg',
  '9万': '/mahjong-svg/9m.svg',
  '1筒': '/mahjong-svg/1p.svg',
  '2筒': '/mahjong-svg/2p.svg',
  '3筒': '/mahjong-svg/3p.svg',
  '4筒': '/mahjong-svg/4p.svg',
  '5筒': '/mahjong-svg/5p.svg',
  '6筒': '/mahjong-svg/6p.svg',
  '7筒': '/mahjong-svg/7p.svg',
  '8筒': '/mahjong-svg/8p.svg',
  '9筒': '/mahjong-svg/9p.svg',
  '1条': '/mahjong-svg/1s.svg',
  '2条': '/mahjong-svg/2s.svg',
  '3条': '/mahjong-svg/3s.svg',
  '4条': '/mahjong-svg/4s.svg',
  '5条': '/mahjong-svg/5s.svg',
  '6条': '/mahjong-svg/6s.svg',
  '7条': '/mahjong-svg/7s.svg',
  '8条': '/mahjong-svg/8s.svg',
  '9条': '/mahjong-svg/9s.svg',
  东: '/mahjong-svg/1z.svg',
  南: '/mahjong-svg/2z.svg',
  西: '/mahjong-svg/3z.svg',
  北: '/mahjong-svg/4z.svg',
  中: '/mahjong-svg/7z.svg',
  发: '/mahjong-svg/6z.svg',
  白: WHITE_DRAGON_SVG,
}

export function tileImage(tile: string) {
  return TILE_SRC[tile]
}

export function tileGlyphImage(tile: string) {
  return TILE_GLYPH_SRC[tile] ?? TILE_SRC[tile]
}

export type TileVariant = 'stand' | 'flat' | 'mini'

export function Face({ tile, variant = 'flat' }: { tile: string; variant?: TileVariant }) {
  const src = tileGlyphImage(tile)
  if (!src) {
    return (
      <span className={`df-tile-3d df-tile-3d--${variant}`}>
        <span className="df-tile-fallback">{tile}</span>
      </span>
    )
  }
  return (
    <span className={`df-tile-3d df-tile-3d--${variant}`}>
      <img src={src} alt={tile} draggable={false} />
    </span>
  )
}
