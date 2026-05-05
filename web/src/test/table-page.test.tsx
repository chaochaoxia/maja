import { render, screen } from '@testing-library/react'
import { ReconnectOverlay } from '../components/ReconnectOverlay'
import { MatchSummaryPage } from '../components/MatchSummaryPage'
import { RoundResultModal } from '../components/RoundResultModal'
import { TablePage } from '../pages/TablePage'

describe('TablePage', () => {
  it('renders room header, players, and action bar container', () => {
    render(<TablePage />)

    expect(screen.getByText('房号 824613')).toBeInTheDocument()
    expect(screen.getByText('剩余牌 42')).toBeInTheDocument()
    expect(screen.getByTestId('center-desk')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '碰' })).toBeInTheDocument()
  })

  it('hides action bar when no legal actions are present', () => {
    render(
      <TablePage
        state={{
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
          handTiles: ['1万'],
          latestDraw: '1万',
          selfActions: [],
          centerDiscards: { top: [], left: [], right: [], bottom: [] },
          countdown: 9,
        }}
      />,
    )
    expect(screen.queryByRole('button', { name: '碰' })).not.toBeInTheDocument()
  })

  it('renders round result and match scores', () => {
    render(
      <RoundResultModal
        open
        result={{
          title: '本局结算',
          winnerLine: '阿强 · 点炮胡',
          deltas: [{ nickname: '阿强', delta: 1 }],
          totalScores: [{ nickname: '阿强', score: 2 }],
        }}
      />,
    )
    expect(screen.getByText('阿强 · 点炮胡')).toBeInTheDocument()
    expect(screen.getByText('当前总分')).toBeInTheDocument()
  })

  it('renders final ranking list', () => {
    render(
      <MatchSummaryPage
        summary={{
          rankings: [{ rank: 1, nickname: '阿强', score: 6, huCount: 4, discardLossCount: 0, winRounds: 4 }],
        }}
      />,
    )
    expect(screen.getByText('本场结束')).toBeInTheDocument()
    expect(screen.getByText('1. 阿强')).toBeInTheDocument()
  })

  it('shows reconnect overlay when socket is disconnected', () => {
    render(<ReconnectOverlay open />)
    expect(screen.getByText('正在重连')).toBeInTheDocument()
  })
})
