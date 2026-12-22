import '@testing-library/jest-dom'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { writeAuthSession, writeGuestIdentity } from '../app/auth-context'
import { JoinRoomPage } from '../pages/JoinRoomPage'
import { WelcomePage } from '../pages/WelcomePage'

const mockedNavigate = vi.fn()
const mockedCreateRoom = vi.fn()
const mockedJoinRoom = vi.fn()
const mockedLoginAccount = vi.fn()
const mockedRegisterAccount = vi.fn()
const mockedChangeAccountPassword = vi.fn()
const mockedUpdateAccountProfile = vi.fn()
const mockedLogoutAccount = vi.fn()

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
  loginAccount: (...args: unknown[]) => mockedLoginAccount(...args),
  registerAccount: (...args: unknown[]) => mockedRegisterAccount(...args),
  changeAccountPassword: (...args: unknown[]) => mockedChangeAccountPassword(...args),
  updateAccountProfile: (...args: unknown[]) => mockedUpdateAccountProfile(...args),
  logoutAccount: (...args: unknown[]) => mockedLogoutAccount(...args),
}))

describe('WelcomePage', () => {
  beforeEach(() => {
    mockedNavigate.mockReset()
    mockedLoginAccount.mockReset()
    mockedRegisterAccount.mockReset()
    localStorage.clear()
  })

  it('shows only 玩家登录, 游客进入, and 注册 buttons on initial home view', () => {
    render(
      <MemoryRouter>
        <WelcomePage />
      </MemoryRouter>,
    )

    expect(screen.getByRole('button', { name: '玩家登录' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '游客进入' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '注册' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '创建房间' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '加入房间' })).not.toBeInTheDocument()
  })

  it('assigns random avatar when guest enters without choosing one and navigates to /lobby', () => {
    render(
      <MemoryRouter>
        <WelcomePage />
      </MemoryRouter>,
    )

    fireEvent.click(screen.getByRole('button', { name: '游客进入' }))
    expect(screen.getByRole('dialog', { name: '游客进入' })).toBeInTheDocument()
    fireEvent.change(screen.getByLabelText('昵称'), { target: { value: '游客阿强' } })
    fireEvent.click(screen.getByRole('button', { name: '进入大厅' }))

    const stored = JSON.parse(localStorage.getItem('maja.guestIdentity') || '{}') as { nickname?: string; avatar?: string }
    expect(stored.nickname).toBe('游客阿强')
    expect(stored.avatar).toMatch(/^avatar-[1-8]$/)
    expect(mockedNavigate).toHaveBeenCalledWith('/lobby')
  })

  it('validates confirm password on register and logs in on success', async () => {
    mockedRegisterAccount.mockResolvedValue({
      authToken: 'auth-tok-1',
      user: {
        userId: 'u_0001',
        username: 'maja_vip',
        nickname: '雀神小王',
        avatar: 'avatar-3',
        exp: 0,
        roundsPlayed: 0,
        huWins: 0,
        level: 1,
        title: '纯血大冤种',
        currentLevelExp: 0,
        nextLevelExp: 30,
        maxLevel: false,
      },
    })

    render(
      <MemoryRouter>
        <WelcomePage />
      </MemoryRouter>,
    )

    fireEvent.click(screen.getByRole('button', { name: '注册' }))
    expect(screen.getByRole('dialog', { name: '注册账号' })).toBeInTheDocument()
    fireEvent.change(screen.getByLabelText('昵称'), { target: { value: '雀神小王' } })
    fireEvent.change(screen.getByLabelText('账号'), { target: { value: 'maja_vip' } })
    fireEvent.change(screen.getByLabelText('密码'), { target: { value: 'pass1234' } })
    fireEvent.change(screen.getByLabelText('确认密码'), { target: { value: 'mismatch' } })
    fireEvent.click(screen.getByRole('button', { name: '注册并进入大厅' }))

    expect(screen.getByRole('alert')).toHaveTextContent('两次输入的密码不一致')
    expect(mockedRegisterAccount).not.toHaveBeenCalled()

    fireEvent.change(screen.getByLabelText('确认密码'), { target: { value: 'pass1234' } })
    fireEvent.click(screen.getByRole('button', { name: '发财蛙' }))
    expect(screen.getByAltText('当前头像预览')).toHaveAttribute('src', '/avatars/avatar-3.jpg')
    fireEvent.click(screen.getByRole('button', { name: '注册并进入大厅' }))

    await waitFor(() => {
      expect(mockedRegisterAccount).toHaveBeenCalledWith({
        username: 'maja_vip',
        password: 'pass1234',
        confirmPassword: 'pass1234',
        nickname: '雀神小王',
        avatar: 'avatar-3',
      })
    })
    expect(localStorage.getItem('maja.authToken')).toBe('auth-tok-1')
    expect(mockedNavigate).toHaveBeenCalledWith('/lobby')
  })

  it('logs in an existing player and navigates to /lobby', async () => {
    mockedLoginAccount.mockResolvedValue({
      authToken: 'auth-tok-2',
      user: {
        userId: 'u_0002',
        username: 'old_player',
        nickname: '老牌友',
        avatar: 'avatar-4',
        exp: 180,
        roundsPlayed: 120,
        huWins: 60,
        level: 4,
        title: '已读乱胡王',
        currentLevelExp: 160,
        nextLevelExp: 280,
        maxLevel: false,
      },
    })

    render(
      <MemoryRouter>
        <WelcomePage />
      </MemoryRouter>,
    )

    fireEvent.click(screen.getByRole('button', { name: '玩家登录' }))
    expect(screen.getByRole('dialog', { name: '玩家登录' })).toBeInTheDocument()
    fireEvent.change(screen.getByLabelText('账号'), { target: { value: 'old_player' } })
    fireEvent.change(screen.getByLabelText('密码'), { target: { value: 'pass1234' } })
    fireEvent.click(screen.getByRole('button', { name: '立即登录' }))

    await waitFor(() => {
      expect(mockedLoginAccount).toHaveBeenCalledWith({ username: 'old_player', password: 'pass1234' })
    })
    expect(mockedNavigate).toHaveBeenCalledWith('/lobby')
  })

  it('switches between auth modals and closes via close button or Escape', () => {
    render(
      <MemoryRouter>
        <WelcomePage />
      </MemoryRouter>,
    )

    fireEvent.click(screen.getByRole('button', { name: '玩家登录' }))
    expect(screen.getByRole('dialog', { name: '玩家登录' })).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: '去注册' }))
    expect(screen.getByRole('dialog', { name: '注册账号' })).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: '去登录' }))
    expect(screen.getByRole('dialog', { name: '玩家登录' })).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: '先游客试玩' }))
    expect(screen.getByRole('dialog', { name: '游客进入' })).toBeInTheDocument()

    fireEvent.keyDown(window, { key: 'Escape' })
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })
})

