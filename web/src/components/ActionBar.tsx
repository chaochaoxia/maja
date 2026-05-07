import type { TableAction } from '../types/protocol'

type Props = {
  actions: TableAction[]
  onAction?: (action: TableAction) => void
}

export function ActionBar({ actions, onAction }: Props) {
  if (actions.length === 0) {
    return null
  }

  return (
    <div className="action-bar">
      {actions.map((action) => (
        <button
          key={`${action.type}-${action.tile ?? ''}-${action.reactionWindowId ?? ''}`}
          type="button"
          onClick={() => onAction?.(action)}
        >
          {action.label}
        </button>
      ))}
    </div>
  )
}
