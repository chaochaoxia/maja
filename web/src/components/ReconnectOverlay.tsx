import { Clock3, Home, RefreshCw } from 'lucide-react'

type Props = {
  open: boolean
  expired?: boolean
  failedAttempts?: number
  onRetry?: () => void
  onBackHome?: () => void
}

export function ReconnectOverlay({
  open,
  expired = false,
  failedAttempts = 0,
  onRetry,
  onBackHome,
}: Props) {
  if (!open) {
    return null
  }

  const showTimedOutHint = !expired && failedAttempts >= 3

  return (
    <div className="reconnect-overlay" role={expired ? 'alertdialog' : 'status'} aria-live="polite">
      <div className={`overlay-card df-reconnect-card${expired ? ' is-expired' : ''}`}>
        {expired ? (
          <span className="df-reconnect-expired-icon" aria-hidden="true">
            <Clock3 size={24} />
          </span>
        ) : (
          <span className="df-reconnect-spinner" aria-hidden="true">
            <RefreshCw size={24} />
          </span>
        )}

        <p>{expired ? '房间已超时' : '正在重连'}</p>
        <small>
          {expired
            ? '该房间已超时关闭或对局已结束，无法继续连接。'
            : showTimedOutHint
              ? '多次重连失败，房间可能已超时关闭或网络异常。'
              : '正在同步最新牌桌状态，请稍候…'}
        </small>

        {expired ? (
          onBackHome ? (
            <div className="df-reconnect-actions">
              <button type="button" className="df-btn df-btn-primary df-reconnect-btn" onClick={onBackHome}>
                <Home size={15} aria-hidden="true" />
                <span>返回主页</span>
              </button>
            </div>
          ) : null
        ) : onRetry || onBackHome ? (
          <div className="df-reconnect-actions">
            {onRetry ? (
              <button type="button" className="df-btn df-btn-secondary df-reconnect-btn" onClick={onRetry}>
                立即重连
              </button>
            ) : null}
            {onBackHome ? (
              <button type="button" className="df-btn df-btn-ghost df-reconnect-btn" onClick={onBackHome}>
                返回主页
              </button>
            ) : null}
          </div>
        ) : null}
      </div>
    </div>
  )
}
