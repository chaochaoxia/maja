import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { StrictMode } from 'react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { ReconnectOverlay } from '../components/ReconnectOverlay'
import { MatchSummaryPage } from '../components/MatchSummaryPage'
import { MahjongTile } from '../components/MahjongTile'
import { RoundResultModal } from '../components/RoundResultModal'
import { TablePage } from '../pages/TablePage'

const mockedNavigate = vi.fn()
const mockedConnectRoomSocket = vi.fn()
const mockedStartNextRound = vi.fn()
const mockedProbeRoomStatus = vi.fn()
const mockedFinishMatchEarly = vi.fn()
const mockedTransferOwner = vi.fn()
const mockedProposeContinue = vi.fn()
const mockedRespondContinue = vi.fn()
const mockedLeaveFinishedRoom = vi.fn()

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
  probeRoomStatus: (...args: unknown[]) => mockedProbeRoomStatus(...args),
  finishMatchEarly: (...args: unknown[]) => mockedFinishMatchEarly(...args),
  transferOwner: (...args: unknown[]) => mockedTransferOwner(...args),
  proposeContinue: (...args: unknown[]) => mockedProposeContinue(...args),
  respondContinue: (...args: unknown[]) => mockedRespondContinue(...args),
  leaveFinishedRoom: (...args: unknown[]) => mockedLeaveFinishedRoom(...args),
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

  it('renders the table inside a fixed-stage shell for desktop layout', () => {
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
            currentEvent: '当前事件：轮到你出牌',
            opponents: [
              { seatIndex: 1, nickname: '林叔', score: 2, online: true, melds: [] },
              { seatIndex: 2, nickname: '阿强', score: -1, online: true, melds: [] },
              { seatIndex: 3, nickname: '阿发', score: 1, online: true, melds: [], isCurrentTurn: true },
            ],
            selfPlayer: { seatIndex: 0, nickname: '你', score: -2, online: true, melds: [] },
            selfMelds: [],
            handTiles: ['1万', '2万'],
            latestDraw: '2万',
            selfActions: [{ type: 'discard', label: '出牌', tile: '2万' }],
            centerDiscards: { top: [], left: [], right: [], bottom: [] },
            countdown: 9,
          }} />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(document.querySelector('.df-phone')).toBeInTheDocument()
    expect(document.querySelector('.df-board')).toBeInTheDocument()
    expect(document.querySelector('.df-rack')).toBeInTheDocument()
  })

  it('lights the bulb and lists waited tiles with multipliers', () => {
    render(
      <MemoryRouter initialEntries={['/room/824613/table']}>
        <Routes>
          <Route path="/room/:roomCode/table" element={<TablePage state={{
            roomCode: '824613',
            roundIndex: 1,
            totalRounds: 8,
            remainingTiles: 40,
            phase: 'acting',
            networkStatus: '网络正常',
            phaseText: '当前阶段：出牌中',
            currentEvent: '',
            opponents: [],
            selfPlayer: { seatIndex: 0, nickname: '你', score: 0, online: true, melds: [] },
            selfMelds: [],
            handTiles: ['1万'],
            selfActions: [],
            waits: [
              { tile: '1万', multiplier: 1, reason: '平胡', remaining: 2 },
              { tile: '5万', multiplier: 2, reason: '碰碰胡', remaining: 1 },
            ],
            centerDiscards: { top: [], left: [], right: [], bottom: [] },
            countdown: 0,
          }} />} />
        </Routes>
      </MemoryRouter>,
    )

    const bulb = screen.getByRole('button', { name: '听牌提示' })
    expect(bulb).toBeEnabled()
    expect(bulb).toHaveTextContent('听')
    expect(screen.queryByRole('region', { name: '听牌' })).not.toBeInTheDocument()
    fireEvent.click(bulb)
    const hint = screen.getByRole('region', { name: '听牌' })
    expect(hint).toHaveTextContent('1倍')
    expect(hint).toHaveTextContent('剩2张')
    expect(hint).toHaveTextContent('碰碰胡 2倍')
    expect(hint).toHaveTextContent('剩1张')
    expect(hint.querySelector('img[alt="1万"]')).toBeTruthy()
    expect(hint.querySelector('img[alt="5万"]')).toBeTruthy()
  })

  it('keeps the bulb dark when the hand is not waiting', () => {
    render(
      <MemoryRouter initialEntries={['/room/824613/table']}>
        <Routes>
          <Route path="/room/:roomCode/table" element={<TablePage state={{
            roomCode: '824613',
            roundIndex: 1,
            totalRounds: 8,
            remainingTiles: 40,
            phase: 'acting',
            networkStatus: '网络正常',
            phaseText: '当前阶段：出牌中',
            currentEvent: '',
            opponents: [],
            selfPlayer: { seatIndex: 0, nickname: '你', score: 0, online: true, melds: [] },
            selfMelds: [],
            handTiles: ['1万'],
            selfActions: [],
            centerDiscards: { top: [], left: [], right: [], bottom: [] },
            countdown: 0,
          }} />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(screen.getByRole('button', { name: '未听牌' })).toBeDisabled()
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
              { seatIndex: 1, nickname: '林叔', score: 2, online: true, melds: [['5条', '5条', '5条'], ['2万', '2万', '2万']] },
              { seatIndex: 2, nickname: '阿强', score: -1, online: true, melds: [['东', '东', '东', '东']] },
              { seatIndex: 3, nickname: '阿发', score: 1, online: true, melds: [['8筒', '8筒', '8筒']], isCurrentTurn: true },
            ],
            selfPlayer: { seatIndex: 0, nickname: '你', score: -2, online: true, melds: [['1万', '1万', '1万'], ['白', '白', '白', '白']] },
            selfMelds: [['1万', '1万', '1万'], ['白', '白', '白', '白']],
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
              { seatIndex: 2, nickname: '阿强', score: -1, online: true, melds: [['东', '东', '东', '东']] },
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
              { seatIndex: 1, nickname: '林叔', score: 2, online: true, melds: [['5条', '5条', '5条'], ['2万', '2万', '2万']] },
              { seatIndex: 2, nickname: '阿强', score: -1, online: true, melds: [['东', '东', '东', '东']] },
              { seatIndex: 3, nickname: '阿发', score: 1, online: true, melds: [['8筒', '8筒', '8筒']], isCurrentTurn: true },
            ],
            selfPlayer: { seatIndex: 0, nickname: '你', score: -2, online: true, melds: [['1万', '1万', '1万'], ['白', '白', '白', '白']] },
            selfMelds: [['1万', '1万', '1万'], ['白', '白', '白', '白']],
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

    await waitFor(() => {
      expect(mockedConnectRoomSocket).toHaveBeenCalledWith('824613', 'token-p1')
    })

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

    const tile = screen.getByRole('button', { name: '2万' })
    fireEvent.click(tile)
    expect(socket.send).not.toHaveBeenCalled()
    expect(tile).toHaveClass('is-raised')
    fireEvent.click(tile)
    expect(tile).toHaveClass('is-raised')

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

  it('flies a discarded tile and deals the drawn tile when the snapshot changes', async () => {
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

    await waitFor(() => {
      expect(mockedConnectRoomSocket).toHaveBeenCalledWith('824613', 'token-p1')
    })

    const snapshot = (handTiles: string[], latestDraw: string, bottom: string[]) => ({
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
        handTiles,
        latestDraw,
        selfActions: handTiles.map((tile) => ({ type: 'discard', label: '出牌', tile })),
        centerDiscards: { top: [], left: [], right: [], bottom },
        countdown: 8,
        timeoutAction: 'auto_discard',
      },
    })

    await act(async () => {
      socket.onmessage?.(new MessageEvent('message', { data: JSON.stringify(snapshot(['1万', '2万'], '2万', [])) }))
    })

    expect(await screen.findByRole('button', { name: '2万' })).toBeInTheDocument()

    await act(async () => {
      socket.onmessage?.(new MessageEvent('message', { data: JSON.stringify(snapshot(['1万', '3万'], '3万', ['2万'])) }))
    })

    expect(document.querySelector('.df-flyer')).toHaveAttribute('src', '/mahjong-svg/2m.svg')
    expect(document.querySelector('.df-draw')).toHaveClass('is-dealing')
    expect(document.querySelector('.df-discards-bottom img')).not.toBeInTheDocument()
  })

  it('keeps the same websocket connection after table snapshot rerender', async () => {
    localStorage.setItem('maja.playerId', 'p1')
    localStorage.setItem('maja.playerToken', 'token-p1')
    localStorage.setItem('maja.roomCode', '824613')

    const firstSocket = {
      close: vi.fn(),
      send: vi.fn(),
      onopen: null as (() => void) | null,
      onmessage: null as ((event: MessageEvent<string>) => void) | null,
      onerror: null as (() => void) | null,
      onclose: null as (() => void) | null,
    }
    const secondSocket = {
      close: vi.fn(),
      send: vi.fn(),
      onopen: null as (() => void) | null,
      onmessage: null as ((event: MessageEvent<string>) => void) | null,
      onerror: null as (() => void) | null,
      onclose: null as (() => void) | null,
    }
    mockedConnectRoomSocket.mockReturnValueOnce(firstSocket).mockReturnValueOnce(secondSocket)

    renderTablePage()

    await waitFor(() => {
      expect(mockedConnectRoomSocket).toHaveBeenCalledTimes(1)
    })

    await act(async () => {
      firstSocket.onmessage?.(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'table.snapshot',
            data: {
              roomCode: '824613',
              roundIndex: 2,
              totalRounds: 8,
              remainingTiles: 31,
              phase: 'acting',
              networkStatus: '网络正常',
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

    expect(await screen.findByText('阿杰')).toBeInTheDocument()
    expect(mockedConnectRoomSocket).toHaveBeenCalledTimes(1)
    expect(firstSocket.close).not.toHaveBeenCalled()
  })

  it('creates the websocket only once during initial StrictMode mount', async () => {
    localStorage.setItem('maja.playerId', 'p1')
    localStorage.setItem('maja.playerToken', 'token-p1')
    localStorage.setItem('maja.roomCode', '824613')
    mockedConnectRoomSocket.mockImplementation(() => ({
      close: vi.fn(),
      send: vi.fn(),
      onopen: null,
      onmessage: null,
      onerror: null,
      onclose: null,
    }))

    render(
      <StrictMode>
        <MemoryRouter initialEntries={['/room/824613/table']}>
          <Routes>
            <Route path="/room/:roomCode/table" element={<TablePage />} />
          </Routes>
        </MemoryRouter>
      </StrictMode>,
    )

    expect(await screen.findByText('房号 824613')).toBeInTheDocument()
    await waitFor(() => {
      expect(mockedConnectRoomSocket).toHaveBeenCalledTimes(1)
    })
  })

  it('shows an kong action after drawing the fourth matching tile', async () => {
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

    await waitFor(() => {
      expect(mockedConnectRoomSocket).toHaveBeenCalledTimes(1)
    })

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
              phase: 'acting',
              networkStatus: '网络正常',
              phaseText: '当前阶段：出牌中',
              currentEvent: '当前事件：轮到阿杰出牌',
              opponents: [{ seatIndex: 1, nickname: '林叔', score: 4, online: true, melds: [] }],
              selfPlayer: { seatIndex: 0, nickname: '阿杰', score: 3, online: true, melds: [] },
              selfMelds: [],
              handTiles: ['3万', '3万', '3万', '3万', '1万'],
              latestDraw: '3万',
              selfActions: [
                { type: 'an_kong', label: '暗杠', tile: '3W' },
                { type: 'discard', label: '出牌', tile: '3W' },
                { type: 'discard', label: '出牌', tile: '1W' },
              ],
              centerDiscards: { top: [], left: [], right: [], bottom: [] },
              countdown: 8,
              timeoutAction: 'auto_discard',
            },
          }),
        }),
      )
    })

    expect(screen.getByRole('button', { name: '暗杠' })).toBeInTheDocument()
  })

  it('renders table snapshot when websocket payload has null selfActions', async () => {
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

    await waitFor(() => {
      expect(mockedConnectRoomSocket).toHaveBeenCalledTimes(1)
    })

    await act(async () => {
      socket.onmessage?.(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'table.snapshot',
            data: {
              roomCode: '824613',
              roundIndex: 1,
              totalRounds: 8,
              remainingTiles: 83,
              phase: 'acting',
              networkStatus: '网络正常',
              phaseText: '当前阶段：出牌中',
              currentEvent: '当前事件：轮到阿杰出牌',
              opponents: [{ seatIndex: 1, nickname: '林叔', score: 0, online: true, melds: [] }],
              selfPlayer: { seatIndex: 0, nickname: '阿杰', score: 0, online: true, melds: [] },
              selfMelds: [],
              handTiles: ['1万', '2万'],
              latestDraw: '2万',
              selfActions: null,
              centerDiscards: { top: [], left: [], right: [], bottom: [] },
              countdown: 8,
              timeoutAction: 'auto_discard',
            },
          }),
        }),
      )
    })

    expect(await screen.findByText('阿杰')).toBeInTheDocument()
    expect(screen.getByText('当前阶段：出牌中')).toBeInTheDocument()
  })

  it('maps red dragon to the red dragon asset', () => {
    render(<MahjongTile tile="中" />)
    expect(screen.getByAltText('中')).toHaveAttribute('src', '/mahjong-svg/7z.svg')
  })

  it('counts down locally from deadlineAt between websocket snapshots', async () => {
    vi.useFakeTimers()
    try {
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
        vi.runOnlyPendingTimers()
      })

      expect(mockedConnectRoomSocket).toHaveBeenCalledTimes(1)

      const deadlineAt = new Date(Date.now() + 3_000).toISOString()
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
                phase: 'acting',
                networkStatus: '网络正常',
                phaseText: '当前阶段：出牌中',
                currentEvent: '当前事件：轮到你出牌',
                opponents: [{ seatIndex: 1, nickname: '林叔', score: 4, online: true, melds: [] }],
                selfPlayer: { seatIndex: 0, nickname: '阿杰', score: 3, online: true, melds: [] },
                selfMelds: [],
                handTiles: ['1万', '2万'],
                latestDraw: '2万',
                selfActions: [{ type: 'discard', label: '出牌', tile: '2万' }],
                centerDiscards: { top: [], left: [], right: [], bottom: ['9筒'] },
                countdown: 3,
                deadlineAt,
                timeoutAction: 'auto_discard',
              },
            }),
          }),
        )
      })

      expect(screen.getByText('倒计时 03')).toBeInTheDocument()

      await act(async () => {
        vi.advanceTimersByTime(1100)
      })

      expect(screen.getByText('倒计时 02')).toBeInTheDocument()
    } finally {
      vi.runOnlyPendingTimers()
      vi.useRealTimers()
    }
  })

  it('uses discard actions from backend tile codes when hand labels contain duplicates', async () => {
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

    await waitFor(() => {
      expect(mockedConnectRoomSocket).toHaveBeenCalledTimes(1)
    })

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
              phase: 'acting',
              networkStatus: '网络正常',
              phaseText: '当前阶段：出牌中',
              currentEvent: '当前事件：轮到阿杰出牌',
              opponents: [{ seatIndex: 1, nickname: '林叔', score: 4, online: true, melds: [] }],
              selfPlayer: { seatIndex: 0, nickname: '阿杰', score: 3, online: true, melds: [] },
              selfMelds: [],
              handTiles: ['5条', '5条', '1万'],
              latestDraw: '1万',
              selfActions: [
                { type: 'discard', label: '出牌', tile: '5T' },
                { type: 'discard', label: '出牌', tile: '1W' },
              ],
              centerDiscards: { top: [], left: [], right: [], bottom: ['9筒'] },
              countdown: 8,
              timeoutAction: 'auto_discard',
            },
          }),
        }),
      )
    })

    const tileButtons = screen.getAllByRole('button', { name: '5条' })
    fireEvent.click(tileButtons[0])
    expect(socket.send).not.toHaveBeenCalled()
    fireEvent.click(tileButtons[0])

    await waitFor(() => {
      expect(socket.send).toHaveBeenCalledWith(
        JSON.stringify({
          type: 'player.action',
          data: {
            action: 'discard',
            tile: '5T',
          },
        }),
      )
    })
  })

  it('sorts hand tiles for display when table snapshot arrives', async () => {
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

    await waitFor(() => {
      expect(mockedConnectRoomSocket).toHaveBeenCalledTimes(1)
    })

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
              networkStatus: '网络正常',
              phaseText: '当前阶段：响应中',
              currentEvent: '当前事件：林叔打出 3万',
              opponents: [{ seatIndex: 1, nickname: '林叔', score: 4, online: true, melds: [] }],
              selfPlayer: { seatIndex: 0, nickname: '阿杰', score: 3, online: true, melds: [] },
              selfMelds: [],
              handTiles: ['白', '1万', '9筒', '2万'],
              latestDraw: '9筒',
              selfActions: [{ type: 'pass', label: '过', reactionWindowId: 'rw-2' }],
              centerDiscards: { top: [], left: [], right: [], bottom: [] },
              countdown: 8,
              timeoutAction: 'auto_discard',
            },
          }),
        }),
      )
    })

    const buttons = screen.getAllByRole('button')
    expect(buttons[0]).toHaveAccessibleName('1万')
    expect(buttons[1]).toHaveAccessibleName('2万')
    expect(buttons[2]).toHaveAccessibleName('9筒')
    expect(buttons[3]).toHaveAccessibleName('白')
  })

  it('shows latest-draw spacing only during your acting turn', async () => {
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

    await waitFor(() => {
      expect(mockedConnectRoomSocket).toHaveBeenCalledTimes(1)
    })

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
              phase: 'acting',
              networkStatus: '网络正常',
              phaseText: '当前阶段：出牌中',
              currentEvent: '当前事件：轮到阿杰出牌',
              opponents: [{ seatIndex: 1, nickname: '林叔', score: 4, online: true, melds: [] }],
              selfPlayer: { seatIndex: 0, nickname: '阿杰', score: 3, online: true, melds: [] },
              selfMelds: [],
              handTiles: ['1万', '2万', '9筒'],
              latestDraw: '9筒',
              selfActions: [
                { type: 'discard', label: '出牌', tile: '1W' },
                { type: 'discard', label: '出牌', tile: '2W' },
                { type: 'discard', label: '出牌', tile: '9B' },
              ],
              centerDiscards: { top: [], left: [], right: [], bottom: [] },
              countdown: 8,
              timeoutAction: 'auto_discard',
            },
          }),
        }),
      )
    })

    expect(screen.getAllByRole('button')[2]).toHaveClass('latest-draw')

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
              networkStatus: '网络正常',
              phaseText: '当前阶段：响应中',
              currentEvent: '当前事件：林叔打出 3万',
              opponents: [{ seatIndex: 1, nickname: '林叔', score: 4, online: true, melds: [] }],
              selfPlayer: { seatIndex: 0, nickname: '阿杰', score: 3, online: true, melds: [] },
              selfMelds: [],
              handTiles: ['1万', '2万', '9筒'],
              latestDraw: '9筒',
              selfActions: [{ type: 'pass', label: '过', reactionWindowId: 'rw-2' }],
              centerDiscards: { top: [], left: [], right: [], bottom: [] },
              countdown: 5,
              timeoutAction: 'auto_pass',
            },
          }),
        }),
      )
    })

    expect(screen.getAllByRole('button')[2]).not.toHaveClass('latest-draw')
  })

  it('shows countdown only during your acting turn', async () => {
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

    await waitFor(() => {
      expect(mockedConnectRoomSocket).toHaveBeenCalledTimes(1)
    })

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
              phase: 'acting',
              networkStatus: '网络正常',
              phaseText: '当前阶段：出牌中',
              currentEvent: '当前事件：轮到阿杰出牌',
              opponents: [{ seatIndex: 1, nickname: '林叔', score: 4, online: true, melds: [] }],
              selfPlayer: { seatIndex: 0, nickname: '阿杰', score: 3, online: true, melds: [] },
              selfMelds: [],
              handTiles: ['1万', '2万'],
              latestDraw: '2万',
              selfActions: [
                { type: 'discard', label: '出牌', tile: '1W' },
                { type: 'discard', label: '出牌', tile: '2W' },
              ],
              centerDiscards: { top: [], left: [], right: [], bottom: [] },
              countdown: 8,
              timeoutAction: 'auto_discard',
            },
          }),
        }),
      )
    })

    expect(screen.getByText('倒计时 08')).toBeInTheDocument()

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
              networkStatus: '网络正常',
              phaseText: '当前阶段：响应中',
              currentEvent: '当前事件：林叔打出 3万',
              opponents: [{ seatIndex: 1, nickname: '林叔', score: 4, online: true, melds: [] }],
              selfPlayer: { seatIndex: 0, nickname: '阿杰', score: 3, online: true, melds: [] },
              selfMelds: [],
              handTiles: ['1万', '2万'],
              latestDraw: '2万',
              selfActions: [{ type: 'pass', label: '过', reactionWindowId: 'rw-2' }],
              centerDiscards: { top: [], left: [], right: [], bottom: [] },
              countdown: 5,
              timeoutAction: 'auto_pass',
            },
          }),
        }),
      )
    })

    expect(screen.queryByText(/倒计时/)).not.toBeInTheDocument()
  })

  it('allows every duplicate tile to be independently clickable for discard', async () => {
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

    await waitFor(() => {
      expect(mockedConnectRoomSocket).toHaveBeenCalledTimes(1)
    })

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
              phase: 'acting',
              networkStatus: '网络正常',
              phaseText: '当前阶段：出牌中',
              currentEvent: '当前事件：轮到阿杰出牌',
              opponents: [{ seatIndex: 1, nickname: '林叔', score: 4, online: true, melds: [] }],
              selfPlayer: { seatIndex: 0, nickname: '阿杰', score: 3, online: true, melds: [] },
              selfMelds: [],
              handTiles: ['5条', '5条', '1万'],
              latestDraw: '1万',
              selfActions: [
                { type: 'discard', label: '出牌', tile: '5T' },
                { type: 'discard', label: '出牌', tile: '1W' },
              ],
              centerDiscards: { top: [], left: [], right: [], bottom: [] },
              countdown: 8,
              timeoutAction: 'auto_discard',
            },
          }),
        }),
      )
    })

    const duplicateTiles = screen.getAllByRole('button', { name: '5条' })
    expect(duplicateTiles).toHaveLength(2)
    expect(duplicateTiles[0]).toBeEnabled()
    expect(duplicateTiles[1]).toBeEnabled()
  })

  it('shows bonus tile, primary pattern, and multiplier in round result modal', () => {
    render(
      <RoundResultModal
        open
        result={{
          title: '本局结算',
          winnerLine: '阿强 · 点炮胡',
          bonusTile: '4条',
          patternLabel: '碰碰胡',
          multiplierLabel: '2倍',
          gangScores: [
            { nickname: '阿强', delta: 3 },
            { nickname: '林叔', delta: -3 },
          ],
          huScores: [
            { nickname: '阿强', delta: 1 },
            { nickname: '林叔', delta: 0 },
          ],
          deltas: [{ nickname: '阿强', delta: 1 }],
          totalScores: [{ nickname: '阿强', score: 2 }],
        }}
      />,
    )

    expect(screen.getByText('翻码')).toBeInTheDocument()
    expect(screen.getByAltText('4条')).toBeInTheDocument()
    expect(screen.getByText('胡牌分')).toBeInTheDocument()
    expect(screen.getByText('本局总得分')).toBeInTheDocument()
    expect(screen.getByText('牌型：碰碰胡')).toBeInTheDocument()
    expect(screen.getByText('倍数：2倍')).toBeInTheDocument()
    expect(screen.getByText('杠分')).toBeInTheDocument()
    expect(screen.getByText('+3')).toBeInTheDocument()
    expect(screen.getByText('-3')).toBeInTheDocument()
  })

  it('shows four seat hands and isolates the winning tile', () => {
    render(
      <RoundResultModal
        open
        result={{
          title: '本局结算',
          winnerLine: '你 · 自摸胡',
          deltas: [],
          totalScores: [],
          hands: [
            {
              seatLabel: '本家',
              nickname: '你',
              delta: 6,
              winner: true,
              melds: [['1万', '1万', '1万']],
              concealed: ['白'],
              winningTile: '5筒',
            },
            { seatLabel: '下家', nickname: '林叔', delta: -2, melds: [['3万', '1万', '2万']], concealed: ['东', '3条', '2筒', '1万'] },
            { seatLabel: '对家', nickname: '阿强', delta: -2, melds: [], concealed: ['3万'] },
            { seatLabel: '上家', nickname: '阿发', delta: -2, melds: [], concealed: ['4万'] },
          ],
        }}
      />,
    )

    const rows = document.querySelectorAll('.df-settle-hands li')
    expect(rows).toHaveLength(4)
    expect(rows[0]).toHaveTextContent('本家 你')
    expect(rows[0]).toHaveClass('is-winner')
    expect(rows[1]).toHaveTextContent('下家 林叔')
    expect(rows[2]).toHaveTextContent('对家 阿强')
    expect(rows[3]).toHaveTextContent('上家 阿发')
    expect(document.querySelector('.df-settle-win img')).toHaveAttribute('alt', '5筒')
    expect(document.querySelector('.df-settle-concealed img[alt="5筒"]')).not.toBeInTheDocument()
    const rightTiles = [...rows[1].querySelectorAll('.df-settle-concealed img')].map((img) => img.getAttribute('alt'))
    expect(rightTiles).toEqual(['1万', '2筒', '3条', '东'])
    const rightMeld = [...rows[1].querySelectorAll('.df-settle-meld img')].map((img) => img.getAttribute('alt'))
    expect(rightMeld).toEqual(['1万', '2万', '3万'])
  })

  it('renders pong and kong melds as tile faces for all players', async () => {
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

    await waitFor(() => {
      expect(mockedConnectRoomSocket).toHaveBeenCalledTimes(1)
    })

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
              phase: 'acting',
              networkStatus: '网络正常',
              phaseText: '当前阶段：出牌中',
              currentEvent: '当前事件：轮到阿杰出牌',
              opponents: [{ seatIndex: 1, nickname: '林叔', score: 4, online: true, melds: [['5条', '5条', '5条']] }],
              selfPlayer: { seatIndex: 0, nickname: '阿杰', score: 3, online: true, melds: [] },
              selfMelds: [['东', '东', '东', '东']],
              handTiles: ['1万', '2万'],
              latestDraw: '2万',
              selfActions: [
                { type: 'discard', label: '出牌', tile: '1W' },
                { type: 'discard', label: '出牌', tile: '2W' },
              ],
              centerDiscards: { top: [], left: [], right: [], bottom: [] },
              countdown: 8,
              timeoutAction: 'auto_discard',
            },
          }),
        }),
      )
    })

    expect(screen.getAllByAltText('5条')).toHaveLength(3)
    expect(screen.getAllByAltText('东')).toHaveLength(4)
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

    await waitFor(() => {
      expect(mockedConnectRoomSocket).toHaveBeenCalledTimes(1)
    })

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

    expect(document.querySelector('.df-phone .df-sheet')).toHaveTextContent('阿杰 · 自摸胡')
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

    expect(document.querySelector('.df-phone .df-sheet')).toHaveTextContent('本场结束')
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
    expect(screen.getByText('阿强')).toBeInTheDocument()
    expect(screen.getByText('1')).toBeInTheDocument()
    expect(screen.getByText('胡牌')).toBeInTheDocument()
    expect(screen.getByText('点炮')).toBeInTheDocument()
    expect(screen.getByText('胜局')).toBeInTheDocument()
  })

  it('shows reconnect overlay when socket is disconnected', () => {
    render(<ReconnectOverlay open />)
    expect(screen.getByText('正在重连')).toBeInTheDocument()
  })

  it('sends quick phrases and custom chat messages over websocket and displays bubbles', async () => {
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

    await waitFor(() => {
      expect(mockedConnectRoomSocket).toHaveBeenCalledTimes(1)
    })

    await act(async () => {
      socket.onopen?.()
      socket.onmessage?.(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'table.snapshot',
            data: {
              roomCode: '824613',
              roundIndex: 1,
              totalRounds: 8,
              remainingTiles: 42,
              phase: 'acting',
              phaseText: '当前阶段：出牌中',
              currentEvent: '当前事件：轮到阿杰出牌',
              opponents: [{ seatIndex: 1, nickname: '林叔', score: 0, online: true, melds: [] }],
              selfPlayer: { seatIndex: 0, nickname: '阿杰', score: 0, online: true, melds: [] },
              selfMelds: [],
              handTiles: ['1万', '2万'],
              latestDraw: '2万',
              selfActions: [{ type: 'discard', label: '出牌', tile: '2万' }],
              centerDiscards: { top: [], left: [], right: [], bottom: [] },
              countdown: 8,
            },
          }),
        }),
      )
    })

    fireEvent.click(screen.getByRole('button', { name: '打开聊天' }))
    fireEvent.click(screen.getByRole('button', { name: '碰走我的亮牌了！' }))

    expect(socket.send).toHaveBeenCalledWith(
      JSON.stringify({
        type: 'player.chat',
        data: { text: '碰走我的亮牌了！', quick: true },
      }),
    )

    fireEvent.click(screen.getByRole('button', { name: '打开聊天' }))
    fireEvent.change(screen.getByLabelText('聊天输入框'), { target: { value: '下家别老碰我牌啊' } })
    fireEvent.click(screen.getByRole('button', { name: '发送消息' }))

    expect(socket.send).toHaveBeenCalledWith(
      JSON.stringify({
        type: 'player.chat',
        data: { text: '下家别老碰我牌啊', quick: false },
      }),
    )

    await act(async () => {
      socket.onmessage?.(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'table.chat',
            data: {
              id: 'chat-1',
              roomCode: '824613',
              seatIndex: 1,
              nickname: '林叔',
              text: '碰什么碰！',
              quick: true,
              sentAt: '2026-12-18T03:45:00Z',
            },
          }),
        }),
      )
    })

    expect(screen.getByRole('status')).toHaveTextContent('碰什么碰！')
  })

  it('requires secondary confirmation before discarding hongzhong, displays 任意 wait, and renders 8 bird tiles in settlement', () => {
    render(
      <MemoryRouter initialEntries={['/room/888666/table']}>
        <TablePage
          state={{
            roomCode: '888666',
            joinCode: '888666',
            ruleSet: 'hongzhong',
            wildcardTile: '中',
            roundIndex: 1,
            totalRounds: 8,
            remainingTiles: 45,
            phase: 'acting',
            networkStatus: '网络正常',
            phaseText: '当前阶段：出牌中',
            currentEvent: '当前事件：轮到你出牌',
            opponents: [
              { seatIndex: 1, nickname: '林叔', score: 0, online: true, melds: [] },
              { seatIndex: 2, nickname: '阿强', score: 0, online: true, melds: [] },
              { seatIndex: 3, nickname: '阿发', score: 0, online: true, melds: [] },
            ],
            selfPlayer: { seatIndex: 0, nickname: '你', score: 0, online: true, melds: [], isCurrentTurn: true },
            selfMelds: [],
            handTiles: ['1万', '2万', '3万', '中', '4条', '5条', '6条', '7筒', '8筒', '9筒', '2筒', '2筒', '2筒', '5万'],
            latestDraw: '5万',
            selfActions: [
              { type: 'discard', label: '出牌', tile: '中' },
              { type: 'discard', label: '出牌', tile: '5W' },
            ],
            waits: [{ tile: '任意', multiplier: 1, reason: '任意', remaining: 40 }],
            centerDiscards: { top: [], left: [], right: [], bottom: [] },
            countdown: 20,
            roundResult: {
              title: '本局结算',
              winnerLine: '你 · 自摸胡',
              bonusTile: '1万',
              bonusTiles: ['1万', '2万', '5条', '3条', '9筒', '4筒', '中', '8万'],
              bonusHitTiles: ['1万', '5条', '9筒', '中'],
              bonusTileSource: 'fresh_deck',
              patternLabel: '无红中自摸',
              multiplierLabel: '2倍',
              deltas: [{ nickname: '你', delta: 30 }],
              totalScores: [{ nickname: '你', score: 30 }],
            },
          }}
        />
      </MemoryRouter>,
    )

    expect(screen.getAllByText('红中百变').length).toBeGreaterThan(0)
    const wildButton = screen.getByRole('button', { name: '中' })
    expect(wildButton).not.toHaveAttribute('aria-disabled')
    expect(wildButton).toHaveTextContent('赖')

    // First tap raises, second tap opens secondary confirmation dialog instead of discarding directly.
    fireEvent.click(wildButton)
    expect(screen.queryByRole('alertdialog', { name: '确认打出红中' })).not.toBeInTheDocument()
    fireEvent.click(wildButton)
    expect(screen.getByRole('alertdialog', { name: '确认打出红中' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: '取消保留' }))
    expect(screen.queryByRole('alertdialog', { name: '确认打出红中' })).not.toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: '听牌提示' }))
    expect(screen.getByText('任意')).toBeInTheDocument()

    expect(screen.getByText(/扎鸟 8 码 · 中 4 码（新牌）/)).toBeInTheDocument()
    expect(screen.getByText('牌型：无红中自摸')).toBeInTheDocument()
    expect(screen.getByText('倍数：2倍')).toBeInTheDocument()
  })

  it('shows tenpai indicator and live discard wait preview on 14-tile acting turn', () => {
    render(
      <MemoryRouter initialEntries={['/room/888666/table']}>
        <TablePage
          state={{
            roomCode: '888666',
            joinCode: '888666',
            ruleSet: 'hongzhong',
            wildcardTile: '中',
            roundIndex: 1,
            totalRounds: 8,
            remainingTiles: 45,
            phase: 'acting',
            networkStatus: '网络正常',
            phaseText: '当前阶段：出牌中',
            currentEvent: '当前事件：轮到你出牌',
            opponents: [],
            selfPlayer: { seatIndex: 0, nickname: '你', score: 0, online: true, melds: [], isCurrentTurn: true },
            selfMelds: [],
            handTiles: ['1万', '2万', '3万', '4条', '5条', '6条', '7筒', '8筒', '9筒', '2筒', '2筒', '2筒', '中', '9条'],
            latestDraw: '9条',
            selfActions: [{ type: 'discard', label: '出牌', tile: '9T' }],
            discardWaits: {
              '9条': [{ tile: '任意', multiplier: 1, reason: '任意', remaining: 40 }],
              '2筒': [
                { tile: '2条', multiplier: 2, reason: '无红中自摸', remaining: 3 },
                { tile: '4筒', multiplier: 2, reason: '无红中自摸', remaining: 2 },
              ],
            },
            centerDiscards: { top: [], left: [], right: [], bottom: [] },
            countdown: 25,
          }}
        />
      </MemoryRouter>,
    )

    const bulb = screen.getByRole('button', { name: '听牌提示' })
    expect(bulb).toBeEnabled()

    // Clicking the bulb opens the summary with real tile images (not plain text like "2条、4筒").
    fireEvent.click(bulb)
    const summaryHint = screen.getByRole('region', { name: '听牌' })
    expect(summaryHint.querySelector('img[alt="2条"]')).toBeTruthy()
    expect(summaryHint.querySelector('img[alt="4筒"]')).toBeTruthy()
    expect(summaryHint).not.toHaveTextContent('2条、4筒')

    const tile9T = screen.getByRole('button', { name: '9条' })
    expect(tile9T).toHaveTextContent('听')

    // First tap raises 9条 and immediately previews what you will hear after discarding it.
    fireEvent.click(tile9T)
    const hint = screen.getByRole('region', { name: '听牌' })
    expect(hint.querySelector('img[alt="9条"]')).toBeTruthy()
    expect(hint).toHaveTextContent('任意')
  })

  it('renders player level badges on table and EXP level-up rewards in settlement', () => {
    render(
      <MemoryRouter initialEntries={['/room/888666/table']}>
        <TablePage
          state={{
            roomCode: '888666',
            joinCode: '888666',
            roundIndex: 1,
            totalRounds: 8,
            remainingTiles: 40,
            phase: 'settling',
            networkStatus: '网络正常',
            phaseText: '当前阶段：结算中',
            currentEvent: '当前事件：你 · 自摸胡',
            opponents: [
              { seatIndex: 1, nickname: '林叔', score: -2, online: true, melds: [], level: 6, title: '红中批发商' },
            ],
            selfPlayer: { seatIndex: 0, nickname: '你', score: 2, online: true, melds: [], level: 10, title: '万物皆可胡' },
            selfMelds: [],
            handTiles: ['1万', '2万', '3万'],
            selfActions: [],
            centerDiscards: { top: [], left: [], right: [], bottom: [] },
            countdown: 0,
            roundResult: {
              title: '本局结算',
              winnerLine: '你 · 自摸胡',
              deltas: [{ nickname: '你', delta: 2 }],
              totalScores: [{ nickname: '你', score: 2 }],
              expRewards: [
                {
                  seatIndex: 0,
                  userId: 'u_0001',
                  nickname: '你',
                  gained: 2,
                  wonHu: true,
                  totalExp: 30,
                  levelBefore: 1,
                  levelAfter: 2,
                  titleAfter: '麻将绝缘体',
                  leveledUp: true,
                },
              ],
            },
          }}
        />
      </MemoryRouter>,
    )

    expect(screen.getByText('LV.10')).toBeInTheDocument()
    expect(screen.getByText('万物皆可胡')).toBeInTheDocument()
    expect(screen.getByText('LV.6')).toBeInTheDocument()
    expect(screen.getByText('+2 EXP（对局+1 · 胡牌+1）')).toBeInTheDocument()
    expect(screen.getByText('晋升！')).toBeInTheDocument()
  })

  it('shows only avatar, nickname, level and title when clicking an opponent on the table', () => {
    render(
      <MemoryRouter initialEntries={['/room/824613/table']}>
        <TablePage
          state={{
            roomCode: '824613',
            roundIndex: 1,
            totalRounds: 8,
            remainingTiles: 64,
            phase: 'acting',
            networkStatus: '网络正常',
            phaseText: '当前阶段：出牌阶段',
            currentEvent: '当前事件：轮到你出牌',
            opponents: [
              { seatIndex: 1, nickname: '林叔', avatar: 'avatar-2', score: -2, online: true, melds: [], level: 6, title: '红中批发商' },
            ],
            selfPlayer: { seatIndex: 0, nickname: '你', score: 2, online: true, melds: [], level: 3, title: '见牌就碰怪' },
            selfMelds: [],
            handTiles: ['1万', '2万', '3万'],
            selfActions: [],
            centerDiscards: { top: [], left: [], right: [], bottom: [] },
            countdown: 15,
          }}
        />
      </MemoryRouter>,
    )

    fireEvent.click(screen.getByLabelText('查看 林叔 信息'))
    const dialog = screen.getByRole('dialog', { name: '玩家信息' })
    expect(dialog).toHaveTextContent('林叔')
    expect(dialog).toHaveTextContent('LV.6')
    expect(dialog).toHaveTextContent('红中批发商')
    expect(dialog.querySelector('img[alt="林叔"]')).toBeInTheDocument()
    expect(dialog).not.toHaveTextContent('账号')
    expect(dialog).not.toHaveTextContent('EXP')
    expect(dialog).not.toHaveTextContent('-2')
  })

  it('shows room expired prompt with back-home button when reconnecting to a timed-out room', async () => {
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
    mockedProbeRoomStatus.mockResolvedValue('expired')

    renderTablePage()

    await waitFor(() => {
      expect(mockedConnectRoomSocket).toHaveBeenCalledTimes(1)
    })

    await act(async () => {
      socket.onclose?.()
    })

    expect(await screen.findByText('房间已超时')).toBeInTheDocument()
    expect(localStorage.getItem('maja.roomCode')).toBeNull()
    expect(screen.queryByRole('button', { name: '立即重连' })).not.toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: '返回主页' }))
    expect(mockedNavigate).toHaveBeenCalledWith('/')
  })

  it('lights up tenpai bulb with wait count without auto-popping when entering tenpai', async () => {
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

    await waitFor(() => {
      expect(mockedConnectRoomSocket).toHaveBeenCalledTimes(1)
    })

    // First snapshot: not in tenpai
    await act(async () => {
      socket.onopen?.()
      socket.onmessage?.(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'table.snapshot',
            data: {
              roomCode: '824613',
              roundIndex: 1,
              totalRounds: 8,
              remainingTiles: 40,
              phase: 'acting',
              phaseText: '当前阶段：出牌中',
              currentEvent: '当前事件：轮到阿杰出牌',
              opponents: [{ seatIndex: 1, nickname: '林叔', score: 0, online: true, melds: [] }],
              selfPlayer: { seatIndex: 0, nickname: '阿杰', score: 0, online: true, melds: [] },
              selfMelds: [],
              handTiles: ['1万', '2万', '3万'],
              selfActions: [],
              waits: [],
              centerDiscards: { top: [], left: [], right: [], bottom: [] },
              countdown: 20,
            },
          }),
        }),
      )
    })

    // Second snapshot: enters tenpai with 2 waits — should NOT auto-popup
    await act(async () => {
      socket.onmessage?.(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'table.snapshot',
            data: {
              roomCode: '824613',
              roundIndex: 1,
              totalRounds: 8,
              remainingTiles: 39,
              phase: 'acting',
              phaseText: '当前阶段：等待他家出牌',
              currentEvent: '当前事件：阿杰打出 9万',
              opponents: [{ seatIndex: 1, nickname: '林叔', score: 0, online: true, melds: [] }],
              selfPlayer: { seatIndex: 0, nickname: '阿杰', score: 0, online: true, melds: [] },
              selfMelds: [],
              handTiles: ['1万', '2万', '3万'],
              selfActions: [],
              waits: [
                { tile: '1万', multiplier: 1, remaining: 2 },
                { tile: '4万', multiplier: 1, remaining: 3 },
              ],
              centerDiscards: { top: [], left: [], right: [], bottom: ['9万'] },
              countdown: 0,
            },
          }),
        }),
      )
    })

    const bulb = screen.getByRole('button', { name: '听牌提示' })
    expect(bulb).toBeEnabled()
    expect(bulb).toHaveTextContent('听 2')
    expect(screen.queryByRole('region', { name: '听牌' })).not.toBeInTheDocument()

    // Manual open and close via close button
    fireEvent.click(bulb)
    expect(screen.getByRole('region', { name: '听牌' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: '收起听牌提示' }))
    expect(screen.queryByRole('region', { name: '听牌' })).not.toBeInTheDocument()
  })

  it('allows owner to finish match early on round settlement and propose continue vote on match summary', async () => {
    localStorage.setItem('maja.playerId', 'p1')
    localStorage.setItem('maja.playerToken', 'token-p1')
    localStorage.setItem('maja.roomCode', '824613')

    const socket = {
      close: vi.fn(),
      send: vi.fn(),
      onopen: null as (() => void) | null,
      onmessage: null as ((event: MessageEvent) => void) | null,
      onerror: null as (() => void) | null,
      onclose: null as (() => void) | null,
    }
    mockedConnectRoomSocket.mockReturnValue(socket)
    mockedFinishMatchEarly.mockResolvedValue({
      endedEarly: true,
      completedRounds: 2,
      totalRounds: 8,
      rankings: [
        { rank: 1, nickname: '阿杰', score: 6, huCount: 2, discardLossCount: 0, winRounds: 2 },
        { rank: 2, nickname: '林叔', score: -6, huCount: 0, discardLossCount: 2, winRounds: 0 },
      ],
    })
    mockedProposeContinue.mockResolvedValue({
      voteId: 'cv-1',
      roomCode: '824613',
      proposerSeat: 0,
      proposerName: '阿杰',
      addedRounds: 16,
      status: 'pending',
      requiredSeats: [0, 1],
      decisions: { '0': 'agree' },
    })

    renderTablePage()
    await waitFor(() => {
      expect(mockedConnectRoomSocket).toHaveBeenCalledTimes(1)
    })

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
              remainingTiles: 18,
              phase: 'settling',
              phaseText: '当前阶段：本局结算',
              currentEvent: '阿杰自摸胡',
              opponents: [{ seatIndex: 1, nickname: '林叔', score: -6, online: true, melds: [] }],
              selfPlayer: { seatIndex: 0, nickname: '阿杰', owner: true, score: 6, online: true, melds: [] },
              selfMelds: [],
              handTiles: ['1万', '2万', '3万'],
              selfActions: [],
              centerDiscards: { top: [], left: [], right: [], bottom: [] },
              countdown: 0,
              roundResult: {
                title: '本局结算',
                winnerLine: '阿杰 · 自摸胡',
                deltas: [
                  { nickname: '阿杰', delta: 4 },
                  { nickname: '林叔', delta: -4 },
                ],
                totalScores: [
                  { nickname: '阿杰', score: 6 },
                  { nickname: '林叔', score: -6 },
                ],
              },
            },
          }),
        }),
      )
    })

    fireEvent.click(screen.getByRole('button', { name: '解散房间' }))
    expect(screen.getByRole('alertdialog', { name: '确认提前解散房间' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: '确认解散并结算' }))

    await waitFor(() => {
      expect(mockedFinishMatchEarly).toHaveBeenCalledWith('824613', 'token-p1')
    })
    expect(await screen.findByText('房间已解散 · 本场结束')).toBeInTheDocument()
    expect(screen.getByText(/共完成 2\/8 局/)).toBeInTheDocument()

    // Owner proposes +16 rounds continue directly from early-dismissed summary
    fireEvent.click(screen.getByRole('button', { name: '+16 局' }))
    fireEvent.click(screen.getByRole('button', { name: '发起续局（+16 局）' }))

    await waitFor(() => {
      expect(mockedProposeContinue).toHaveBeenCalledWith('824613', 'token-p1', 16)
    })
    expect(await screen.findByText(/阿杰 发起续局：再续 \+16 局/)).toBeInTheDocument()
    expect(screen.getByText('已确认 1/2')).toBeInTheDocument()
  })

  it('allows non-owner to agree to a pending continue vote and resumes table on new snapshot', async () => {
    localStorage.setItem('maja.playerId', 'p2')
    localStorage.setItem('maja.playerToken', 'token-p2')
    localStorage.setItem('maja.roomCode', '824613')

    const socket = {
      close: vi.fn(),
      send: vi.fn(),
      onopen: null as (() => void) | null,
      onmessage: null as ((event: MessageEvent) => void) | null,
      onerror: null as (() => void) | null,
      onclose: null as (() => void) | null,
    }
    mockedConnectRoomSocket.mockReturnValue(socket)
    mockedRespondContinue.mockResolvedValue({
      voteId: 'cv-2',
      roomCode: '824613',
      proposerSeat: 0,
      proposerName: '阿杰',
      addedRounds: 8,
      status: 'approved',
      requiredSeats: [0, 1],
      decisions: { '0': 'agree', '1': 'agree' },
    })

    renderTablePage()
    await waitFor(() => {
      expect(mockedConnectRoomSocket).toHaveBeenCalledTimes(1)
    })

    await act(async () => {
      socket.onopen?.()
      socket.onmessage?.(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'room.snapshot',
            data: {
              id: 'r1',
              roomCode: '824613',
              ownerPlayerId: 'p1',
              totalRounds: 8,
              currentRound: 8,
              status: 'finished',
              seats: [
                { seatIndex: 0, playerId: 'p1', nickname: '阿杰', online: true, owner: true },
                { seatIndex: 1, playerId: 'p2', nickname: '林叔', online: true, owner: false },
              ],
            },
          }),
        }),
      )
      socket.onmessage?.(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'match.summary',
            data: {
              roomCode: '824613',
              summary: {
                completedRounds: 8,
                totalRounds: 8,
                rankings: [
                  { rank: 1, nickname: '阿杰', score: 12, huCount: 4, discardLossCount: 1, winRounds: 4 },
                  { rank: 2, nickname: '林叔', score: -12, huCount: 2, discardLossCount: 3, winRounds: 2 },
                ],
              },
            },
          }),
        }),
      )
      socket.onmessage?.(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'room.continue_vote',
            data: {
              voteId: 'cv-2',
              roomCode: '824613',
              proposerSeat: 0,
              proposerName: '阿杰',
              addedRounds: 8,
              status: 'pending',
              requiredSeats: [0, 1],
              decisions: { '0': 'agree' },
            },
          }),
        }),
      )
    })

    expect(screen.getByText(/阿杰 发起续局：再续 \+8 局/)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /发起续局/ })).not.toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: '同意续局' }))
    await waitFor(() => {
      expect(mockedRespondContinue).toHaveBeenCalledWith('824613', 'token-p2', 'cv-2', 'agree')
    })

    act(() => {
      socket.onmessage?.(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'table.snapshot',
            data: {
              roomCode: '824613',
              roundIndex: 9,
              totalRounds: 16,
              remainingTiles: 70,
              phase: 'acting',
              phaseText: '当前阶段：出牌中',
              currentEvent: '第 9 局开始',
              opponents: [{ seatIndex: 0, nickname: '阿杰', owner: true, score: 12, online: true, melds: [] }],
              selfPlayer: { seatIndex: 1, nickname: '林叔', owner: false, score: -12, online: true, melds: [] },
              selfMelds: [],
              handTiles: ['1万', '2万', '3万'],
              selfActions: [],
              centerDiscards: { top: [], left: [], right: [], bottom: [] },
              countdown: 30,
            },
          }),
        }),
      )
    })

    expect(screen.queryByText('本场结束')).not.toBeInTheDocument()
    expect(screen.getAllByText('9/16局').length).toBeGreaterThan(0)
  })
})
