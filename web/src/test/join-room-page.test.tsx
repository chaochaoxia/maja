import '@testing-library/jest-dom'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { JoinRoomPage } from '../pages/JoinRoomPage'

const mockedNavigate = vi.fn()
const mockedCreateRoom = vi.fn()
const mockedJoinRoom = vi.fn()

vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual<typeof import('react-router-dom')>('react-router-dom')
  return {
    ...actual,
    useNavigate: () => mockedNavigate,
  }
})

vi.mock('../lib/api', () => ({
  createRoom: (...args: unknown[]) => mockedCreateRoom(...args),
  joinRoom: (...args: unknown[]) => mockedJoinRoom(...args),
}))

describe('JoinRoomPage', () => {
  beforeEach(() => {
    mockedNavigate.mockReset()
    mockedCreateRoom.mockReset()
    mockedJoinRoom.mockReset()
    localStorage.clear()
  })

  it('renders room code and nickname inputs', () => {
    render(
      <MemoryRouter>
        <JoinRoomPage />
      </MemoryRouter>,
    )

    expect(screen.getByLabelText('昵称')).toHaveValue('')
    expect(screen.queryByLabelText('房号')).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: '加入房间' }))
    expect(screen.getByLabelText('房号')).toHaveValue('')
  })

  it('calls join API and stores real session on success', async () => {
    mockedJoinRoom.mockResolvedValue({
      room: { roomCode: '900001' },
      playerToken: 'token-p_002',
      playerId: 'p_002',
    })

    render(
      <MemoryRouter>
        <JoinRoomPage />
      </MemoryRouter>,
    )

    fireEvent.change(screen.getByLabelText('昵称'), { target: { value: '阿强' } })
    fireEvent.click(screen.getByRole('button', { name: '加入房间' }))
    fireEvent.change(screen.getByLabelText('房号'), { target: { value: '900001' } })
    fireEvent.click(screen.getByRole('button', { name: '加入' }))

    await waitFor(() => {
      expect(mockedJoinRoom).toHaveBeenCalledWith({ roomCode: '900001', nickname: '阿强' })
    })
    expect(localStorage.getItem('maja.playerId')).toBe('p_002')
    expect(localStorage.getItem('maja.playerToken')).toBe('token-p_002')
    expect(localStorage.getItem('maja.roomCode')).toBe('900001')
    expect(mockedNavigate).toHaveBeenCalledWith('/room/900001/waiting')
  })

  it('shows join error and does not navigate on failure', async () => {
    mockedJoinRoom.mockRejectedValue(new Error('room already started'))

    render(
      <MemoryRouter>
        <JoinRoomPage />
      </MemoryRouter>,
    )

    fireEvent.change(screen.getByLabelText('昵称'), { target: { value: '阿强' } })
    fireEvent.click(screen.getByRole('button', { name: '加入房间' }))
    fireEvent.change(screen.getByLabelText('房号'), { target: { value: '824613' } })
    fireEvent.click(screen.getByRole('button', { name: '加入' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('room already started')
    expect(mockedNavigate).not.toHaveBeenCalled()
  })

  it('calls create API and stores real session on success', async () => {
    mockedCreateRoom.mockResolvedValue({
      room: { roomCode: '900002' },
      playerToken: 'token-p_001',
      playerId: 'p_001',
    })

    render(
      <MemoryRouter>
        <JoinRoomPage />
      </MemoryRouter>,
    )

    fireEvent.change(screen.getByLabelText('昵称'), { target: { value: '阿杰' } })
    fireEvent.click(screen.getByRole('button', { name: '创建房间' }))

    await waitFor(() => {
      expect(mockedCreateRoom).toHaveBeenCalledWith({ nickname: '阿杰', totalRounds: 8 })
    })
    expect(localStorage.getItem('maja.playerId')).toBe('p_001')
    expect(localStorage.getItem('maja.playerToken')).toBe('token-p_001')
    expect(localStorage.getItem('maja.roomCode')).toBe('900002')
    expect(mockedNavigate).toHaveBeenCalledWith('/room/900002/waiting', {
      state: {
        createdRoom: true,
        totalRounds: 8,
        nickname: '阿杰',
      },
    })
  })

  it('sends selected avatar when user picks one before creating room', async () => {
    mockedCreateRoom.mockResolvedValue({
      room: { roomCode: '900003' },
      playerToken: 'token-p_003',
      playerId: 'p_003',
    })

    render(
      <MemoryRouter>
        <JoinRoomPage />
      </MemoryRouter>,
    )

    fireEvent.change(screen.getByLabelText('昵称'), { target: { value: '阿杰' } })
    fireEvent.click(screen.getByRole('button', { name: '发财蛙' }))
    fireEvent.click(screen.getByRole('button', { name: '创建房间' }))

    await waitFor(() => {
      expect(mockedCreateRoom).toHaveBeenCalledWith({ nickname: '阿杰', totalRounds: 8, avatar: 'avatar-3' })
    })
  })

  it('sends hongzhong ruleSet when user selects 红中百变 before creating room', async () => {
    mockedCreateRoom.mockResolvedValue({
      room: { roomCode: '900004', ruleSet: 'hongzhong' },
      playerToken: 'token-p_004',
      playerId: 'p_004',
    })

    render(
      <MemoryRouter>
        <JoinRoomPage />
      </MemoryRouter>,
    )

    fireEvent.change(screen.getByLabelText('昵称'), { target: { value: '阿杰' } })
    fireEvent.click(screen.getByRole('button', { name: /红中百变/ }))
    fireEvent.click(screen.getByRole('button', { name: '创建房间' }))

    await waitFor(() => {
      expect(mockedCreateRoom).toHaveBeenCalledWith({ nickname: '阿杰', totalRounds: 8, ruleSet: 'hongzhong' })
    })
  })
})
