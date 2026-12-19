import type { ReactNode } from 'react'
import { Sparkles, Trophy } from 'lucide-react'
import { LevelBadge } from './dongfeng/LevelBadge'
import { sortTiles } from './dongfeng/tileOrder'
import { Face } from './dongfeng/tiles'
import type { RoundResult, SettlementHand } from '../types/protocol'

type Props = {
  result?: RoundResult
  open?: boolean
  footer?: ReactNode
}

function scoreText(value: number) {
  return value > 0 ? `+${value}` : String(value)
}

function scoreTone(value: number) {
  if (value > 0) {
    return 'is-up'
  }
  if (value < 0) {
    return 'is-down'
  }
  return 'is-flat'
}

function scoreOf(items: Array<{ nickname: string; delta: number }> | undefined, nickname: string) {
  return items?.find((item) => item.nickname === nickname)?.delta ?? 0
}

function ScoreLedger({
  gangScores,
  huScores,
  roundScores,
  totalScores,
}: {
  gangScores: Array<{ nickname: string; delta: number }>
  huScores: Array<{ nickname: string; delta: number }>
  roundScores: Array<{ nickname: string; delta: number }>
  totalScores: Array<{ nickname: string; score: number }>
}) {
  const names = [...totalScores.map((item) => item.nickname)]
  for (const item of [...roundScores, ...gangScores, ...huScores]) {
    if (!names.includes(item.nickname)) {
      names.push(item.nickname)
    }
  }
  return (
    <div className="df-score-ledger">
      <div className="df-score-ledger-head">
        <span>玩家</span>
        <span>杠分</span>
        <span>胡牌分</span>
        <span>本局总得分</span>
        <span>当前总分</span>
      </div>
      {names.map((nickname) => {
        const gang = scoreOf(gangScores, nickname)
        const round = scoreOf(roundScores, nickname)
        const hu = huScores.length > 0 ? scoreOf(huScores, nickname) : round - gang
        const total = totalScores.find((item) => item.nickname === nickname)?.score ?? 0
        return (
          <div key={nickname} className="df-score-ledger-row">
            <span className="df-ledger-name">{nickname}</span>
            <b className={scoreTone(gang)}>{scoreText(gang)}</b>
            <b className={scoreTone(hu)}>{scoreText(hu)}</b>
            <b className={`df-ledger-round ${scoreTone(round)}`}>{scoreText(round)}</b>
            <b className={scoreTone(total)}>{scoreText(total)}</b>
          </div>
        )
      })}
    </div>
  )
}

function SettlementHands({ hands }: { hands: SettlementHand[] }) {
  return (
    <ol className="df-settle-hands">
      {hands.map((hand) => (
        <li key={`${hand.seatLabel}-${hand.nickname}`} className={hand.winner ? 'is-winner' : undefined}>
          <header className="df-settle-head">
            <span className="df-settle-seat">
              {hand.seatLabel} {hand.nickname}
            </span>
            {hand.winner ? <em>胡</em> : null}
            <strong className={scoreTone(hand.delta)}>{scoreText(hand.delta)}</strong>
          </header>
          <div className="df-settle-tiles">
            {hand.melds.map((group, groupIndex) => {
              const tiles = sortTiles(group)
              return (
                <span key={`${groupIndex}-${tiles.join('-')}`} className="df-settle-meld">
                  {tiles.map((tile, index) => (
                    <Face key={`${tile}-${index}`} tile={tile} variant="mini" />
                  ))}
                </span>
              )
            })}
            <span className="df-settle-concealed">
              {sortTiles(hand.concealed).map((tile, index) => (
                <Face key={`${tile}-${index}`} tile={tile} variant="mini" />
              ))}
            </span>
            {hand.winningTile ? (
              <span className="df-settle-win">
                <Face tile={hand.winningTile} variant="mini" />
                <i>胡</i>
              </span>
            ) : null}
          </div>
        </li>
      ))}
    </ol>
  )
}

export function RoundResultModal({ result, open = false, footer }: Props) {
  if (!open || !result) {
    return null
  }
  const hands = result.hands ?? []
  const gangScores = result.gangScores ?? []
  const huScores = result.huScores ?? []
  const roundScores = result.roundScores ?? result.deltas
  const bonusTiles = result.bonusTiles ?? []
  const bonusHitSet = new Set(result.bonusHitTiles ?? [])
  const bonusHitCount = result.bonusHitTiles?.length ?? 0
  const expRewards = result.expRewards ?? []
  const hasMeta = Boolean(bonusTiles.length > 0 || result.bonusTile || result.patternLabel || result.multiplierLabel)

  return (
    <section className="overlay-card result-modal">
      <div className="df-result-top">
        <div className="df-result-banner">
          <span className="df-result-icon" aria-hidden="true">
            <Trophy size={18} />
          </span>
          <div className="df-result-titles">
            <h2>本局结算</h2>
            <p className="result-title">{result.winnerLine}</p>
          </div>
        </div>

        {hasMeta ? (
          <div className="df-result-meta-bar">
            {bonusTiles.length > 0 ? (
              <div className="df-bonus df-bonus-birds">
                <span>
                  扎鸟 {bonusTiles.length} 码 · 中 {bonusHitCount} 码
                  {result.bonusTileSource === 'fresh_deck' ? '（新牌）' : ''}
                </span>
                <div className="df-bonus-bird-list">
                  {bonusTiles.map((tile, index) => {
                    const hit = bonusHitSet.has(tile)
                    return (
                      <span key={`${tile}-${index}`} className={hit ? 'df-bird-tile is-hit' : 'df-bird-tile is-miss'}>
                        <Face tile={tile} variant="mini" />
                        {hit ? <i aria-hidden="true">中</i> : null}
                      </span>
                    )
                  })}
                </div>
              </div>
            ) : result.bonusTile ? (
              <div className="df-bonus">
                <span>翻码</span>
                <Face tile={result.bonusTile} variant="mini" />
              </div>
            ) : null}
            {result.patternLabel ? (
              <p className="df-meta-chip">
                <Sparkles size={12} aria-hidden="true" />
                牌型：{result.patternLabel}
              </p>
            ) : null}
            {result.multiplierLabel ? <p className="df-meta-chip is-gold">倍数：{result.multiplierLabel}</p> : null}
          </div>
        ) : null}
      </div>

      <div className="df-settle-grid">
        {hands.length > 0 ? <SettlementHands hands={hands} /> : null}
        <div className="df-settle-side">
          <ScoreLedger gangScores={gangScores} huScores={huScores} roundScores={roundScores} totalScores={result.totalScores} />
          {expRewards.length > 0 ? (
            <div className="df-exp-rewards" aria-label="本局经验奖励">
              {expRewards.map((reward) => (
                <div key={`${reward.userId}-${reward.seatIndex}`} className={reward.leveledUp ? 'df-exp-reward-row is-level-up' : 'df-exp-reward-row'}>
                  <span className="df-exp-reward-name">
                    <strong>{reward.nickname}</strong>
                    <LevelBadge level={reward.levelAfter} title={reward.titleAfter} showTitle={Boolean(reward.leveledUp)} size="xs" />
                  </span>
                  <span className="df-exp-reward-gain">
                    +{reward.gained} EXP{reward.wonHu ? '（对局+1 · 胡牌+1）' : '（对局+1）'}
                    {reward.leveledUp ? <em>晋升！</em> : null}
                  </span>
                </div>
              ))}
            </div>
          ) : null}
          {footer ? <div className="df-sheet-footer">{footer}</div> : null}
        </div>
      </div>
    </section>
  )
}
