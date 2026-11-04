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

export function tileImage(tile: string) {
  return TILE_SRC[tile]
}

export function Face({ tile }: { tile: string }) {
  const src = tileImage(tile)
  if (!src) {
    return <span className="df-tile-fallback">{tile}</span>
  }
  return <img src={src} alt={tile} draggable={false} />
}
