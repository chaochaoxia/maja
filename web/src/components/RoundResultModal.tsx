import type { ReactNode } from 'react'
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
        <span />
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
            <span>{nickname}</span>
            <b className={gang < 0 ? 'is-down' : undefined}>{scoreText(gang)}</b>
            <b className={hu < 0 ? 'is-down' : undefined}>{scoreText(hu)}</b>
            <b className={round < 0 ? 'is-down' : undefined}>{scoreText(round)}</b>
            <b className={total < 0 ? 'is-down' : undefined}>{scoreText(total)}</b>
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
            <span>
              {hand.seatLabel} {hand.nickname}
            </span>
            {hand.winner ? <em>胡</em> : null}
            <strong>{scoreText(hand.delta)}</strong>
          </header>
          <div className="df-settle-tiles">
            {hand.melds.map((group, groupIndex) => {
              const tiles = sortTiles(group)
              return (
                <span key={`${groupIndex}-${tiles.join('-')}`} className="df-settle-meld">
                  {tiles.map((tile, index) => (
                    <Face key={`${tile}-${index}`} tile={tile} />
                  ))}
                </span>
              )
            })}
            <span className="df-settle-concealed">
              {sortTiles(hand.concealed).map((tile, index) => (
                <Face key={`${tile}-${index}`} tile={tile} />
              ))}
            </span>
            {hand.winningTile ? (
              <span className="df-settle-win">
                <Face tile={hand.winningTile} />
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

  return (
    <section className="overlay-card result-modal">
      <h2>本局结算</h2>
      <p className="result-title">{result.winnerLine}</p>
      {hands.length > 0 ? <SettlementHands hands={hands} /> : null}
      {result.bonusTile ? (
        <div className="df-bonus">
          <span>翻码</span>
          <Face tile={result.bonusTile} />
        </div>
      ) : null}
      {result.patternLabel ? <p>牌型：{result.patternLabel}</p> : null}
      {result.multiplierLabel ? <p>倍数：{result.multiplierLabel}</p> : null}
      <ScoreLedger gangScores={gangScores} huScores={huScores} roundScores={roundScores} totalScores={result.totalScores} />
      {footer}
    </section>
  )
}
