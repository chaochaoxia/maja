import type { MatchSummary } from '../types/protocol'

type Props = {
  summary?: MatchSummary
}

export function MatchSummaryPage({ summary }: Props) {
  if (!summary) {
    return null
  }

  return (
    <section className="overlay-card match-summary">
      <h2>本场结束</h2>
      <ol>
        {summary.rankings.map((item) => (
          <li key={item.nickname}>
            <strong>{item.rank}. {item.nickname}</strong>
            <span>{item.score > 0 ? `+${item.score}` : item.score}</span>
            <small>胡牌 {item.huCount} | 点炮 {item.discardLossCount} | 胜局 {item.winRounds}</small>
          </li>
        ))}
      </ol>
    </section>
  )
}
