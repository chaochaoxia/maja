import { MahjongTile } from './MahjongTile'

type Props = {
  discards: {
    top: string[]
    left: string[]
    right: string[]
    bottom: string[]
  }
  currentEvent: string
}

export function CenterDesk({ discards, currentEvent }: Props) {
  return (
    <section className="center-desk" data-testid="center-desk">
      <div className="desk-grid top">
        {discards.top.map((tile, index) => (
          <MahjongTile key={`top-${tile}-${index}`} tile={tile} compact />
        ))}
      </div>
      <div className="desk-middle">
        <div className="desk-grid left">
          {discards.left.map((tile, index) => (
            <MahjongTile key={`left-${tile}-${index}`} tile={tile} compact />
          ))}
        </div>
        <div className="desk-event">{currentEvent}</div>
        <div className="desk-grid right">
          {discards.right.map((tile, index) => (
            <MahjongTile key={`right-${tile}-${index}`} tile={tile} compact />
          ))}
        </div>
      </div>
      <div className="desk-grid bottom">
        {discards.bottom.map((tile, index) => (
          <MahjongTile key={`bottom-${tile}-${index}`} tile={tile} compact />
        ))}
      </div>
    </section>
  )
}
