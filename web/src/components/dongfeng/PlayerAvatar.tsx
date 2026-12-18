import { avatarImageSrc } from './avatars'

type Props = {
  name: string
  score: string
  avatar?: string
  badge?: string
  wind?: string
  online?: boolean
  isDealer?: boolean
  badgeFirst?: boolean
  showName?: boolean
  self?: boolean
  currentTurn?: boolean
  toneIndex?: number
}

export function PlayerAvatar({
  name,
  score,
  avatar,
  badge,
  wind,
  online = true,
  isDealer = false,
  badgeFirst = false,
  showName = false,
  self = false,
  currentTurn = false,
  toneIndex = 0,
}: Props) {
  const initial = name ? name.trim().charAt(0).toUpperCase() : '雀'
  const avatarSrc = avatarImageSrc(avatar)
  const numericScore = Number(score)
  const isNegative = !Number.isNaN(numericScore) && numericScore < 0

  const label = badgeFirst ? (
    <span className="df-seat-label">
      <strong className="df-seat-name-row">
        {name}
        {badge ? <em className="df-seat-chip">{badge}</em> : null}
      </strong>
      <small className={isNegative ? 'is-down' : undefined}>{score}</small>
    </span>
  ) : showName ? (
    <span className="df-seat-label">
      <strong>{name}</strong>
      {score ? <small className={isNegative ? 'is-down' : undefined}>{score}</small> : null}
    </span>
  ) : (
    <span className="df-seat-label">
      <strong className="df-seat-name-row">
        {name}
        {badge ? <em className="df-seat-chip">{badge}</em> : null}
      </strong>
      <small className={isNegative ? 'is-down' : undefined}>{score}</small>
    </span>
  )

  return (
    <div className={`df-player-pill${currentTurn ? ' is-turn' : ''}${online === false ? ' is-offline' : ''}`}>
      <span className="df-avatar-slot">
        <span
          className={`${self ? 'df-avatar df-avatar-self' : 'df-avatar'} df-avatar-tone-${toneIndex % 4}${avatarSrc ? ' has-photo' : ''}${currentTurn ? ' is-turn' : ''}`}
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
        {currentTurn ? <em className="df-turn-flag">出牌</em> : null}
      </span>
      {label}
    </div>
  )
}
