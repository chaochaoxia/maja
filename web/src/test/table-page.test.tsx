import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { ReconnectOverlay } from '../components/ReconnectOverlay'
import { MatchSummaryPage } from '../components/MatchSummaryPage'
import { RoundResultModal } from '../components/RoundResultModal'
import { TablePage } from '../pages/TablePage'

const mockedNavigate = vi.fn()
const mockedConnectRoomSocket = vi.fn()
const mockedStartNextRound = vi.fn()

vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual<typeof import('react-router-dom')>('react-router-dom')
  return {
    ...actual,
    useNavigate: () => mockedNavigate,
  }
})

vi.mock('../lib/ws', () => ({
  connectRoomSocket: (...args: unknown[]) => mockedConnectRoomSocket(...args),
}))

vi.mock('../lib/api', () => ({
  startNextRound: (...args: unknown[]) => mockedStartNextRound(...args),
}))

function renderTablePage() {
  return render(
    <MemoryRouter initialEntries={['/room/824613/table']}>
      <Routes>
        <Route path="/room/:roomCode/table" element={<TablePage />} />
      </Routes>
    </MemoryRouter>,
  )
}

describe('TablePage', () => {
  beforeEach(() => {
    mockedNavigate.mockReset()
    mockedConnectRoomSocket.mockReset()
    mockedStartNextRound.mockReset()
    localStorage.clear()
  })

  it('renders room header, players, and action bar container', () => {
    render(
      <MemoryRouter initialEntries={['/room/824613/table']}>
        <Routes>
          <Route path="/room/:roomCode/table" element={<TablePage state={{
            roomCode: '824613',
            roundIndex: 3,
            totalRounds: 8,
            remainingTiles: 42,
            phase: 'responding',
            networkStatus: '网络正常',
            phaseText: '当前阶段：出牌中',
            currentEvent: '当前事件：阿发打出 8筒',
            opponents: [
              { seatIndex: 1, nickname: '林叔', score: 2, online: true, melds: ['碰', '碰'] },
              { seatIndex: 2, nickname: '阿强', score: -1, online: true, melds: ['杠'] },
              { seatIndex: 3, nickname: '阿发', score: 1, online: true, melds: ['碰'], isCurrentTurn: true },
            ],
            selfPlayer: { seatIndex: 0, nickname: '你', score: -2, online: true, melds: ['碰', '杠'] },
            selfMelds: ['碰', '杠'],
            handTiles: ['1万', '2万'],
            latestDraw: '2万',
            selfActions: [
              { type: 'pong', label: '碰', reactionWindowId: 'rw-1' },
              { type: 'ming_kong', label: '杠', reactionWindowId: 'rw-1' },
              { type: 'hu', label: '胡', reactionWindowId: 'rw-1' },
              { type: 'pass', label: '过', reactionWindowId: 'rw-1' },
            ],
            centerDiscards: { top: [], left: [], right: [], bottom: [] },
            countdown: 9,
          }} />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(screen.getByText('房号 824613')).toBeInTheDocument()
    expect(screen.getByText('剩余牌 42')).toBeInTheDocument()
    expect(screen.getByTestId('center-desk')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '碰' })).toBeInTheDocument()
  })

  it('renders one opponent for a two-player table', () => {
    render(
      <MemoryRouter initialEntries={['/room/824613/table']}>
        <Routes>
          <Route path="/room/:roomCode/table" element={<TablePage state={{
            roomCode: '824613',
            roundIndex: 1,
            totalRounds: 8,
            remainingTiles: 42,
            phase: 'acting',
            networkStatus: '网络正常',
            phaseText: '当前阶段：出牌中',
            currentEvent: '当前事件：对手打出 8筒',
            opponents: [{ seatIndex: 1, nickname: '林叔', score: 2, online: true, melds: [] }],
            selfPlayer: { seatIndex: 0, nickname: '你', score: -2, online: true, melds: [] },
            selfMelds: [],
            handTiles: ['1万'],
            latestDraw: '1万',
            selfActions: [],
            centerDiscards: { top: [], left: [], right: [], bottom: [] },
            countdown: 9,
          }} />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(screen.getByText('林叔')).toBeInTheDocument()
    expect(screen.queryByText('阿强')).not.toBeInTheDocument()
    expect(screen.queryByText('阿发')).not.toBeInTheDocument()
  })

  it('renders two opponents for a three-player table', () => {
    render(
      <MemoryRouter initialEntries={['/room/824613/table']}>
        <Routes>
          <Route path="/room/:roomCode/table" element={<TablePage state={{
            roomCode: '824613',
            roundIndex: 2,
            totalRounds: 8,
            remainingTiles: 42,
            phase: 'acting',
            networkStatus: '网络正常',
            phaseText: '当前阶段：出牌中',
            currentEvent: '当前事件：阿强打出 8筒',
            opponents: [
              { seatIndex: 1, nickname: '林叔', score: 2, online: true, melds: [] },
              { seatIndex: 2, nickname: '阿强', score: -1, online: true, melds: ['杠'] },
            ],
            selfPlayer: { seatIndex: 0, nickname: '你', score: -2, online: true, melds: [] },
            selfMelds: [],
            handTiles: ['1万'],
            latestDraw: '1万',
            selfActions: [],
            centerDiscards: { top: [], left: [], right: [], bottom: [] },
            countdown: 9,
          }} />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(screen.getByText('林叔')).toBeInTheDocument()
    expect(screen.getByText('阿强')).toBeInTheDocument()
    expect(screen.queryByText('阿发')).not.toBeInTheDocument()
  })

  it('hides action bar when no legal actions are present', () => {
    render(
      <MemoryRouter initialEntries={['/room/824613/table']}>
        <Routes>
          <Route path="/room/:roomCode/table" element={<TablePage state={{
            roomCode: '824613',
            roundIndex: 3,
            totalRounds: 8,
            remainingTiles: 42,
            phase: 'acting',
            networkStatus: '网络正常',
            phaseText: '当前阶段：出牌中',
            currentEvent: '当前事件：阿发打出 8筒',
            opponents: [
              { seatIndex: 1, nickname: '林叔', score: 2, online: true, melds: ['碰', '碰'] },
              { seatIndex: 2, nickname: '阿强', score: -1, online: true, melds: ['杠'] },
              { seatIndex: 3, nickname: '阿发', score: 1, online: true, melds: ['碰'], isCurrentTurn: true },
            ],
            selfPlayer: { seatIndex: 0, nickname: '你', score: -2, online: true, melds: ['碰', '杠'] },
            selfMelds: ['碰', '杠'],
            handTiles: ['1万'],
            latestDraw: '1万',
            selfActions: [],
            centerDiscards: { top: [], left: [], right: [], bottom: [] },
            countdown: 9,
          }} />} />
        </Routes>
      </MemoryRouter>,
    )
    expect(screen.queryByRole('button', { name: '碰' })).not.toBeInTheDocument()
  })

  it('renders table snapshot from websocket and sends player action', async () => {
    localStorage.setItem('maja.playerId', 'p1')
    localStorage.setItem('maja.playerToken', 'token-p1')
    localStorage.setItem('maja.roomCode', '824613')

    const socket = {
      close: vi.fn(),
      send: vi.fn(),
      onopen: null as (() => void) | null,
      onmessage: null as ((event: MessageEvent<string>) => void) | null,
      onerror: null as (() => void) | null,
      onclose: null as (() => void) | null,
    }
    mockedConnectRoomSocket.mockReturnValue(socket)

    renderTablePage()

    expect(mockedConnectRoomSocket).toHaveBeenCalledWith('824613', 'token-p1')

    await act(async () => {
      socket.onopen?.()
      socket.onmessage?.(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'table.snapshot',
            data: {
              roomCode: '824613',
              roundIndex: 2,
              totalRounds: 8,
              remainingTiles: 31,
              phase: 'acting',
              phaseText: '当前阶段：出牌中',
              currentEvent: '当前事件：轮到你出牌',
              opponents: [{ seatIndex: 1, nickname: '林叔', score: 4, online: true, melds: [] }],
              selfPlayer: { seatIndex: 0, nickname: '阿杰', score: 3, online: true, melds: [] },
              selfMelds: [],
              handTiles: ['1万', '2万'],
              latestDraw: '2万',
              selfActions: [{ type: 'discard', label: '出牌', tile: '2万' }],
              centerDiscards: { top: [], left: [], right: [], bottom: ['9筒'] },
              countdown: 8,
              timeoutAction: 'auto_discard',
            },
          }),
        }),
      )
    })

    expect(await screen.findByText('当前阶段：出牌中')).toBeInTheDocument()
    expect(screen.getByText('阿杰')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: '2万' }))

    await waitFor(() => {
      expect(socket.send).toHaveBeenCalledWith(
        JSON.stringify({
          type: 'player.action',
          data: {
            action: 'discard',
            tile: '2万',
          },
        }),
      )
    })
  })

  it('shows action rejection message from websocket', async () => {
    localStorage.setItem('maja.playerId', 'p1')
    localStorage.setItem('maja.playerToken', 'token-p1')
    localStorage.setItem('maja.roomCode', '824613')

    const socket = {
      close: vi.fn(),
      send: vi.fn(),
      onopen: null as (() => void) | null,
      onmessage: null as ((event: MessageEvent<string>) => void) | null,
      onerror: null as (() => void) | null,
      onclose: null as (() => void) | null,
    }
    mockedConnectRoomSocket.mockReturnValue(socket)

    renderTablePage()

    await act(async () => {
      socket.onmessage?.(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'table.snapshot',
            data: {
              roomCode: '824613',
              roundIndex: 2,
              totalRounds: 8,
              remainingTiles: 31,
              phase: 'responding',
              phaseText: '当前阶段：响应中',
              currentEvent: '当前事件：林叔打出 3万',
              opponents: [{ seatIndex: 1, nickname: '林叔', score: 4, online: true, melds: [] }],
              selfPlayer: { seatIndex: 0, nickname: '阿杰', score: 3, online: true, melds: [] },
              selfMelds: [],
              handTiles: ['1万', '2万'],
              latestDraw: '',
              selfActions: [{ type: 'pass', label: '过', reactionWindowId: 'rw-2' }],
              centerDiscards: { top: [], left: [], right: [], bottom: ['9筒'] },
              countdown: 5,
              timeoutAction: 'auto_pass',
            },
          }),
        }),
      )
      socket.onmessage?.(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'action.rejected',
            data: {
              reason: 'stale_action',
              message: '当前操作已失效',
            },
          }),
        }),
      )
    })

    expect(await screen.findByRole('alert')).toHaveTextContent('当前操作已失效')
  })

  it('starts next round from round result for owner', async () => {
    localStorage.setItem('maja.playerId', 'p1')
    localStorage.setItem('maja.playerToken', 'token-p1')
    localStorage.setItem('maja.roomCode', '824613')
    mockedStartNextRound.mockResolvedValue({})

    render(
      <MemoryRouter initialEntries={['/room/824613/table']}>
        <Routes>
          <Route path="/room/:roomCode/table" element={<TablePage state={{
            roomCode: '824613',
            roundIndex: 1,
            totalRounds: 8,
            remainingTiles: 0,
            phase: 'settling',
            networkStatus: '网络正常',
            phaseText: '当前阶段：结算中',
            currentEvent: '当前事件：本局已结束',
            opponents: [{ seatIndex: 1, nickname: '林叔', score: 2, online: true, melds: [] }],
            selfPlayer: { seatIndex: 0, nickname: '阿杰', score: 3, online: true, melds: [] },
            selfMelds: [],
            handTiles: [],
            latestDraw: '',
            selfActions: [],
            centerDiscards: { top: [], left: [], right: [], bottom: [] },
            countdown: 0,
            roundResult: {
              title: '本局结算',
              winnerLine: '阿杰 · 自摸胡',
              deltas: [{ nickname: '阿杰', delta: 2 }],
              totalScores: [{ nickname: '阿杰', score: 3 }],
            },
          }} />} />
        </Routes>
      </MemoryRouter>,
    )

    fireEvent.click(screen.getByRole('button', { name: '开始下一局' }))

    await waitFor(() => {
      expect(mockedStartNextRound).toHaveBeenCalledWith('824613', 'token-p1')
    })
  })

  it('shows waiting message for non-owner after round result', () => {
    render(
      <MemoryRouter initialEntries={['/room/824613/table']}>
        <Routes>
          <Route path="/room/:roomCode/table" element={<TablePage state={{
            roomCode: '824613',
            roundIndex: 1,
            totalRounds: 8,
            remainingTiles: 0,
            phase: 'settling',
            networkStatus: '网络正常',
            phaseText: '当前阶段：结算中',
            currentEvent: '当前事件：本局已结束',
            opponents: [{ seatIndex: 0, nickname: '房主', score: 2, online: true, melds: [] }],
            selfPlayer: { seatIndex: 1, nickname: '林叔', score: 3, online: true, melds: [] },
            selfMelds: [],
            handTiles: [],
            latestDraw: '',
            selfActions: [],
            centerDiscards: { top: [], left: [], right: [], bottom: [] },
            countdown: 0,
            roundResult: {
              title: '本局结算',
              winnerLine: '房主 · 自摸胡',
              deltas: [{ nickname: '房主', delta: 2 }],
              totalScores: [{ nickname: '房主', score: 3 }],
            },
          }} />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(screen.getByRole('button', { name: '等待房主开始下一局' })).toBeDisabled()
  })

  it('returns home and clears session from match summary', () => {
    localStorage.setItem('maja.playerId', 'p1')
    localStorage.setItem('maja.playerToken', 'token-p1')
    localStorage.setItem('maja.roomCode', '824613')

    render(
      <MemoryRouter initialEntries={['/room/824613/table']}>
        <Routes>
          <Route path="/room/:roomCode/table" element={<TablePage state={{
            roomCode: '824613',
            roundIndex: 8,
            totalRounds: 8,
            remainingTiles: 0,
            phase: 'settling',
            networkStatus: '网络正常',
            phaseText: '当前阶段：整场结束',
            currentEvent: '当前事件：本场已结束',
            opponents: [{ seatIndex: 1, nickname: '林叔', score: 2, online: true, melds: [] }],
            selfPlayer: { seatIndex: 0, nickname: '阿杰', score: 3, online: true, melds: [] },
            selfMelds: [],
            handTiles: [],
            latestDraw: '',
            selfActions: [],
            centerDiscards: { top: [], left: [], right: [], bottom: [] },
            countdown: 0,
            matchSummary: {
              rankings: [{ rank: 1, nickname: '阿杰', score: 6, huCount: 4, discardLossCount: 0, winRounds: 4 }],
            },
          }} />} />
        </Routes>
      </MemoryRouter>,
    )

    fireEvent.click(screen.getByRole('button', { name: '返回首页' }))

    expect(mockedNavigate).toHaveBeenCalledWith('/')
    expect(localStorage.getItem('maja.playerId')).toBeNull()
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
