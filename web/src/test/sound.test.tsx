import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ThemeProvider } from '../app/theme-context'
import { SettingsModal } from '../components/dongfeng/SettingsModal'
import * as sound from '../lib/sound'
import { TablePage } from '../pages/TablePage'
import { writeSession } from '../app/session-context'
import type { TableStatePayload } from '../types/protocol'

const { mockSockets, createSocket } = vi.hoisted(() => {
  const list: Array<{
    readyState: number
    onopen: (() => void) | null
    onmessage: ((event: MessageEvent<string>) => void) | null
    onclose: (() => void) | null
    onerror: (() => void) | null
    send: ReturnType<typeof vi.fn>
    close: ReturnType<typeof vi.fn>
    emitOpen: () => void
    emitMessage: (payload: unknown) => void
  }> = []

  const create = () => {
    const ws = {
      readyState: 1,
      onopen: null as (() => void) | null,
      onmessage: null as ((event: MessageEvent<string>) => void) | null,
      onclose: null as (() => void) | null,
      onerror: null as (() => void) | null,
      send: vi.fn(),
      close: vi.fn(() => {
        ws.readyState = 3
      }),
      emitOpen() {
        ws.onopen?.()
      },
      emitMessage(payload: unknown) {
        ws.onmessage?.({ data: JSON.stringify(payload) } as MessageEvent<string>)
      },
    }
    list.push(ws)
    return ws
  }

  return { mockSockets: list, createSocket: create }
})

vi.mock('../lib/ws', () => ({
  connectRoomSocket: vi.fn(() => createSocket() as unknown as WebSocket),
}))

function createPayload(overrides: Partial<TableStatePayload> = {}): TableStatePayload {
  return {
    roomCode: '654321',
    joinCode: '654321',
    roundIndex: 1,
    totalRounds: 8,
    phase: 'acting',
    phaseText: '出牌中',
    remainingTiles: 70,
    countdown: 15,
    currentEvent: '轮到房主出牌',
    selfPlayer: {
      seatIndex: 0,
      nickname: '房主',
      score: 0,
      owner: true,
      online: true,
      melds: [],
      level: 5,
      title: '红中狂魔',
    },
    opponents: [
      {
        seatIndex: 1,
        nickname: '牌友B',
        score: 0,
        owner: false,
        online: true,
        melds: [],
      },
    ],
    handTiles: ['1万', '2万', '3万', '2条', '4筒', '中'],
    selfMelds: [],
    centerDiscards: {
      top: [],
      right: [],
      bottom: ['1万'],
      left: [],
    },
    selfActions: [{ type: 'discard', label: '出牌', tile: '2T' }],
    ...overrides,
  }
}

