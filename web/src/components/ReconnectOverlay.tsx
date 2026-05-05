type Props = {
  open: boolean
}

export function ReconnectOverlay({ open }: Props) {
  if (!open) {
    return null
  }

  return (
    <div className="reconnect-overlay">
      <div className="overlay-card">
        <p>正在重连</p>
      </div>
    </div>
  )
}
