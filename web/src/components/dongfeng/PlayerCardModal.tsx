import { X } from 'lucide-react'
import type { SeatBadge, TablePropKind } from '../../types/protocol'
import { AchievementIcon, achievementTierClass } from './AchievementIcon'
import { avatarImageSrc } from './avatars'
import { LevelBadge } from './LevelBadge'
import { levelClassName } from './levels'

export type PublicPlayerProfile = {
  seatIndex?: number
  nickname: string
  avatar?: string
  level?: number
  title?: string
  badges?: SeatBadge[]
  badgeCount?: number
}

export const TABLE_PROP_OPTIONS: Array<{
  id: TablePropKind
  emoji: string
  label: string
  burst: string
}> = [
  { id: 'flower', emoji: '💐', label: '鲜花', burst: '撒花!' },
  { id: 'cheers', emoji: '🍻', label: '干杯', burst: '干杯!' },
  { id: 'clock', emoji: '⏰', label: '闹钟', burst: '快点啦!' },
  { id: 'slipper', emoji: '🩴', label: '拖鞋', burst: '啪!' },
]

type Props = {
  player: PublicPlayerProfile | null
  onClose: () => void
  onSendProp?: (targetSeat: number, prop: TablePropKind) => void
  propCooldown?: boolean
}

export function PlayerCardModal({ player, onClose, onSendProp, propCooldown = false }: Props) {
  if (!player) {
    return null
  }

  const avatarSrc = avatarImageSrc(player.avatar)
  const initial = player.nickname ? player.nickname.trim().charAt(0).toUpperCase() : '雀'
  const lvClass = levelClassName(player.level)
  const canSendProp = Boolean(onSendProp && typeof player.seatIndex === 'number')

  return (
    <div className="df-modal-backdrop" role="dialog" aria-modal="true" aria-label="玩家信息" onClick={onClose}>
      <div className={`df-modal-panel df-player-card-modal ${lvClass}`} onClick={(event) => event.stopPropagation()}>
        <button type="button" className="df-icon-close df-player-card-close" aria-label="关闭玩家信息" onClick={onClose}>
          <X size={18} />
        </button>

        <div className="df-player-card-body">
          <span className={`df-profile-avatar-ring df-player-card-avatar ${lvClass}`}>
            {avatarSrc ? <img src={avatarSrc} alt={player.nickname} draggable={false} /> : <b>{initial}</b>}
          </span>
          <h3 className="df-player-card-name">{player.nickname}</h3>
          {player.level ? <LevelBadge level={player.level} title={player.title} showTitle size="md" /> : null}
          {player.badges && player.badges.length > 0 ? (
            <div className="df-card-badges-row" aria-label="已点亮成就徽章">
              {player.badges.map((badge) => (
                <span key={badge.id} className={`df-card-badge-chip ${achievementTierClass(badge.tier)}`} title={badge.name}>
                  <AchievementIcon id={badge.id} tier={badge.tier} size={28} />
                </span>
              ))}
              {player.badgeCount ? <em className="df-card-badge-count">{player.badgeCount}/12</em> : null}
            </div>
          ) : null}
        </div>

        {canSendProp ? (
          <div className="df-prop-picker" role="group" aria-label="互动道具">
            {TABLE_PROP_OPTIONS.map((item) => (
              <button
                key={item.id}
                type="button"
                className="df-prop-btn"
                disabled={propCooldown}
                aria-label={`送出${item.label}`}
                onClick={() => {
                  onSendProp?.(player.seatIndex!, item.id)
                  onClose()
                }}
              >
                <span className="df-prop-emoji" aria-hidden="true">
                  {item.emoji}
                </span>
                <span>{item.label}</span>
              </button>
            ))}
          </div>
        ) : null}
      </div>
    </div>
  )
}
