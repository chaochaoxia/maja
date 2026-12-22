import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { StrictMode } from 'react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { WaitingRoomPage } from '../pages/WaitingRoomPage'

const roomSnapshot = {
  id: 'room-1',
  roomCode: '824613',
  ownerPlayerId: 'p1',
  totalRounds: 8,
  currentRound: 0,
  status: 'waiting',
  seats: [
    { index: 0, playerId: 'p1', nickname: '阿杰', online: true, owner: true },
    { index: 1, playerId: 'p2', nickname: '林叔', online: true },
    { index: 2, online: false },
    { index: 3, online: false },
  ],
}

const mockedNavigate = vi.fn()
const mockedGetRoom = vi.fn()
const mockedStartMatch = vi.fn()
const mockedLeaveRoom = vi.fn()
const mockedDismissRoom = vi.fn()
const mockedSelectSeat = vi.fn()
const mockedSelectAvatar = vi.fn()
const mockedTransferOwner = vi.fn()
const mockedConnectRoomSocket = vi.fn()

vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual<typeof import('react-router-dom')>('react-router-dom')
  return {
    ...actual,
    useNavigate: () => mockedNavigate,
  }
})

vi.mock('../lib/api', () => ({
  getRoom: (...args: unknown[]) => mockedGetRoom(...args),
  startMatch: (...args: unknown[]) => mockedStartMatch(...args),
  leaveRoom: (...args: unknown[]) => mockedLeaveRoom(...args),
  dismissRoom: (...args: unknown[]) => mockedDismissRoom(...args),
  selectSeat: (...args: unknown[]) => mockedSelectSeat(...args),
  selectAvatar: (...args: unknown[]) => mockedSelectAvatar(...args),
  transferOwner: (...args: unknown[]) => mockedTransferOwner(...args),
}))

vi.mock('../lib/ws', () => ({
  connectRoomSocket: (...args: unknown[]) => mockedConnectRoomSocket(...args),
}))