describe('JoinRoomPage (Lobby)', () => {
  beforeEach(() => {
    mockedNavigate.mockReset()
    mockedCreateRoom.mockReset()
    mockedJoinRoom.mockReset()
    localStorage.clear()
  })

  it('joins a room directly using guest identity without re-entering nickname or avatar', async () => {
    writeGuestIdentity({ nickname: '阿强', avatar: 'avatar-2' })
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

    expect(screen.getByText('阿强')).toBeInTheDocument()
    expect(screen.getByText('游客')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: '加入房间' }))
    fireEvent.change(screen.getByLabelText('房号'), { target: { value: '900001' } })
    fireEvent.click(screen.getByRole('button', { name: '加入' }))

    await waitFor(() => {
      expect(mockedJoinRoom).toHaveBeenCalledWith({ roomCode: '900001', nickname: '阿强', avatar: 'avatar-2' })
    })
    expect(mockedNavigate).toHaveBeenCalledWith('/room/900001/waiting')
  })

  it('shows logged-in user level badge and creates hongzhong room directly', async () => {
    writeAuthSession('auth-tok-9', {
      userId: 'u_0009',
      username: 'vip_king',
      nickname: '东风大侠',
      avatar: 'avatar-3',
      exp: 2050,
      roundsPlayed: 1400,
      huWins: 650,
      level: 10,
      title: '万物皆可胡',
      currentLevelExp: 2000,
      nextLevelExp: 2000,
      maxLevel: true,
    })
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

    expect(screen.getByText('东风大侠')).toBeInTheDocument()
    expect(screen.getByText('LV.10')).toBeInTheDocument()
    expect(screen.getByText('万物皆可胡')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: /红中百变/ }))
    fireEvent.click(screen.getByRole('button', { name: '创建房间' }))

    await waitFor(() => {
      expect(mockedCreateRoom).toHaveBeenCalledWith({
        nickname: '东风大侠',
        totalRounds: 8,
        avatar: 'avatar-3',
        ruleSet: 'hongzhong',
      })
    })
  })

  it('opens personal profile modal from lobby and supports changing password', async () => {
    mockedChangeAccountPassword.mockResolvedValue(undefined)
    writeAuthSession('auth-tok-10', {
      userId: 'u_0010',
      username: 'vip_ten',
      nickname: '雀神老王',
      avatar: 'avatar-4',
      exp: 200,
      roundsPlayed: 140,
      huWins: 60,
      level: 4,
      title: '已读乱胡王',
      currentLevelExp: 160,
      nextLevelExp: 280,
      maxLevel: false,
    })

    render(
      <MemoryRouter>
        <JoinRoomPage />
      </MemoryRouter>,
    )

    fireEvent.click(screen.getByRole('button', { name: '个人信息' }))
    const dialog = screen.getByRole('dialog', { name: '个人信息与等级' })
    expect(dialog).toBeInTheDocument()
    expect(screen.getByLabelText('升级经验条')).toHaveTextContent('200 / 280')
    expect(dialog).not.toHaveTextContent('还差')
    expect(dialog).not.toHaveTextContent('小局')
    expect(screen.getByAltText('当前头像预览')).toHaveAttribute('src', '/avatars/avatar-4.jpg')

    fireEvent.click(screen.getByRole('button', { name: '修改密码' }))
    fireEvent.change(screen.getByLabelText('原密码'), { target: { value: 'old12345' } })
    fireEvent.change(screen.getByLabelText('新密码'), { target: { value: 'new67890' } })
    fireEvent.change(screen.getByLabelText('确认新密码'), { target: { value: 'new67890' } })
    fireEvent.click(screen.getByRole('button', { name: '确认修改密码' }))

    await waitFor(() => {
      expect(mockedChangeAccountPassword).toHaveBeenCalledWith({
        oldPassword: 'old12345',
        newPassword: 'new67890',
        confirmPassword: 'new67890',
      })
    })
    expect(await screen.findByText(/密码修改成功/)).toBeInTheDocument()
  })

  it('opens client download modal with direct and GitHub Release links on WelcomePage and hides inside Tauri', () => {
    const { unmount } = render(
      <MemoryRouter>
        <WelcomePage />
      </MemoryRouter>,
    )

    fireEvent.click(screen.getByRole('button', { name: '下载客户端' }))
    const dialog = screen.getByRole('dialog', { name: '下载客户端' })
    expect(dialog).toBeInTheDocument()

    const directLinks = dialog.querySelectorAll('a[href^="/downloads/"]')
    expect(directLinks).toHaveLength(3)
    expect(dialog.querySelector('a[href="/downloads/Maja-Android-arm64.apk"]')).toBeInTheDocument()
    expect(dialog.querySelector('a[href="/downloads/Maja-Windows-x64.exe"]')).toBeInTheDocument()
    expect(dialog.querySelector('a[href="/downloads/Maja-macOS-arm64.dmg"]')).toBeInTheDocument()
    expect(
      dialog.querySelector('a[href="https://github.com/chaochaoxia/maja/releases/latest/download/Maja-Android-arm64.apk"]'),
    ).toBeInTheDocument()
    expect(dialog).toHaveTextContent('添加到主屏幕')
    unmount()

    // Inside Tauri native app, the download button is hidden automatically
    ;(window as unknown as Record<string, unknown>).__TAURI_INTERNALS__ = {}
    try {
      render(
        <MemoryRouter>
          <WelcomePage />
        </MemoryRouter>,
      )
      expect(screen.queryByRole('button', { name: '下载客户端' })).not.toBeInTheDocument()
    } finally {
      delete (window as unknown as Record<string, unknown>).__TAURI_INTERNALS__
    }
  })

  it('logs out from ProfileModal, clears auth and room session, and returns to home', async () => {
    mockedLogoutAccount.mockResolvedValue(undefined)
    localStorage.setItem('maja.roomCode', '824613')
    writeAuthSession('auth-tok-logout', {
      userId: 'u_0011',
      username: 'logout_user',
      nickname: '下班雀友',
      avatar: 'avatar-1',
      exp: 10,
      roundsPlayed: 5,
      huWins: 2,
      level: 1,
      title: '纯血大冤种',
      currentLevelExp: 0,
      nextLevelExp: 30,
      maxLevel: false,
    })

    render(
      <MemoryRouter>
        <JoinRoomPage />
      </MemoryRouter>,
    )

    fireEvent.click(screen.getByRole('button', { name: '个人信息' }))
    const dialog = screen.getByRole('dialog', { name: '个人信息与等级' })
    const logoutBtn = dialog.querySelector('.df-profile-logout-btn') as HTMLButtonElement
    expect(logoutBtn).toHaveTextContent('退出登录')
    fireEvent.click(logoutBtn)
    fireEvent.click(screen.getByRole('button', { name: '确认退出登录' }))

    await waitFor(() => {
      expect(mockedLogoutAccount).toHaveBeenCalled()
    })
    expect(localStorage.getItem('maja.authToken')).toBeNull()
    expect(localStorage.getItem('maja.roomCode')).toBeNull()
    expect(mockedNavigate).toHaveBeenCalledWith('/')
  })
})
