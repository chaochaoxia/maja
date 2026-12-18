import { Check, Lock, Shuffle } from 'lucide-react'
import { AVATAR_OPTIONS } from './avatars'

type Props = {
  value: string
  takenAvatars?: string[]
  allowRandom?: boolean
  disabled?: boolean
  compact?: boolean
  onChange: (avatarId: string) => void
}

export function AvatarPicker({
  value,
  takenAvatars = [],
  allowRandom = false,
  disabled = false,
  compact = false,
  onChange,
}: Props) {
  const takenSet = new Set(takenAvatars)

  return (
    <div className={`df-avatar-picker${compact ? ' is-compact' : ''}`}>
      <div className="df-avatar-picker-head">
        <span>选择头像（8 选 1 · 局内唯一）</span>
        {allowRandom ? (
          <button
            type="button"
            className={value === '' ? 'df-random-chip is-selected' : 'df-random-chip'}
            disabled={disabled}
            onClick={() => onChange('')}
          >
            <Shuffle size={12} aria-hidden="true" />
            <span>{value === '' ? '随机分配' : '改回随机'}</span>
          </button>
        ) : null}
      </div>

      <div className="df-avatar-grid" role="group" aria-label="选择头像">
        {AVATAR_OPTIONS.map((item) => {
          const isTaken = takenSet.has(item.id)
          const isSelected = value === item.id
          return (
            <button
              key={item.id}
              type="button"
              className={[
                'df-avatar-option',
                isSelected ? 'is-selected' : '',
                isTaken ? 'is-taken' : '',
              ]
                .filter(Boolean)
                .join(' ')}
              disabled={disabled || isTaken}
              aria-pressed={isSelected}
              aria-label={isTaken ? `${item.name}（已被选择）` : item.name}
              onClick={() => {
                if (isTaken) {
                  return
                }
                if (allowRandom && isSelected) {
                  onChange('')
                  return
                }
                onChange(item.id)
              }}
            >
              <span className="df-avatar-option-frame">
                <img src={item.src} alt={item.name} draggable={false} />
                {isSelected ? (
                  <span className="df-avatar-option-mark" aria-hidden="true">
                    <Check size={12} />
                  </span>
                ) : null}
                {isTaken ? (
                  <span className="df-avatar-option-lock" aria-hidden="true">
                    <Lock size={12} />
                    <i>已选</i>
                  </span>
                ) : null}
              </span>
              <small>{item.name}</small>
            </button>
          )
        })}
      </div>
    </div>
  )
}
