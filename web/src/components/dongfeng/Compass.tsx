type Props = {
  countdown: string
  centerValue: string
  caption: string
  captionDetail: string
}

export function Compass({ countdown, centerValue, caption, captionDetail }: Props) {
  return (
    <div className="df-compass-block">
      <div className="df-count">{countdown}</div>
      <div className="df-compass">
        <span className="df-dir df-dir-n">南</span>
        <span className="df-dir df-dir-w">西</span>
        <span className="df-dir df-dir-e">北</span>
        <span className="df-dir df-dir-s">东</span>
        <div className="df-core">{centerValue}</div>
      </div>
      <p>
        {caption}
        {captionDetail ? <span>{captionDetail}</span> : null}
      </p>
    </div>
  )
}
