import '@testing-library/jest-dom'
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { ThemeProvider } from '../app/theme-context'
import { CallEffectOverlay, resolveEffectTiming, resolveVfxTier } from '../components/dongfeng/CallEffectOverlay'
import { ProfileModal } from '../components/dongfeng/ProfileModal'
import { SettingsModal } from '../components/dongfeng/SettingsModal'
import { TablePage } from '../pages/TablePage'

const mockedNavigate = vi.fn()
const mockedConnectRoomSocket = vi.fn()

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

describe('Call & Win VFX system', () => {
  beforeEach(() => {
    vi.useRealTimers()
    localStorage.clear()
    mockedNavigate.mockReset()
    mockedConnectRoomSocket.mockReset()
  })

  it('maps player levels into 5 escalating tiers and settlement delays', () => {
    expect(resolveVfxTier(0, 'fancy')).toBe(0)
    expect(resolveVfxTier(2, 'fancy')).toBe(0)
    expect(resolveVfxTier(4, 'fancy')).toBe(1)
    expect(resolveVfxTier(6, 'fancy')).toBe(2)
    expect(resolveVfxTier(8, 'fancy')).toBe(3)
    expect(resolveVfxTier(10, 'fancy')).toBe(4)
    expect(resolveVfxTier(10, 'simple')).toBe(0)

    expect(resolveEffectTiming(1, 'zimo', 'fancy').settleDelayMs).toBe(850)
    expect(resolveEffectTiming(10, 'zimo', 'fancy').settleDelayMs).toBe(1550)
    expect(resolveEffectTiming(10, 'peng', 'fancy').settleDelayMs).toBe(0)
    expect(resolveEffectTiming(10, 'zimo', 'off')).toEqual({ durationMs: 0, settleDelayMs: 0 })
  })

  it('keeps peng/gang snappy without title banner and renders full title banner + beam on dianpao/zimo', () => {
    const { rerender, container } = render(
      <CallEffectOverlay
        selfSeat={0}
        effect={{
          id: 'fx-peng-1',
          roomCode: '824613',
          kind: 'peng',
          subLabel: '碰',
          actorSeat: 2,
          actorName: '对家阿强',
          actorLevel: 6,
          actorTitle: '红中批发商',
          sourceSeat: 0,
          tile: '5万',
        }}
      />,
    )

    expect(container.querySelector('.df-vfx-layer.is-kind-peng.is-tier-2.is-actor-top')).toBeInTheDocument()
    expect(container.querySelector('.df-vfx-banner')).not.toBeInTheDocument()
    expect(container.querySelector('.df-vfx-call-actor')).toHaveTextContent('对家阿强')

    rerender(
      <CallEffectOverlay
        selfSeat={0}
        effect={{
          id: 'fx-zimo-10',
          roomCode: '824613',
          kind: 'zimo',
          subLabel: '无红中自摸',
          actorSeat: 0,
          actorName: '雀神小王',
          actorLevel: 10,
          actorTitle: '万物皆可胡',
          tile: '中',
          patternLabel: '清一色',
          multiplier: 2,
        }}
      />,
    )

    expect(container.querySelector('.df-vfx-layer.is-kind-zimo.is-tier-4.is-lv10-imperial')).toBeInTheDocument()
    expect(container.querySelector('.df-vfx-banner')).toHaveTextContent('万物皆可胡')
    expect(container.querySelector('.df-vfx-rain')).toBeInTheDocument()
    expect(container.querySelector('.df-vfx-tile-showcase')).toBeInTheDocument()
  })

  it('delays RoundResultModal during zimo VFX and lets the player tap to skip immediately', async () => {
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

    render(
      <ThemeProvider>
        <MemoryRouter initialEntries={['/room/824613/table']}>
          <Routes>
            <Route path="/room/:roomCode/table" element={<TablePage />} />
          </Routes>
        </MemoryRouter>
      </ThemeProvider>,
    )

    await waitFor(() => {
      expect(mockedConnectRoomSocket).toHaveBeenCalledTimes(1)
    })

    await act(async () => {
      socket.onopen?.()
      socket.onmessage?.(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'table.effect',
            data: {
              id: 'fx-zimo-live-1',
              roomCode: '824613',
              kind: 'zimo',
              actorSeat: 0,
              actorName: '雀神小王',
              actorLevel: 10,
              actorTitle: '万物皆可胡',
              tile: '中',
              multiplier: 2,
            },
          }),
        }),
      )
      socket.onmessage?.(
        new MessageEvent('message', {
          data: JSON.stringify({
            type: 'table.snapshot',
            data: {
              roomCode: '824613',
              roundIndex: 1,
              totalRounds: 8,
              remainingTiles: 18,
              phase: 'settling',
              phaseText: '当前阶段：本局结算',
              currentEvent: '雀神小王自摸胡',
              opponents: [{ seatIndex: 1, nickname: '林叔', score: -4, online: true, melds: [] }],
              selfPlayer: { seatIndex: 0, nickname: '雀神小王', owner: true, score: 4, online: true, melds: [], level: 10, title: '万物皆可胡' },
              selfMelds: [],
              handTiles: ['1万', '2万', '3万'],
              selfActions: [],
              centerDiscards: { top: [], left: [], right: [], bottom: [] },
              countdown: 0,
              roundResult: {
                title: '本局结算',
                winnerLine: '雀神小王 · 自摸胡',
                deltas: [
                  { nickname: '雀神小王', delta: 4 },
                  { nickname: '林叔', delta: -4 },
                ],
                totalScores: [
                  { nickname: '雀神小王', score: 4 },
                  { nickname: '林叔', score: -4 },
                ],
              },
            },
          }),
        }),
      )
    })

    // Settlement modal is held back while the VFX plays, and skip hint is visible
    expect(screen.queryByRole('heading', { name: '本局结算' })).not.toBeInTheDocument()
    const vfxOverlay = screen.getByRole('status', { name: /雀神小王 自摸/ })
    expect(vfxOverlay).toBeInTheDocument()

    // Tap to skip VFX -> settlement modal appears immediately
    fireEvent.click(vfxOverlay)
    expect(screen.getByRole('heading', { name: '本局结算' })).toBeInTheDocument()
  })

  it('supports switching VFX quality in SettingsModal and previewing level effects in ProfileModal', () => {
    const { unmount } = render(
      <ThemeProvider>
        <SettingsModal open onClose={() => {}} />
      </ThemeProvider>,
    )

    const simpleBtn = screen.getByRole('button', { name: /简约/ })
    fireEvent.click(simpleBtn)
    expect(simpleBtn).toHaveAttribute('aria-pressed', 'true')
    expect(localStorage.getItem('maja.vfxQuality')).toBe('simple')
    unmount()

    render(
      <ProfileModal
        open
        initialTab="levels"
        user={{
          userId: 'u1',
          username: 'vip1',
          nickname: '测试玩家',
          avatar: 'avatar-1',
          exp: 50,
          roundsPlayed: 20,
          huWins: 10,
          level: 2,
          title: '麻将绝缘体',
          currentLevelExp: 30,
          nextLevelExp: 80,
          maxLevel: false,
        }}
        onClose={() => {}}
        onUpdated={() => {}}
      />,
    )

    fireEvent.click(screen.getByRole('button', { name: '预览 LV.10 特效' }))
    expect(screen.getByLabelText('特效预览面板')).toBeInTheDocument()
    expect(screen.getByRole('status', { name: /测试玩家 自摸/ })).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: '点炮' }))
    expect(screen.getByRole('status', { name: /测试玩家 胡/ })).toBeInTheDocument()
  })
})
