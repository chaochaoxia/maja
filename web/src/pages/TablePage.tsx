import { ActionBar } from '../components/ActionBar'
import { CenterDesk } from '../components/CenterDesk'
import { HandTileRow } from '../components/HandTileRow'
import { MatchSummaryPage } from '../components/MatchSummaryPage'
import { PlayerEdgePanel } from '../components/PlayerEdgePanel'
import { ReconnectOverlay } from '../components/ReconnectOverlay'
import { RoundResultModal } from '../components/RoundResultModal'
import type { TableState } from '../types/protocol'

const mockTableState: TableState = {
  roomCode: '824613',
  roundIndex: 3,
  totalRounds: 8,
  remainingTiles: 42,
  networkStatus: '网络正常',
  phaseText: '当前阶段：出牌中',
  currentEvent: '当前事件：阿发打出 8筒',
  topPlayer: { seatIndex: 1, nickname: '林叔', score: 2, online: true, melds: ['碰', '碰'] },
  leftPlayer: { seatIndex: 2, nickname: '阿强', score: -1, online: true, melds: ['杠'] },
  rightPlayer: { seatIndex: 3, nickname: '阿发', score: 1, online: true, melds: ['碰'], isCurrentTurn: true },
  selfPlayer: { seatIndex: 0, nickname: '你', score: -2, online: true, melds: ['碰', '杠'] },
  selfMelds: ['碰', '杠'],
  handTiles: ['1万', '2万', '3万', '5条', '5条', '5条', '7筒', '8筒', '9筒', '东', '东', '白', '白', '9万'],
  latestDraw: '9万',
  selfActions: [
    { type: 'pong', label: '碰' },
    { type: 'ming_kong', label: '杠' },
    { type: 'hu', label: '胡' },
    { type: 'pass', label: '过' },
  ],
  centerDiscards: {
    top: ['3万', '7万', '2条'],
    left: ['1筒', '5筒'],
    right: ['8筒', '9条'],
    bottom: ['东', '白'],
  },
  countdown: 9,
  roundResult: {
    title: '本局结算',
    winnerLine: '阿强 · 点炮胡',
    deltas: [
      { nickname: '你', delta: -1 },
      { nickname: '阿强', delta: 1 },
      { nickname: '林叔', delta: 0 },
      { nickname: '阿发', delta: 0 },
    ],
    totalScores: [
      { nickname: '你', score: -3 },
      { nickname: '阿强', score: 2 },
      { nickname: '林叔', score: 1 },
      { nickname: '阿发', score: 0 },
    ],
  },
  matchSummary: {
    rankings: [
      { rank: 1, nickname: '阿强', score: 6, huCount: 4, discardLossCount: 0, winRounds: 4 },
      { rank: 2, nickname: '林叔', score: 2, huCount: 2, discardLossCount: 1, winRounds: 2 },
      { rank: 3, nickname: '阿发', score: -1, huCount: 1, discardLossCount: 2, winRounds: 1 },
      { rank: 4, nickname: '你', score: -7, huCount: 1, discardLossCount: 3, winRounds: 1 },
    ],
  },
}

export function TablePage({ state = mockTableState }: { state?: TableState }) {
  return (
    <main className="shell-page table-page">
      <section className="table-shell">
        <header className="table-header">
          <span>房号 {state.roomCode}</span>
          <span>{state.roundIndex}/{state.totalRounds}局</span>
          <span>剩余牌 {state.remainingTiles}</span>
          <span>{state.networkStatus}</span>
        </header>

        <div className="table-layout">
          <div className="top-slot">
            <PlayerEdgePanel player={state.topPlayer} position="top" />
          </div>
          <div className="left-slot">
            <PlayerEdgePanel player={state.leftPlayer} position="left" />
          </div>
          <div className="center-slot">
            <CenterDesk discards={state.centerDiscards} currentEvent={state.currentEvent} />
          </div>
          <div className="right-slot">
            <PlayerEdgePanel player={state.rightPlayer} position="right" />
          </div>
        </div>

        <section className="self-zone">
          <div className="self-status-row">
            <div>
              <strong>{state.selfPlayer.nickname}</strong>
              <span>{state.selfPlayer.score > 0 ? ` +${state.selfPlayer.score}` : ` ${state.selfPlayer.score}`}</span>
            </div>
            <span>倒计时 {state.countdown.toString().padStart(2, '0')}</span>
          </div>
          <div className="self-melds">已碰杠：{state.selfMelds.map((meld) => `[${meld}]`).join('')}</div>
          <HandTileRow tiles={state.handTiles} latestDraw={state.latestDraw} />
          <ActionBar actions={state.selfActions} />
        </section>
      </section>

      <RoundResultModal open={false} result={state.roundResult} />
      <MatchSummaryPage />
      <ReconnectOverlay open={false} />
    </main>
  )
}