describe('WaitingRoomPage', () => {
  beforeEach(() => {
    mockedNavigate.mockReset()
    mockedGetRoom.mockReset()
    mockedStartMatch.mockReset()
    mockedLeaveRoom.mockReset()
    mockedDismissRoom.mockReset()
    mockedSelectSeat.mockReset()
    mockedSelectAvatar.mockReset()
    mockedConnectRoomSocket.mockReset()
    localStorage.clear()
  })

  it('renders room snapshot from API and keeps start disabled for non-owner session', async () => {
    mockedGetRoom.mockResolvedValue({
      id: 'room-1',
      roomCode: '824613',
      ownerPlayerId: 'p1',
      totalRounds: 8,
      currentRound: 0,
      status: 'waiting',
      seats: [
        { index: 0, playerId: 'p1', nickname: '玩家一', online: true, owner: true },
        { index: 1, playerId: 'p2', nickname: '林叔', online: true },
        { index: 2, online: false },
        { index: 3, online: false },
      ],
    })
    localStorage.setItem('maja.playerId', 'p2')
    localStorage.setItem('maja.playerToken', 'token-p2')
    localStorage.setItem('maja.roomCode', '824613')
    mockedConnectRoomSocket.mockReturnValue({
      close: vi.fn(),
      onmessage: null,
      onerror: null,
    })

    render(
      <MemoryRouter initialEntries={['/room/824613/waiting']}>
        <Routes>
          <Route path="/room/:roomCode/waiting" element={<WaitingRoomPage />} />
        </Routes>
      </MemoryRouter>,
    )

    await waitFor(() => {
      expect(mockedGetRoom).toHaveBeenCalledWith('824613')
    })
    expect(await screen.findByText('房号 824613')).toBeInTheDocument()
    expect(screen.getByText('2-4 人可开局')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '开始对局' })).toBeDisabled()
    expect(mockedConnectRoomSocket).toHaveBeenCalledWith('824613', 'token-p2')
  })

  it('keeps the same websocket connection after room data rerender', async () => {
    mockedGetRoom.mockResolvedValue({
      id: 'room-1',
      roomCode: '824613',
      ownerPlayerId: 'p1',
      totalRounds: 8,
      currentRound: 0,
      status: 'waiting',
      seats: [
        { index: 0, playerId: 'p1', nickname: '阿杰', online: true, owner: true },
        { index: 1, playerId: 'p2', nickname: '林叔', online: true },
        { index: 2, online: false },
        { index: 3, online: false },
      ],
    })
    localStorage.setItem('maja.playerId', 'p2')
    localStorage.setItem('maja.playerToken', 'token-p2')
    localStorage.setItem('maja.roomCode', '824613')

    const firstSocket = {
      close: vi.fn(),
      onmessage: null as ((event: MessageEvent<string>) => void) | null,
      onerror: null as (() => void) | null,
    }
    const secondSocket = {
      close: vi.fn(),
      onmessage: null as ((event: MessageEvent<string>) => void) | null,
      onerror: null as (() => void) | null,
    }
    mockedConnectRoomSocket.mockReturnValueOnce(firstSocket).mockReturnValueOnce(secondSocket)

    render(
      <MemoryRouter initialEntries={['/room/824613/waiting']}>
        <Routes>
          <Route path="/room/:roomCode/waiting" element={<WaitingRoomPage />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(await screen.findByText('房主：阿杰')).toBeInTheDocument()
    expect(mockedConnectRoomSocket).toHaveBeenCalledTimes(1)
    expect(firstSocket.close).not.toHaveBeenCalled()
  })

  it('creates the websocket only once during initial StrictMode mount', async () => {
    mockedGetRoom.mockResolvedValue(roomSnapshot)
    localStorage.setItem('maja.playerId', 'p2')
    localStorage.setItem('maja.playerToken', 'token-p2')
    localStorage.setItem('maja.roomCode', '824613')
    mockedConnectRoomSocket.mockImplementation(() => ({
      close: vi.fn(),
      onmessage: null,
      onerror: null,
    }))

    render(
      <StrictMode>
        <MemoryRouter initialEntries={['/room/824613/waiting']}>
          <Routes>
            <Route path="/room/:roomCode/waiting" element={<WaitingRoomPage />} />
          </Routes>
        </MemoryRouter>
      </StrictMode>,
    )

    expect(await screen.findByText('房主：阿杰')).toBeInTheDocument()
    await waitFor(() => {
      expect(mockedConnectRoomSocket).toHaveBeenCalledTimes(1)
    })
  })

  it('enables start button for owner session when at least two players are seated', async () => {
    mockedGetRoom.mockResolvedValue({
      id: 'room-1',
      roomCode: '824613',
      ownerPlayerId: 'p1',
      totalRounds: 8,
      currentRound: 0,
      status: 'waiting',
      seats: [
        { index: 0, playerId: 'p1', nickname: '阿杰', online: true, owner: true },
        { index: 1, playerId: 'p2', nickname: '林叔', online: true },
        { index: 2, online: false },
        { index: 3, online: false },
      ],
    })
    localStorage.setItem('maja.playerId', 'p1')
    localStorage.setItem('maja.playerToken', 'token-p1')
    localStorage.setItem('maja.roomCode', '824613')
    mockedConnectRoomSocket.mockReturnValue({
      close: vi.fn(),
      onmessage: null,
      onerror: null,
    })

    render(
      <MemoryRouter initialEntries={['/room/824613/waiting']}>
        <Routes>
          <Route path="/room/:roomCode/waiting" element={<WaitingRoomPage />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(await screen.findByText('房主：阿杰')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '开始对局' })).toBeEnabled()
  })

  it('starts match when owner clicks start', async () => {
    mockedGetRoom.mockResolvedValue({
      id: 'room-1',
      roomCode: '824613',
      ownerPlayerId: 'p1',
      totalRounds: 8,
      currentRound: 0,
      status: 'waiting',
      seats: [
        { index: 0, playerId: 'p1', nickname: '阿杰', online: true, owner: true },
        { index: 1, playerId: 'p2', nickname: '林叔', online: true },
        { index: 2, online: false },
        { index: 3, online: false },
      ],
    })
    mockedStartMatch.mockResolvedValue({
      id: 'room-1',
      roomCode: '824613',
      ownerPlayerId: 'p1',
      totalRounds: 8,
      currentRound: 1,
      status: 'playing',
      seats: [
        { index: 0, playerId: 'p1', nickname: '阿杰', online: true, owner: true },
        { index: 1, playerId: 'p2', nickname: '林叔', online: true },
        { index: 2, online: false },
        { index: 3, online: false },
      ],
    })
    localStorage.setItem('maja.playerId', 'p1')
    localStorage.setItem('maja.playerToken', 'token-p1')
    localStorage.setItem('maja.roomCode', '824613')
    mockedConnectRoomSocket.mockReturnValue({
      close: vi.fn(),
      onmessage: null,
      onerror: null,
    })

    render(
      <MemoryRouter initialEntries={['/room/824613/waiting']}>
        <Routes>
          <Route path="/room/:roomCode/waiting" element={<WaitingRoomPage />} />
        </Routes>
      </MemoryRouter>,
    )

    await screen.findByText('房主：阿杰')
    fireEvent.click(screen.getByRole('button', { name: '开始对局' }))

    await waitFor(() => {
      expect(mockedStartMatch).toHaveBeenCalledWith('824613', 'token-p1')
    })
  })

  it('leaves room and clears session when player clicks leave', async () => {
    mockedGetRoom.mockResolvedValue({
      id: 'room-1',
      roomCode: '824613',
      ownerPlayerId: 'p1',
      totalRounds: 8,
      currentRound: 0,
      status: 'waiting',
      seats: [
        { index: 0, playerId: 'p1', nickname: '阿杰', online: true, owner: true },
        { index: 1, playerId: 'p2', nickname: '林叔', online: true },
        { index: 2, online: false },
        { index: 3, online: false },
      ],
    })
    mockedLeaveRoom.mockResolvedValue({
      id: 'room-1',
      roomCode: '824613',
      ownerPlayerId: 'p1',
      totalRounds: 8,
      currentRound: 0,
      status: 'waiting',
      seats: [{ index: 0, playerId: 'p1', nickname: '阿杰', online: true, owner: true }],
    })
    localStorage.setItem('maja.playerId', 'p2')
    localStorage.setItem('maja.playerToken', 'token-p2')
    localStorage.setItem('maja.roomCode', '824613')
    mockedConnectRoomSocket.mockReturnValue({
      close: vi.fn(),
      onmessage: null,
      onerror: null,
    })

    render(
      <MemoryRouter initialEntries={['/room/824613/waiting']}>
        <Routes>
          <Route path="/room/:roomCode/waiting" element={<WaitingRoomPage />} />
        </Routes>
      </MemoryRouter>,
    )

    await screen.findByText('房号 824613')
    fireEvent.click(screen.getByRole('button', { name: '离开房间' }))

    await waitFor(() => {
      expect(mockedLeaveRoom).toHaveBeenCalledWith('824613', 'token-p2')
      expect(mockedNavigate).toHaveBeenCalledWith('/')
    })
    expect(localStorage.getItem('maja.playerId')).toBeNull()
  })

  it('dismisses room for owner and clears session', async () => {
    mockedGetRoom.mockResolvedValue({
      id: 'room-1',
      roomCode: '824613',
      ownerPlayerId: 'p1',
      totalRounds: 8,
      currentRound: 0,
      status: 'waiting',
      seats: [
        { index: 0, playerId: 'p1', nickname: '阿杰', online: true, owner: true },
        { index: 1, playerId: 'p2', nickname: '林叔', online: true },
        { index: 2, online: false },
        { index: 3, online: false },
      ],
    })
    mockedDismissRoom.mockResolvedValue(undefined)
    localStorage.setItem('maja.playerId', 'p1')
    localStorage.setItem('maja.playerToken', 'token-p1')
    localStorage.setItem('maja.roomCode', '824613')
    mockedConnectRoomSocket.mockReturnValue({
      close: vi.fn(),
      onmessage: null,
      onerror: null,
    })

    render(
      <MemoryRouter initialEntries={['/room/824613/waiting']}>
        <Routes>
          <Route path="/room/:roomCode/waiting" element={<WaitingRoomPage />} />
        </Routes>
      </MemoryRouter>,
    )

    await screen.findByText('房主：阿杰')
    fireEvent.click(screen.getByRole('button', { name: '解散房间' }))

    await waitFor(() => {
      expect(mockedDismissRoom).toHaveBeenCalledWith('824613', 'token-p1')
      expect(mockedNavigate).toHaveBeenCalledWith('/')
    })
    expect(localStorage.getItem('maja.playerToken')).toBeNull()
  })

  it('navigates to table when room.match_started arrives', async () => {
    mockedGetRoom.mockResolvedValue({
      id: 'room-1',
      roomCode: '824613',
      ownerPlayerId: 'p1',
      totalRounds: 8,
      currentRound: 0,
      status: 'waiting',
      seats: [
        { index: 0, playerId: 'p1', nickname: '阿杰', online: true, owner: true },
        { index: 1, playerId: 'p2', nickname: '林叔', online: true },
        { index: 2, online: false },
        { index: 3, online: false },
      ],
    })
    localStorage.setItem('maja.playerId', 'p1')
    localStorage.setItem('maja.playerToken', 'token-p1')
    localStorage.setItem('maja.roomCode', '824613')

    const socket = {
      close: vi.fn(),
      onmessage: null as ((event: MessageEvent<string>) => void) | null,
      onerror: null as (() => void) | null,
    }
    mockedConnectRoomSocket.mockReturnValue(socket)

    render(
      <MemoryRouter initialEntries={['/room/824613/waiting']}>
        <Routes>
          <Route path="/room/:roomCode/waiting" element={<WaitingRoomPage />} />
        </Routes>
      </MemoryRouter>,
    )

    await screen.findByText('房号 824613')

    await act(async () => {
      socket.onmessage?.(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'room.match_started',
            data: {
              id: 'room-1',
              roomCode: '824613',
              ownerPlayerId: 'p1',
              totalRounds: 8,
              currentRound: 1,
              status: 'playing',
              seats: [
                { index: 0, playerId: 'p1', nickname: '阿杰', online: true, owner: true },
                { index: 1, playerId: 'p2', nickname: '林叔', online: true },
                { index: 2, online: false },
                { index: 3, online: false },
              ],
            },
          }),
        }),
      )
    })

    await waitFor(() => {
      expect(mockedNavigate).toHaveBeenCalledWith('/room/824613/table')
    })
  })

  it('allows selecting an empty seat and switching to any avatar without per-room uniqueness lock', async () => {
    mockedGetRoom.mockResolvedValue({
      id: 'room-1',
      roomCode: '824613',
      ownerPlayerId: 'p1',
      totalRounds: 8,
      currentRound: 0,
      status: 'waiting',
      seats: [
        { index: 0, seatIndex: 0, playerId: 'p1', userId: 'u_1', nickname: '阿杰', avatar: 'avatar-1', level: 8, title: '发牌机亲戚', online: true, owner: true },
        { index: 1, seatIndex: 1, playerId: 'p2', nickname: '林叔', avatar: 'avatar-3', online: true },
        { index: 2, seatIndex: 2, online: false },
        { index: 3, seatIndex: 3, online: false },
      ],
    })
    mockedSelectSeat.mockResolvedValue({
      id: 'room-1',
      roomCode: '824613',
      ownerPlayerId: 'p1',
      totalRounds: 8,
      currentRound: 0,
      status: 'waiting',
      seats: [
        { index: 0, seatIndex: 0, playerId: 'p1', userId: 'u_1', nickname: '阿杰', avatar: 'avatar-1', level: 8, title: '发牌机亲戚', online: true, owner: true },
        { index: 1, seatIndex: 1, online: false },
        { index: 2, seatIndex: 2, online: false },
        { index: 3, seatIndex: 3, playerId: 'p2', nickname: '林叔', avatar: 'avatar-3', online: true },
      ],
    })
    mockedSelectAvatar.mockResolvedValue({
      id: 'room-1',
      roomCode: '824613',
      ownerPlayerId: 'p1',
      totalRounds: 8,
      currentRound: 0,
      status: 'waiting',
      seats: [
        { index: 0, seatIndex: 0, playerId: 'p1', userId: 'u_1', nickname: '阿杰', avatar: 'avatar-1', level: 8, title: '发牌机亲戚', online: true, owner: true },
        { index: 1, seatIndex: 1, online: false },
        { index: 2, seatIndex: 2, online: false },
        { index: 3, seatIndex: 3, playerId: 'p2', nickname: '林叔', avatar: 'avatar-1', online: true },
      ],
    })
    localStorage.setItem('maja.playerId', 'p2')
    localStorage.setItem('maja.playerToken', 'token-p2')
    localStorage.setItem('maja.roomCode', '824613')
    mockedConnectRoomSocket.mockReturnValue({
      close: vi.fn(),
      onmessage: null,
      onerror: null,
    })

    render(
      <MemoryRouter initialEntries={['/room/824613/waiting']}>
        <Routes>
          <Route path="/room/:roomCode/waiting" element={<WaitingRoomPage />} />
        </Routes>
      </MemoryRouter>,
    )

    await screen.findByText('房主：阿杰')
    expect(screen.getByText('LV.8')).toBeInTheDocument()
    expect(screen.getByText('发牌机亲戚')).toBeInTheDocument()

    // Click empty seat 4 ("坐到座位 4")
    fireEvent.click(screen.getByRole('button', { name: '坐到座位 4' }))
    await waitFor(() => {
      expect(mockedSelectSeat).toHaveBeenCalledWith('824613', 'token-p2', 3)
    })

    // Avatar-1 is also selectable (no per-room uniqueness lock)
    const duckBtn = screen.getByRole('button', { name: '呆头鸭' })
    expect(duckBtn).toBeEnabled()
    fireEvent.click(duckBtn)
    await waitFor(() => {
      expect(mockedSelectAvatar).toHaveBeenCalledWith('824613', 'token-p2', 'avatar-1')
    })
  })

  it('shows only avatar, nickname, level and title when inspecting another player in waiting room', async () => {
    mockedGetRoom.mockResolvedValue({
      id: 'room-1',
      roomCode: '824613',
      ownerPlayerId: 'p1',
      totalRounds: 8,
      currentRound: 0,
      status: 'waiting',
      seats: [
        {
          index: 0,
          seatIndex: 0,
          playerId: 'p1',
          userId: 'u_1',
          nickname: '阿杰',
          avatar: 'avatar-1',
          level: 8,
          title: '发牌机亲戚',
          online: true,
          owner: true,
        },
        {
          index: 1,
          seatIndex: 1,
          playerId: 'p2',
          nickname: '林叔',
          avatar: 'avatar-3',
          online: true,
        },
        { index: 2, seatIndex: 2, online: false },
        { index: 3, seatIndex: 3, online: false },
      ],
    })
    localStorage.setItem('maja.playerId', 'p2')
    localStorage.setItem('maja.playerToken', 'token-p2')
    localStorage.setItem('maja.roomCode', '824613')
    mockedConnectRoomSocket.mockReturnValue({
      close: vi.fn(),
      onmessage: null,
      onerror: null,
    })

    render(
      <MemoryRouter initialEntries={['/room/824613/waiting']}>
        <Routes>
          <Route path="/room/:roomCode/waiting" element={<WaitingRoomPage />} />
        </Routes>
      </MemoryRouter>,
    )

    await screen.findByText('房主：阿杰')

    fireEvent.click(screen.getByLabelText('查看 阿杰 信息'))
    const dialog = screen.getByRole('dialog', { name: '玩家信息' })
    expect(dialog).toHaveTextContent('阿杰')
    expect(dialog).toHaveTextContent('LV.8')
    expect(dialog).toHaveTextContent('发牌机亲戚')
    expect(dialog.querySelector('img[alt="阿杰"]')).toBeInTheDocument()
    expect(dialog).not.toHaveTextContent('账号')
    expect(dialog).not.toHaveTextContent('EXP')
    expect(dialog).not.toHaveTextContent('修改密码')
    expect(dialog).not.toHaveTextContent('在线')
    expect(dialog).not.toHaveTextContent('房主')

    fireEvent.click(screen.getByRole('button', { name: '关闭玩家信息' }))
    expect(screen.queryByRole('dialog', { name: '玩家信息' })).not.toBeInTheDocument()
  })

  it('shows room expired modal with back-home button when reopening a timed-out waiting room', async () => {
    mockedGetRoom.mockRejectedValue(new Error('room not found'))
    localStorage.setItem('maja.playerId', 'p2')
    localStorage.setItem('maja.playerToken', 'token-p2')
    localStorage.setItem('maja.roomCode', '824613')
    mockedConnectRoomSocket.mockReturnValue({
      close: vi.fn(),
      onmessage: null,
      onerror: null,
      onclose: null,
    })

    render(
      <MemoryRouter initialEntries={['/room/824613/waiting']}>
        <Routes>
          <Route path="/room/:roomCode/waiting" element={<WaitingRoomPage />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(await screen.findByText('房间已超时')).toBeInTheDocument()
    expect(localStorage.getItem('maja.roomCode')).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: '返回主页' }))
    expect(mockedNavigate).toHaveBeenCalledWith('/')
  })

  it('allows owner to transfer room ownership to another seated player with confirmation', async () => {
    mockedGetRoom.mockResolvedValue(roomSnapshot)
    mockedTransferOwner.mockResolvedValue({
      ...roomSnapshot,
      ownerPlayerId: 'p2',
      seats: [
        { index: 0, playerId: 'p1', nickname: '阿杰', online: true, owner: false },
        { index: 1, playerId: 'p2', nickname: '林叔', online: true, owner: true },
        { index: 2, online: false },
        { index: 3, online: false },
      ],
    })
    localStorage.setItem('maja.playerId', 'p1')
    localStorage.setItem('maja.playerToken', 'token-p1')
    localStorage.setItem('maja.roomCode', '824613')
    mockedConnectRoomSocket.mockReturnValue({
      close: vi.fn(),
      onmessage: null,
      onerror: null,
      onclose: null,
    })

    render(
      <MemoryRouter initialEntries={['/room/824613/waiting']}>
        <Routes>
          <Route path="/room/:roomCode/waiting" element={<WaitingRoomPage />} />
        </Routes>
      </MemoryRouter>,
    )

    await screen.findByText('房主：阿杰')
    fireEvent.click(screen.getByRole('button', { name: '转让房主给 林叔' }))
    expect(screen.getByRole('alertdialog', { name: '确认转让房主' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: '确认转让' }))

    await waitFor(() => {
      expect(mockedTransferOwner).toHaveBeenCalledWith('824613', 'token-p1', 1)
    })
    expect(await screen.findByText('房主：林叔')).toBeInTheDocument()
  })
})
