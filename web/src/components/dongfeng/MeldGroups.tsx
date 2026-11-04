import { Face } from './tiles'

type Props = {
  groups: string[][]
  flat?: boolean
}

export function MeldGroups({ groups, flat = false }: Props) {
  return (
    <>
      {groups.map((group) => (
        <div key={group.join('-')} className="df-meld">
          {group.map((tile, index) =>
            flat ? (
              <span key={`${tile}-${index}`} className="df-flat-tile">
                <Face tile={tile} />
              </span>
            ) : (
              <Face key={`${tile}-${index}`} tile={tile} />
            ),
          )}
        </div>
      ))}
    </>
  )
}
