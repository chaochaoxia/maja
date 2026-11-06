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

  return (
    <section className="overlay-card result-modal">
      <h2>本局结算</h2>
      <p className="result-title">{result.winnerLine}</p>
      {hands.length > 0 ? <SettlementHands hands={hands} /> : null}
      {result.bonusTile ? <p>翻码：{result.bonusTile}</p> : null}
      {result.patternLabel ? <p>牌型：{result.patternLabel}</p> : null}
      {result.multiplierLabel ? <p>倍数：{result.multiplierLabel}</p> : null}
      {hands.length === 0 ? (
        <div className="result-grid">
          {result.deltas.map((item) => (
            <div key={item.nickname} className="result-row">
              <span>{item.nickname}</span>
              <strong>{scoreText(item.delta)}</strong>
            </div>
          ))}
        </div>
      ) : null}
      <div className="total-score-block">
        <p>当前总分</p>
        {result.totalScores.map((item) => (
          <div key={item.nickname} className="result-row">
            <span>{item.nickname}</span>
            <strong>{scoreText(item.score)}</strong>
          </div>
        ))}
      </div>
      {footer}
    </section>
  )
}
