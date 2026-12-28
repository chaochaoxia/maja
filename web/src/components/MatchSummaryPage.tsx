import { useState, type ReactNode } from 'react'
import { Crown, Image as ImageIcon, Trophy } from 'lucide-react'
import { MatchPosterModal } from './dongfeng/MatchPosterModal'
import type { MatchSummary, RuleSet } from '../types/protocol'

type Props = {
  summary?: MatchSummary
  ruleSet?: RuleSet
  roomCode?: string
  footer?: ReactNode
}

export function MatchSummaryPage({ summary, ruleSet, roomCode, footer }: Props) {
  const [posterOpen, setPosterOpen] = useState(false)

  if (!summary) {
    return null
  }

  const subtitle = summary.endedEarly
    ? `房主已提前解散 · 共完成 ${summary.completedRounds ?? 0}/${summary.totalRounds ?? 0} 局`
    : summary.completedRounds && summary.totalRounds
      ? `共完成 ${summary.completedRounds}/${summary.totalRounds} 局 · 整场战绩排行`
      : '整场战绩排行'

  return (
    <>
      <section className="overlay-card match-summary">
        <div className="df-result-banner df-summary-banner">
          <span className="df-result-icon" aria-hidden="true">
            <Trophy size={20} />
          </span>
          <div className="df-result-titles">
            <h2>{summary.endedEarly ? '房间已解散 · 本场结束' : '本场结束'}</h2>
            <p className="result-title">{subtitle}</p>
          </div>
          <button
            type="button"
            className="df-summary-poster-btn"
            aria-label="生成战绩海报"
            onClick={() => setPosterOpen(true)}
          >
            <ImageIcon size={14} aria-hidden="true" />
            <span>战绩海报</span>
          </button>
        </div>

        <ol>
          {summary.rankings.map((item) => (
            <li key={item.nickname} className={item.rank === 1 ? 'is-champion' : undefined}>
              <span className="df-rank" aria-hidden="true">
                {item.rank === 1 ? <Crown size={14} className="df-rank-crown" /> : null}
                <span>{item.rank}</span>
              </span>
              <div className="df-rank-main">
                <header>
                  <strong>{item.nickname}</strong>
                  <b className={item.score < 0 ? 'is-down' : item.score > 0 ? 'is-up' : undefined}>
                    {item.score > 0 ? `+${item.score}` : item.score}
                  </b>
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
        {footer ? <div className="df-sheet-footer">{footer}</div> : null}
      </section>

      <MatchPosterModal
        open={posterOpen}
        options={posterOpen ? { summary, ruleSet, roomCode } : null}
        onClose={() => setPosterOpen(false)}
      />
    </>
  )
}
