import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { clearAuthSession, writeAuthSession } from '../app/auth-context'
import * as api from '../lib/api'
import { AdminPage } from '../pages/AdminPage'

const adminProfile = {
  userId: 'u_0001',
  username: 'boss',
  nickname: '超管',
  avatar: 'avatar-1',
  role: 'admin',
  exp: 2000,
  roundsPlayed: 20,
  huWins: 10,
  level: 10,
  title: '万物皆可胡',
  currentLevelExp: 2000,
  nextLevelExp: 2000,
  maxLevel: true,
}

describe('AdminPage', () => {
  beforeEach(() => {
    clearAuthSession()
    vi.restoreAllMocks()
  })

  it('blocks non-admin users from accessing admin console', async () => {
    writeAuthSession('tok-player', { ...adminProfile, role: 'player' })
    vi.spyOn(api, 'fetchCurrentUser').mockResolvedValue({ ...adminProfile, role: 'player' })

    render(
      <MemoryRouter>
        <AdminPage />
      </MemoryRouter>,
    )

    expect(await screen.findByText('无管理员权限')).toBeInTheDocument()
  })

  it('loads overview, rooms, users and god-view round replay with step controls', async () => {
    const user = userEvent.setup()
    writeAuthSession('tok-admin', adminProfile)
    vi.spyOn(api, 'fetchCurrentUser').mockResolvedValue(adminProfile)
    vi.spyOn(api, 'fetchAdminOverview').mockResolvedValue({
      wsConnections: 6,
      wsActiveRooms: 2,
      activeRooms: 2,
      waitingRooms: 1,
      playingRooms: 1,
      finishedRooms: 0,
      soloRooms: 0,
      classicRooms: 1,
      hongzhongRooms: 1,
      totalUsers: 12,
      todayNewUsers: 3,
      activeSessions: 5,
      recordedRounds: 4,
      uptimeSeconds: 3660,
      goroutines: 22,
      memoryAllocMb: 18,
      mysqlConnected: true,
    })
    vi.spyOn(api, 'fetchAdminReplays').mockResolvedValue({
      replays: [
        {
          roomCode: 'room-abc',
          joinCode: '889900',
          roundIndex: 1,
          ruleSet: 'hongzhong',
          players: ['超管', '林叔'],
          winnerLine: '超管 胡牌',
        },
      ],
      total: 1,
      page: 1,
      pageSize: 10,
    })
    vi.spyOn(api, 'fetchAdminRoundReplay').mockResolvedValue({
      roomCode: 'room-abc',
      joinCode: '889900',
      roundIndex: 1,
      ruleSet: 'hongzhong',
      wildcardTile: '中',
      totalFrames: 2,
      rejectedCount: 1,
      timeoutCount: 0,
      frames: [
        {
          step: 0,
          seq: 0,
          seatIndex: 0,
          nickname: '超管',
          source: 'system',
          action: 'opening',
          accepted: true,
          description: '开局发牌完成 · 庄家 超管',
          phase: 'acting',
          dealerSeatIndex: 0,
          currentTurnSeatIndex: 0,
          wallRemaining: 58,
          lastDiscardSeat: -1,
          seats: [
            { seatIndex: 0, playerId: 'p1', nickname: '超管', concealedTiles: ['1万', '中'], melds: [], discards: [] },
            { seatIndex: 1, playerId: 'p2', nickname: '林叔', concealedTiles: ['2筒'], melds: [], discards: [] },
            { seatIndex: 2, nickname: '座位 3', concealedTiles: null as unknown as string[], melds: null as unknown as string[][], discards: null as unknown as string[] },
            { seatIndex: 3, nickname: '座位 4', concealedTiles: [], melds: [], discards: [] },
          ],
        },
        {
          step: 1,
          seq: 1,
          seatIndex: 1,
          nickname: '林叔',
          source: 'player',
          action: 'hu',
          tile: '1万',
          accepted: false,
          rejectReason: 'not your turn',
          description: '林叔 胡牌 1万（被拒绝：not your turn）',
          phase: 'acting',
          dealerSeatIndex: 0,
          currentTurnSeatIndex: 0,
          wallRemaining: 58,
          lastDiscardSeat: -1,
          seats: [
            { seatIndex: 0, playerId: 'p1', nickname: '超管', concealedTiles: ['1万', '中'], melds: [], discards: [] },
            { seatIndex: 1, playerId: 'p2', nickname: '林叔', concealedTiles: ['2筒'], melds: [], discards: [] },
            { seatIndex: 2, nickname: '座位 3', concealedTiles: null as unknown as string[], melds: null as unknown as string[][], discards: null as unknown as string[] },
            { seatIndex: 3, nickname: '座位 4', concealedTiles: [], melds: [], discards: [] },
          ],
        },
      ],
    })

    render(
      <MemoryRouter>
        <AdminPage />
      </MemoryRouter>,
    )

    expect(await screen.findByText('MAJA · 管理后台')).toBeInTheDocument()
    expect(await screen.findByText(/MySQL 已连接/)).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: '录像与排查' }))
    expect(await screen.findByText('房号 889900 · 第 1 局')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: '上帝视角回放' }))
    expect(await screen.findByLabelText('上帝视角录像回放')).toBeInTheDocument()
    expect(screen.getByText('第 0 / 1 步')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: '下一步' }))
    await waitFor(() => {
      expect(screen.getByText('第 1 / 1 步')).toBeInTheDocument()
    })
    expect(screen.getAllByText(/被拒绝：not your turn/).length).toBeGreaterThan(0)
  })
})
