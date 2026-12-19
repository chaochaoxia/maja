import { X } from 'lucide-react'
import { avatarImageSrc } from './avatars'
import { LevelBadge } from './LevelBadge'
import { levelClassName } from './levels'

export type PublicPlayerProfile = {
  nickname: string
  avatar?: string
  level?: number
  title?: string
}

type Props = {
  player: PublicPlayerProfile | null
  onClose: () => void
}

export function PlayerCardModal({ player, onClose }: Props) {
  if (!player) {
    return null
  }

  const avatarSrc = avatarImageSrc(player.avatar)
  const initial = player.nickname ? player.nickname.trim().charAt(0).toUpperCase() : '雀'
  const lvClass = levelClassName(player.level)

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
        </div>
      </div>
    </div>
  )
}
