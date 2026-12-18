import { Face } from './tiles'

type Props = {
  groups: string[][]
  flat?: boolean
}

export function MeldGroups({ groups, flat = false }: Props) {
  return (
    <>
      {groups.map((group, groupIndex) => (
        <div key={`${group.join('-')}-${groupIndex}`} className="df-meld">
          {group.map((tile, index) =>
            flat ? (
              <span key={`${tile}-${index}`} className="df-flat-tile">
                <Face tile={tile} variant="flat" />
              </span>
            ) : (
              <Face key={`${tile}-${index}`} tile={tile} variant="flat" />
            ),
          )}
        </div>
      ))}
    </>
  )
}
