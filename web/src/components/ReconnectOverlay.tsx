import { RefreshCw } from 'lucide-react'

type Props = {
  open: boolean
}

export function ReconnectOverlay({ open }: Props) {
  if (!open) {
    return null
  }

  return (
    <div className="reconnect-overlay" role="status" aria-live="polite">
      <div className="overlay-card df-reconnect-card">
        <span className="df-reconnect-spinner" aria-hidden="true">
          <RefreshCw size={24} />
        </span>
        <p>正在重连</p>
        <small>正在同步最新牌桌状态，请稍候…</small>
      </div>
    </div>
  )
}
