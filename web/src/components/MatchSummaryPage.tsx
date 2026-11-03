import type { ReactNode } from 'react'
import type { MatchSummary } from '../types/protocol'

type Props = {
  summary?: MatchSummary
  footer?: ReactNode
}

export function MatchSummaryPage({ summary, footer }: Props) {
  if (!summary) {
    return null
  }

  return (
    <section className="overlay-card match-summary">
      <h2>本场结束</h2>
      <ol>
        {summary.rankings.map((item) => (
          <li key={item.nickname} className={item.rank === 1 ? 'is-champion' : undefined}>
            <span className="df-rank" aria-hidden="true">{item.rank}</span>
            <div className="df-rank-main">
              <header>
                <strong>{item.nickname}</strong>
                <b className={item.score < 0 ? 'is-down' : undefined}>{item.score > 0 ? `+${item.score}` : item.score}</b>
              </header>
              <dl className="df-rank-stats">
                <div className="is-hu">
                  <dt>胡牌</dt>
                  <dd>{item.huCount}</dd>
                </div>
                <div className="is-pao">
                  <dt>点炮</dt>
                  <dd>{item.discardLossCount}</dd>
                </div>
                <div className="is-win">
                  <dt>胜局</dt>
                  <dd>{item.winRounds}</dd>
                </div>
              </dl>
            </div>
          </li>
        ))}
      </ol>
      {footer}
    </section>
  )
}
