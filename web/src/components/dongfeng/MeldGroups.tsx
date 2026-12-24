import { Face } from './tiles'

type Props = {
  groups: string[][]
  flat?: boolean
  highlightTile?: string | null
}

export function MeldGroups({ groups, flat = false, highlightTile = null }: Props) {
  return (
    <>
      {groups.map((group, groupIndex) => (
        <div key={`${group.join('-')}-${groupIndex}`} className="df-meld">
          {group.map((tile, index) => {
            const matched = Boolean(highlightTile && tile === highlightTile)
            if (flat) {
              return (
                <span key={`${tile}-${index}`} className={matched ? 'df-flat-tile is-match-highlight' : 'df-flat-tile'}>
                  <Face tile={tile} variant="flat" />
                </span>
              )
            }
            return (
              <span key={`${tile}-${index}`} className={matched ? 'df-meld-tile is-match-highlight' : 'df-meld-tile'}>
                <Face tile={tile} variant="flat" />
              </span>
            )
          })}
        </div>
      ))}
    </>
  )
}
