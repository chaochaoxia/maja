import type { ActionType, TableAction } from '../types/protocol'

type Props = {
  actions: TableAction[]
  onAction?: (type: ActionType) => void
}

export function ActionBar({ actions, onAction }: Props) {
  if (actions.length === 0) {
    return null
  }

  return (
    <div className="action-bar">
      {actions.map((action) => (
        <button key={action.type} type="button" onClick={() => onAction?.(action.type)}>
          {action.label}
        </button>
      ))}
    </div>
  )
}
