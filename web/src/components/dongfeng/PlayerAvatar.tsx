import { avatarImageSrc } from './avatars'
import { LevelBadge } from './LevelBadge'
import { levelClassName } from './levels'

type Props = {
  name: string
  score: string
  avatar?: string
  level?: number
  title?: string
  badge?: string
  wind?: string
  online?: boolean
  trustee?: boolean
  isDealer?: boolean
  badgeFirst?: boolean
  showName?: boolean
  self?: boolean
  currentTurn?: boolean
  toneIndex?: number
  onInspect?: () => void
}

export function PlayerAvatar({
  name,
  score,
  avatar,
  level,
  title,
  badge,
  wind,
  online = true,
  trustee = false,
  isDealer = false,
  badgeFirst = false,
  showName = false,
  self = false,
  currentTurn = false,
  toneIndex = 0,
  onInspect,
}: Props) {
  const initial = name ? name.trim().charAt(0).toUpperCase() : '雀'
  const avatarSrc = avatarImageSrc(avatar)
  const numericScore = Number(score)
  const isNegative = !Number.isNaN(numericScore) && numericScore < 0
  const lvClass = levelClassName(level)

  const label = badgeFirst ? (
    <span className="df-seat-label">
      <strong className="df-seat-name-row">
        <span className="df-seat-name-text">{name}</span>
        {badge ? <em className="df-seat-chip">{badge}</em> : null}
        {level ? <LevelBadge level={level} title={title} size="xs" /> : null}
      </strong>
      <small className={isNegative ? 'is-down' : undefined}>{score}</small>
    </span>
  ) : showName ? (
    <span className="df-seat-label">
      <strong className="df-seat-name-row">
        <span className="df-seat-name-text">{name}</span>
        {level ? <LevelBadge level={level} title={title} size="xs" /> : null}
      </strong>
      {score ? <small className={isNegative ? 'is-down' : undefined}>{score}</small> : null}
    </span>
  ) : (
    <span className="df-seat-label">
      <strong className="df-seat-name-row">
        <span className="df-seat-name-text">{name}</span>
        {badge ? <em className="df-seat-chip">{badge}</em> : null}
        {level ? <LevelBadge level={level} title={title} size="xs" /> : null}
      </strong>
      <small className={isNegative ? 'is-down' : undefined}>{score}</small>
    </span>
  )

  return (
    <div
      className={`df-player-pill${currentTurn ? ' is-turn' : ''}${online === false ? ' is-offline' : ''}${onInspect ? ' is-inspectable' : ''}${lvClass ? ` ${lvClass}` : ''}`}
      tabIndex={onInspect ? 0 : undefined}
      aria-label={onInspect ? `查看 ${name} 信息` : undefined}
      title={onInspect ? '点击查看玩家信息' : undefined}
      onClick={onInspect}
      onKeyDown={
        onInspect
          ? (event) => {
              if (event.key === 'Enter' || event.key === ' ') {
                event.preventDefault()
                onInspect()
              }
            }
          : undefined
      }
    >
      <span className="df-avatar-slot">
        <span
          className={`${self ? 'df-avatar df-avatar-self' : 'df-avatar'} df-avatar-tone-${toneIndex % 4}${avatarSrc ? ' has-photo' : ''}${currentTurn ? ' is-turn' : ''}${lvClass ? ` ${lvClass}` : ''}`}
          role="img"
          aria-label={name}
        >
          {avatarSrc ? (
            <img className="df-avatar-img" src={avatarSrc} alt="" draggable={false} />
          ) : (
            <span className="df-avatar-glyph" aria-hidden="true">
              {initial}
            </span>
          )}
        </span>
        {isDealer ? (
          <span className="df-dealer-seal" aria-hidden="true">
            庄
          </span>
        ) : null}
        {wind ? (
          <span className="df-wind-pip" aria-hidden="true">
            {wind}
          </span>
        ) : null}
        {trustee ? <em className="df-trustee-flag">托管</em> : null}
        {currentTurn ? <em className="df-turn-flag">出牌</em> : null}
      </span>
      {label}
    </div>
  )
}