describe('sound engine and settings', () => {
  beforeEach(() => {
    window.localStorage.clear()
    mockSockets.length = 0
    sound.setSoundConfig({ enabled: true, voicePack: 'mandarin', volume: 0.85 })
    sound.setBgmConfig({ enabled: true, track: 'feast', volume: 0.32 })
    sound.setBgmActive(false)
    sound.setBgmPreviewActive(false)
  })

  it('maps Chinese tile labels and protocol codes to exact audio keys', () => {
    expect(sound.tileToAudioKey('2条')).toBe('2s')
    expect(sound.tileToAudioKey('4筒')).toBe('4p')
    expect(sound.tileToAudioKey('9万')).toBe('9m')
    expect(sound.tileToAudioKey('2T')).toBe('2s')
    expect(sound.tileToAudioKey('4B')).toBe('4p')
    expect(sound.tileToAudioKey('9W')).toBe('9m')
    expect(sound.tileToAudioKey('东')).toBe('1z')
    expect(sound.tileToAudioKey('白')).toBe('5z')
    expect(sound.tileToAudioKey('发')).toBe('6z')
    expect(sound.tileToAudioKey('中')).toBe('7z')
    expect(sound.tileToAudioKey('ZHONG')).toBe('7z')
    expect(sound.tileToAudioKey('')).toBeNull()
  })

  it('persists voice pack, mute toggle, and volume in SettingsModal and triggers preview', () => {
    const previewSpy = vi.spyOn(sound, 'playVoicePreview').mockImplementation(() => {})

    render(
      <ThemeProvider>
        <SettingsModal open onClose={() => {}} />
      </ThemeProvider>,
    )

    const teochewBtn = screen.getByRole('button', { name: /潮汕话/ })
    fireEvent.click(teochewBtn)

    expect(window.localStorage.getItem('maja.voicePack')).toBe('teochew')
    expect(sound.getSoundConfig().voicePack).toBe('teochew')
    expect(previewSpy).toHaveBeenCalledWith('teochew')

    const cantoneseBtn = screen.getByRole('button', { name: /粤语/ })
    fireEvent.click(cantoneseBtn)

    expect(window.localStorage.getItem('maja.voicePack')).toBe('cantonese')
    expect(sound.getSoundConfig().voicePack).toBe('cantonese')
    expect(previewSpy).toHaveBeenCalledWith('cantonese')

    const slider = screen.getByLabelText('音效音量')
    fireEvent.change(slider, { target: { value: '60' } })
    expect(window.localStorage.getItem('maja.soundVolume')).toBe('0.6')
    expect(sound.getSoundConfig().volume).toBeCloseTo(0.6, 2)

    const previewBtn = screen.getByRole('button', { name: '试听' })
    fireEvent.click(previewBtn)
    expect(previewSpy).toHaveBeenCalledTimes(3)

    const muteBtn = screen.getByRole('button', { name: /音效已开/ })
    fireEvent.click(muteBtn)
    expect(window.localStorage.getItem('maja.soundEnabled')).toBe('false')
    expect(sound.getSoundConfig().enabled).toBe(false)
    expect(screen.getByRole('button', { name: '试听' })).toBeDisabled()

    // Independent BGM controls stay enabled even when SFX is turned off
    expect(sound.getBgmConfig()).toEqual({ enabled: true, track: 'feast', volume: 0.32 })
    const warDrumBtn = screen.getByRole('button', { name: /红中战鼓/ })
    fireEvent.click(warDrumBtn)
    expect(window.localStorage.getItem('maja.bgmTrack')).toBe('war-drum')
    expect(sound.getBgmConfig().track).toBe('war-drum')

    const bgmSlider = screen.getByLabelText('背景音乐音量')
    fireEvent.change(bgmSlider, { target: { value: '50' } })
    expect(window.localStorage.getItem('maja.bgmVolume')).toBe('0.5')
    expect(sound.getBgmConfig().volume).toBeCloseTo(0.5, 2)

    const bgmToggle = screen.getByRole('button', { name: /音乐已开/ })
    fireEvent.click(bgmToggle)
    expect(window.localStorage.getItem('maja.bgmEnabled')).toBe('false')
    expect(sound.getBgmConfig().enabled).toBe(false)
    expect(screen.getByLabelText('背景音乐音量')).toBeDisabled()
    previewSpy.mockRestore()
  })

  it('plays discard sound only on new discards and call sound on table.effect', async () => {
    const discardSpy = vi.spyOn(sound, 'playDiscardSound').mockImplementation(() => {})
    const callSpy = vi.spyOn(sound, 'playCallSound').mockImplementation(() => {})

    writeSession({
      roomCode: '654321',
      playerId: 'p1',
      playerToken: 'tok-1',
    })

    render(
      <ThemeProvider>
        <MemoryRouter initialEntries={['/room/654321/table']}>
          <Routes>
            <Route path="/room/:roomCode/table" element={<TablePage />} />
          </Routes>
        </MemoryRouter>
      </ThemeProvider>,
    )

    await waitFor(() => {
      expect(mockSockets.length).toBeGreaterThan(0)
    })
    const ws = mockSockets[0]

    act(() => {
      ws.emitOpen()
      ws.emitMessage({ type: 'table.snapshot', data: createPayload() })
    })
    // Initial snapshot should NOT announce historical discards
    expect(discardSpy).not.toHaveBeenCalled()

    act(() => {
      ws.emitMessage({
        type: 'table.snapshot',
        data: createPayload({
          centerDiscards: {
            top: [],
            right: ['4筒'],
            bottom: ['1万'],
            left: [],
          },
        }),
      })
    })
    expect(discardSpy).toHaveBeenCalledWith('4筒')

    act(() => {
      ws.emitMessage({
        type: 'table.effect',
        data: {
          id: 'fx-peng-1',
          roomCode: '654321',
          kind: 'peng',
          subLabel: '碰',
          actorSeat: 0,
          actorName: '房主',
          actorLevel: 5,
          actorTitle: '红中狂魔',
          sourceSeat: 1,
          tile: '4筒',
        },
      })
    })
    expect(callSpy).toHaveBeenCalledWith('peng')

    act(() => {
      ws.emitMessage({
        type: 'table.effect',
        data: {
          id: 'fx-zimo-1',
          roomCode: '654321',
          kind: 'zimo',
          subLabel: '自摸',
          actorSeat: 0,
          actorName: '房主',
          actorLevel: 5,
          actorTitle: '红中狂魔',
          tile: '中',
          patternLabel: '平胡',
          multiplier: 2,
        },
      })
    })
    expect(callSpy).toHaveBeenCalledWith('zimo')

    const chatVoiceSpy = vi.spyOn(sound, 'playQuickChatVoice').mockReturnValue(true)
    act(() => {
      ws.emitMessage({
        type: 'table.chat',
        data: {
          id: 'chat-1',
          roomCode: '654321',
          seatIndex: 1,
          nickname: '牌友B',
          text: '碰什么碰！',
          quick: true,
          sentAt: new Date().toISOString(),
        },
      })
    })
    expect(chatVoiceSpy).toHaveBeenCalledWith('碰什么碰！')

    // Custom non-phrase text should NOT trigger quick chat voice
    chatVoiceSpy.mockClear()
    act(() => {
      ws.emitMessage({
        type: 'table.chat',
        data: {
          id: 'chat-2',
          roomCode: '654321',
          seatIndex: 1,
          nickname: '牌友B',
          text: '自定义文字消息',
          quick: false,
          sentAt: new Date().toISOString(),
        },
      })
    })
    expect(chatVoiceSpy).not.toHaveBeenCalled()

    chatVoiceSpy.mockRestore()
    discardSpy.mockRestore()
    callSpy.mockRestore()
  })

  it('waits for suspended or interrupted AudioContext to resume before scheduling SFX', async () => {
    const startMock = vi.fn()
    const oscMock = {
      type: 'sine',
      frequency: { setValueAtTime: vi.fn(), exponentialRampToValueAtTime: vi.fn() },
      connect: vi.fn(),
      start: startMock,
      stop: vi.fn(),
    }
    const gainMock = {
      gain: { setValueAtTime: vi.fn(), linearRampToValueAtTime: vi.fn(), exponentialRampToValueAtTime: vi.fn() },
      connect: vi.fn(),
    }
    const filterMock = {
      type: 'bandpass',
      frequency: { setValueAtTime: vi.fn() },
      Q: { setValueAtTime: vi.fn() },
      connect: vi.fn(),
    }
    const bufferSrcMock = {
      buffer: null,
      connect: vi.fn(),
      start: startMock,
      stop: vi.fn(),
    }
    const resumeControl: { fire?: () => void } = {}
    const fakeCtx: Record<string, unknown> = {
      state: 'interrupted',
      currentTime: 0,
      sampleRate: 44100,
      destination: {},
      resume: vi.fn(
        () =>
          new Promise<void>((resolve) => {
            resumeControl.fire = () => {
              fakeCtx.state = 'running'
              fakeCtx.currentTime = 1.25
              resolve()
            }
          }),
      ),
      createOscillator: vi.fn(() => oscMock),
      createGain: vi.fn(() => gainMock),
      createBiquadFilter: vi.fn(() => filterMock),
      createBuffer: vi.fn(() => ({ getChannelData: () => new Float32Array(128) })),
      createBufferSource: vi.fn(() => bufferSrcMock),
    }

    const originalAudioContext = window.AudioContext
    ;(window as unknown as Record<string, unknown>).AudioContext = vi.fn(() => fakeCtx)
    try {
      sound.setSoundConfig({ enabled: true, voicePack: 'mandarin', volume: 0.85 })
      sound.playTileDiscard()
      expect(fakeCtx.resume).toHaveBeenCalled()
      // Must NOT schedule while context is still interrupted
      expect(startMock).not.toHaveBeenCalled()

      resumeControl.fire?.()
      await waitFor(() => {
        expect(startMock).toHaveBeenCalled()
      })
    } finally {
      ;(window as unknown as Record<string, unknown>).AudioContext = originalAudioContext
    }
  })
})
