import '@testing-library/jest-dom'
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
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
const mockedFetchCurrentUser = vi.fn()
const mockedFetchActiveRoom = vi.fn()
const mockedListOnlineRooms = vi.fn()
const mockedFetchLeaderboard = vi.fn()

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
  fetchCurrentUser: (...args: unknown[]) => mockedFetchCurrentUser(...args),
  fetchActiveRoom: (...args: unknown[]) => mockedFetchActiveRoom(...args),
  listOnlineRooms: (...args: unknown[]) => mockedListOnlineRooms(...args),
  fetchLeaderboard: (...args: unknown[]) => mockedFetchLeaderboard(...args),
  fetchFriends: vi.fn().mockResolvedValue({ friends: [], requests: [] }),
  checkUsernameAvailability: vi.fn().mockResolvedValue({ available: true, message: '该账号可以使用' }),
}))

describe('WelcomePage', () => {
  beforeEach(() => {
    mockedNavigate.mockReset()
    mockedLoginAccount.mockReset()
    mockedRegisterAccount.mockReset()
    mockedFetchCurrentUser.mockReset()
    mockedFetchActiveRoom.mockReset()
    mockedFetchActiveRoom.mockResolvedValue(null)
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
    mockedFetchCurrentUser.mockReset()
    mockedFetchActiveRoom.mockReset()
    mockedListOnlineRooms.mockReset()
    mockedFetchCurrentUser.mockImplementation(() => Promise.resolve(JSON.parse(localStorage.getItem('maja.authUser') || 'null')))
    mockedFetchActiveRoom.mockResolvedValue(null)
    mockedListOnlineRooms.mockResolvedValue([])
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
    expect(screen.queryByRole('dialog', { name: '创建房间' })).not.toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: '创建房间' }))
    expect(screen.getByRole('dialog', { name: '创建房间' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: /红中百变/ }))
    fireEvent.click(screen.getByRole('button', { name: '确认创建' }))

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

  it('auto-redirects cached guest identity from WelcomePage straight to /lobby', async () => {
    writeGuestIdentity({ nickname: '回头客游客', avatar: 'avatar-5' })

    render(
      <MemoryRouter>
        <WelcomePage />
      </MemoryRouter>,
    )

    await waitFor(() => {
      expect(mockedNavigate).toHaveBeenCalledWith('/lobby', { replace: true })
    })
  })

  it('auto-validates cached authToken on WelcomePage and clears invalid 401 token', async () => {
    const profile = {
      userId: 'u_0020',
      username: 'cached_user',
      nickname: '缓存雀神',
      avatar: 'avatar-2',
      exp: 90,
      roundsPlayed: 60,
      huWins: 30,
      level: 3,
      title: '见牌就碰怪',
      currentLevelExp: 80,
      nextLevelExp: 160,
      maxLevel: false,
    }
    writeAuthSession('auth-tok-valid', profile)
    mockedFetchCurrentUser.mockResolvedValueOnce(profile)

    const { unmount } = render(
      <MemoryRouter>
        <WelcomePage />
      </MemoryRouter>,
    )

    await waitFor(() => {
      expect(mockedNavigate).toHaveBeenCalledWith('/lobby', { replace: true })
    })
    unmount()

    mockedNavigate.mockReset()
    writeAuthSession('auth-tok-expired', profile)
    const err401 = Object.assign(new Error('登录已失效'), { status: 401 })
    mockedFetchCurrentUser.mockRejectedValueOnce(err401)

    render(
      <MemoryRouter>
        <WelcomePage />
      </MemoryRouter>,
    )

    expect(await screen.findByRole('button', { name: '玩家登录' })).toBeInTheDocument()
    expect(localStorage.getItem('maja.authToken')).toBeNull()
    expect(mockedNavigate).not.toHaveBeenCalled()
  })

  it('shows active room reconnect banner in lobby and rejoins playing table on click', async () => {
    writeAuthSession('auth-tok-active', {
      userId: 'u_0021',
      username: 'rejoin_user',
      nickname: '断线重连哥',
      avatar: 'avatar-6',
      exp: 50,
      roundsPlayed: 30,
      huWins: 15,
      level: 2,
      title: '麻将绝缘体',
      currentLevelExp: 30,
      nextLevelExp: 80,
      maxLevel: false,
    })
    mockedFetchActiveRoom.mockResolvedValueOnce({
      roomCode: '824613',
      joinCode: '824613',
      status: 'playing',
      ruleSet: 'hongzhong',
      currentRound: 3,
      totalRounds: 8,
      seatCount: 4,
      playerId: 'p_002',
      playerToken: 'token-p_002',
    })

    render(
      <MemoryRouter>
        <JoinRoomPage />
      </MemoryRouter>,
    )

    const banner = await screen.findByRole('region', { name: '未结束牌局重连提醒' })
    expect(banner).toHaveTextContent('未结束牌局')
    expect(banner).toHaveTextContent('824613')
    expect(banner).toHaveTextContent('红中百变')
    expect(banner).toHaveTextContent('第 3/8 局')

    fireEvent.click(screen.getByRole('button', { name: '重连' }))
    expect(localStorage.getItem('maja.roomCode')).toBe('824613')
    expect(localStorage.getItem('maja.playerId')).toBe('p_002')
    expect(localStorage.getItem('maja.playerToken')).toBe('token-p_002')
    expect(mockedNavigate).toHaveBeenCalledWith('/room/824613/table')
  })

  it('clears stale local room session in lobby when server reports no active room', async () => {
    writeGuestIdentity({ nickname: '游客阿强', avatar: 'avatar-1' })
    localStorage.setItem('maja.roomCode', '999888')
    localStorage.setItem('maja.playerId', 'p_old')
    localStorage.setItem('maja.playerToken', 'token-p_old')
    mockedFetchActiveRoom.mockResolvedValueOnce(null)

    render(
      <MemoryRouter>
        <JoinRoomPage />
      </MemoryRouter>,
    )

    await waitFor(() => {
      expect(mockedFetchActiveRoom).toHaveBeenCalledWith({
        roomCode: '999888',
        playerToken: 'token-p_old',
      })
    })
    await waitFor(() => {
      expect(localStorage.getItem('maja.roomCode')).toBeNull()
    })
    expect(screen.queryByRole('region', { name: '未结束牌局重连提醒' })).not.toBeInTheDocument()
  })

  it('creates a password-protected room when owner enters an optional room password', async () => {
    writeGuestIdentity({ nickname: '加密房主', avatar: 'avatar-3' })
    mockedCreateRoom.mockResolvedValueOnce({
      room: { roomCode: '881122', hasPassword: true },
      playerId: 'p_001',
      playerToken: 'token-p_001',
    })

    render(
      <MemoryRouter>
        <JoinRoomPage />
      </MemoryRouter>,
    )

    fireEvent.click(screen.getByRole('button', { name: '创建房间' }))
    expect(screen.getByRole('dialog', { name: '创建房间' })).toBeInTheDocument()
    fireEvent.change(screen.getByLabelText('创建房间密码'), { target: { value: '6688' } })
    fireEvent.click(screen.getByRole('button', { name: '确认创建' }))

    await waitFor(() => {
      expect(mockedCreateRoom).toHaveBeenCalledWith({
        nickname: '加密房主',
        totalRounds: 8,
        avatar: 'avatar-3',
        password: '6688',
      })
    })
    expect(mockedNavigate).toHaveBeenCalledWith('/room/881122/waiting', {
      state: { createdRoom: true, totalRounds: 8, nickname: '加密房主' },
    })
  })

  it('sends custom ruleConfig tweaks from the create-room modal', async () => {
    writeGuestIdentity({ nickname: '规则房主', avatar: 'avatar-5' })
    mockedCreateRoom.mockResolvedValueOnce({
      room: { roomCode: '776655', ruleSet: 'hongzhong' },
      playerId: 'p_001',
      playerToken: 'token-p_001',
    })

    render(
      <MemoryRouter>
        <JoinRoomPage />
      </MemoryRouter>,
    )

    fireEvent.click(screen.getByRole('button', { name: '创建房间' }))
    expect(screen.getByRole('dialog', { name: '创建房间' })).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: /红中百变/ }))
    fireEvent.click(screen.getByRole('button', { name: '15秒' }))
    fireEvent.click(screen.getByRole('button', { name: '6码' }))
    fireEvent.click(within(screen.getByRole('group', { name: '无红中翻倍' })).getByRole('button', { name: '关闭' }))
    fireEvent.click(screen.getByRole('button', { name: '确认创建' }))

    await waitFor(() => {
      expect(mockedCreateRoom).toHaveBeenCalledWith({
        nickname: '规则房主',
        totalRounds: 8,
        avatar: 'avatar-5',
        ruleSet: 'hongzhong',
        ruleConfig: {
          actingTimeoutSeconds: 15,
          hongzhongBirdCount: 6,
          disableNoWildcardDouble: true,
        },
      })
    })
  })

  it('allows classic rooms to enable bird-catching (classicBirdCount) in create-room modal', async () => {
    writeGuestIdentity({ nickname: '经典扎鸟房主', avatar: 'avatar-2' })
    mockedCreateRoom.mockResolvedValueOnce({
      room: { roomCode: '776688', ruleSet: 'classic' },
      playerId: 'p_001',
      playerToken: 'token-p_001',
    })

    render(
      <MemoryRouter>
        <JoinRoomPage />
      </MemoryRouter>,
    )

    fireEvent.click(screen.getByRole('button', { name: '创建房间' }))
    fireEvent.click(within(screen.getByRole('group', { name: '码牌规则' })).getByRole('button', { name: '扎6码' }))
    fireEvent.click(screen.getByRole('button', { name: '确认创建' }))

    await waitFor(() => {
      expect(mockedCreateRoom).toHaveBeenCalledWith({
        nickname: '经典扎鸟房主',
        totalRounds: 8,
        avatar: 'avatar-2',
        ruleConfig: {
          classicBirdCount: 6,
        },
      })
    })
  })

  it('opens funny leaderboard modal from lobby and switches between boards', async () => {
    writeGuestIdentity({ nickname: '围观雀友', avatar: 'avatar-1' })
    mockedFetchLeaderboard.mockResolvedValue({
      boards: [
        {
          key: 'god',
          title: '雀神榜',
          subtitle: '胡牌最多、胜率最稳的牌桌真神',
          metricLabel: '胡牌数',
          entries: [
            {
              rank: 1,
              userId: 'u_1',
              nickname: '雀神阿明',
              avatar: 'avatar-1',
              level: 5,
              title: '牌桌印钞机',
              value: 18,
              valueLabel: '18 胡',
              secondary: '胜率 45% · 40局',
              roundsPlayed: 40,
            },
          ],
          selfEntry: null,
        },
        {
          key: 'dianpao',
          title: '点炮慈善家',
          subtitle: '慷慨放炮，照亮全桌的活雷锋',
          metricLabel: '点炮数',
          entries: [
            {
              rank: 1,
              userId: 'u_2',
              nickname: '慈善老李',
              avatar: 'avatar-2',
              level: 2,
              title: '麻将绝缘体',
              value: 12,
              valueLabel: '12 炮',
              secondary: '慈善率 30% · 40局',
              roundsPlayed: 40,
              isSelf: true,
            },
          ],
          selfEntry: {
            rank: 1,
            userId: 'u_2',
            nickname: '慈善老李',
            avatar: 'avatar-2',
            level: 2,
            title: '麻将绝缘体',
            value: 12,
            valueLabel: '12 炮',
            secondary: '慈善率 30% · 40局',
            roundsPlayed: 40,
            isSelf: true,
          },
        },
      ],
    })

    render(
      <MemoryRouter>
        <JoinRoomPage />
      </MemoryRouter>,
    )

    fireEvent.click(screen.getByRole('button', { name: '趣味榜单' }))
    const dialog = await screen.findByRole('dialog', { name: '熟人趣味排行榜' })
    expect(dialog).toBeInTheDocument()
    expect(await screen.findByText('雀神阿明')).toBeInTheDocument()
    expect(screen.getByText('18 胡')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: '点炮慈善家' }))
    expect(screen.getByText('慈善老李')).toBeInTheDocument()
    expect(screen.getByText('12 炮')).toBeInTheDocument()
    expect(screen.getByLabelText('我的排名')).toHaveTextContent('第 1 名')
  })

  it('browses online rooms, prompts password for locked room, and joins after verifying password', async () => {
    writeGuestIdentity({ nickname: '查房雀友', avatar: 'avatar-2' })
    mockedListOnlineRooms.mockResolvedValue([
      {
        roomCode: '881122',
        joinCode: '881122',
        ownerNickname: '加密房主',
        ownerAvatar: 'avatar-1',
        ruleSet: 'hongzhong',
        totalRounds: 8,
        seatCount: 1,
        maxSeats: 4,
        status: 'waiting',
        hasPassword: true,
      },
      {
        roomCode: '881133',
        joinCode: '881133',
        ownerNickname: '公开房主',
        ownerAvatar: 'avatar-4',
        ruleSet: 'classic',
        totalRounds: 4,
        seatCount: 2,
        maxSeats: 4,
        status: 'waiting',
        hasPassword: false,
      },
    ])
    mockedJoinRoom
      .mockRejectedValueOnce(new Error('房间密码错误，请重新输入'))
      .mockResolvedValueOnce({
        room: { roomCode: '881122', hasPassword: true },
        playerId: 'p_002',
        playerToken: 'token-p_002',
      })

    render(
      <MemoryRouter>
        <JoinRoomPage />
      </MemoryRouter>,
    )

    fireEvent.click(screen.getByRole('button', { name: '在线房间' }))
    const dialog = await screen.findByRole('dialog', { name: '查找在线房间' })
    expect(await screen.findByText('房号 881122')).toBeInTheDocument()
    expect(dialog).toHaveTextContent('密码房')
    expect(dialog).toHaveTextContent('房号 881133')

    // Click locked room -> opens inline password prompt
    fireEvent.click(screen.getByRole('button', { name: '输入密码' }))
    const pwInput = screen.getByLabelText('房间 881122 密码')
    fireEvent.change(pwInput, { target: { value: '0000' } })
    fireEvent.click(screen.getByRole('button', { name: '验证并加入' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('房间密码错误，请重新输入')

    // Enter correct password -> joins room
    fireEvent.change(pwInput, { target: { value: '6688' } })
    fireEvent.click(screen.getByRole('button', { name: '验证并加入' }))
    await waitFor(() => {
      expect(mockedJoinRoom).toHaveBeenLastCalledWith({
        roomCode: '881122',
        nickname: '查房雀友',
        avatar: 'avatar-2',
        password: '6688',
      })
    })
    expect(mockedNavigate).toHaveBeenCalledWith('/room/881122/waiting')
  })
})
