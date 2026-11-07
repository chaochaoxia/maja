type Props = {
  name: string
  score: string
  badge?: string
  badgeFirst?: boolean
  showName?: boolean
  self?: boolean
  currentTurn?: boolean
}

export function PlayerAvatar({ name, score, badge, badgeFirst = false, showName = false, self = false, currentTurn = false }: Props) {
  const label = badgeFirst ? (
    <b>
      {badge ? <em>{badge}</em> : null}
      {score}
    </b>
  ) : showName ? (
    <span className="df-seat-label">
        <strong>{name}</strong>
        {score ? <small>{score}</small> : null}
      </span>
  ) : badge ? (
    <span>
      <strong>{score}</strong>
      <em>{badge}</em>
    </span>
  ) : (
    <strong>{score}</strong>
  )

  return (
    <>
      <span className="df-avatar-slot">
        <span className={`${self ? 'df-avatar df-avatar-self' : 'df-avatar'}${currentTurn ? ' is-turn' : ''}`} role="img" aria-label={name} />
        {currentTurn ? <em className="df-turn-flag">出牌</em> : null}
      </span>
      {label}
    </>
  )
}
