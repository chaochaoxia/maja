import { Clock3, Home, RefreshCw } from 'lucide-react'

type Props = {
  open: boolean
  expired?: boolean
  superseded?: boolean
  failedAttempts?: number
  onRetry?: () => void
  onBackHome?: () => void
}

export function ReconnectOverlay({
  open,
  expired = false,
  superseded = false,
  failedAttempts = 0,
  onRetry,
  onBackHome,
}: Props) {
  if (!open) {
    return null
  }

  const terminal = expired || superseded
  const showTimedOutHint = !terminal && failedAttempts >= 3

  return (
    <div className="reconnect-overlay" role={terminal ? 'alertdialog' : 'status'} aria-live="polite">
      <div className={`overlay-card df-reconnect-card${terminal ? ' is-expired' : ''}`}>
        {terminal ? (
          <span className="df-reconnect-expired-icon" aria-hidden="true">
            <Clock3 size={24} />
          </span>
        ) : (
          <span className="df-reconnect-spinner" aria-hidden="true">
            <RefreshCw size={24} />
          </span>
        )}

        <p>{superseded ? '连接已被其他设备接管' : expired ? '房间已超时' : '正在重连'}</p>
        <small>
          {superseded
            ? '同一座位已在新设备登录并接管当前牌桌'
            : expired
              ? '房间已关闭或对局已结束'
              : showTimedOutHint
                ? '重连失败，房间可能已关闭或网络异常'
                : '同步牌桌中…'}
        </small>

        {terminal ? (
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
