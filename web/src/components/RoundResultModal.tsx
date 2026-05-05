import type { RoundResult } from '../types/protocol'

type Props = {
  result?: RoundResult
  open?: boolean
}

export function RoundResultModal({ result, open = false }: Props) {
  if (!open || !result) {
    return null
  }

  return (
    <section className="overlay-card result-modal">
      <h2>本局结算</h2>
      <p className="result-title">{result.winnerLine}</p>
      <div className="result-grid">
        {result.deltas.map((item) => (
          <div key={item.nickname} className="result-row">
            <span>{item.nickname}</span>
            <strong>{item.delta > 0 ? `+${item.delta}` : item.delta}</strong>
          </div>
        ))}
      </div>
      <div className="total-score-block">
        <p>当前总分</p>
        {result.totalScores.map((item) => (
          <span key={item.nickname}>{item.nickname} {item.score > 0 ? `+${item.score}` : item.score}</span>
        ))}
      </div>
    </section>
  )
}
