import type { SeatDirection } from './types'

type Props = {
  countdown: string
  centerValue: string
  caption: string
  captionDetail: string
  activeDirection?: SeatDirection
  winds?: {
    top?: string
    left?: string
    right?: string
    self?: string
  }
}

export function Compass({ countdown, centerValue, caption, captionDetail, activeDirection, winds }: Props) {
  const numericCountdown = Number(countdown)
  const isUrgent = !Number.isNaN(numericCountdown) && numericCountdown > 0 && numericCountdown <= 5

  return (
    <div className="df-compass-block">
      <div className="df-compass-console">
        <span className={`df-dir df-dir-n${activeDirection === 'top' ? ' is-active' : ''}`}>
          {winds?.top ?? '西'}
        </span>
        <span className={`df-dir df-dir-w${activeDirection === 'left' ? ' is-active' : ''}`}>
          {winds?.left ?? '北'}
        </span>
        <span className={`df-dir df-dir-e${activeDirection === 'right' ? ' is-active' : ''}`}>
          {winds?.right ?? '南'}
        </span>
        <span className={`df-dir df-dir-s${activeDirection === 'self' ? ' is-active' : ''}`}>
          {winds?.self ?? '东'}
        </span>

        <div className={`df-core${isUrgent ? ' is-urgent' : ''}`}>
          <strong className="df-core-timer">{countdown.padStart(2, '0')}</strong>
          <span className="df-core-wall" title="剩余牌张">
            <i aria-hidden="true" />
            {centerValue}
          </span>
        </div>
      </div>

      <p className="df-compass-caption">
        {caption}
        {captionDetail ? <span>{captionDetail}</span> : null}
      </p>
    </div>
  )
}
