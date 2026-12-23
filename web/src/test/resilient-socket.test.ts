import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { WS_CLOSE_SUPERSEDED, createResilientRoomSocket } from '../lib/resilientSocket'

type MockSocket = {
  readyState: number
  close: ReturnType<typeof vi.fn>
  onopen: (() => void) | null
  onmessage: ((event: MessageEvent<string>) => void) | null
  onerror: (() => void) | null
  onclose: ((event?: Partial<CloseEvent>) => void) | null
}

function makeMockSocket(readyState = 1): MockSocket {
  return {
    readyState,
    close: vi.fn(),
    onopen: null,
    onmessage: null,
    onerror: null,
    onclose: null,
  }
}

describe('createResilientRoomSocket', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.useRealTimers()
    Object.defineProperty(document, 'visibilityState', {
      configurable: true,
      value: 'visible',
    })
  })

  it('reconnects automatically with backoff after unexpected socket close', () => {
    const sockets = [makeMockSocket(), makeMockSocket()]
    let idx = 0
    const onDisconnect = vi.fn()
    const onOpen = vi.fn()

    const controller = createResilientRoomSocket({
      connect: () => sockets[idx++] as unknown as WebSocket,
      onOpen,
      onMessage: vi.fn(),
      onDisconnect,
      backoffDelaysMs: [1000, 2000],
    })

    vi.advanceTimersByTime(0)
    expect(idx).toBe(1)
    sockets[0].onopen?.()
    expect(onOpen).toHaveBeenCalledTimes(1)

    // Drop connection (simulate both onerror + onclose firing together)
    sockets[0].onerror?.()
    sockets[0].onclose?.()
    expect(onDisconnect).toHaveBeenCalledTimes(1)

    vi.advanceTimersByTime(999)
    expect(idx).toBe(1)

    vi.advanceTimersByTime(1)
    expect(idx).toBe(2)
    sockets[1].onopen?.()
    expect(onOpen).toHaveBeenCalledTimes(2)

    controller.dispose()
  })

  it('immediately refreshes stale socket when returning from iOS background', () => {
    const sockets = [makeMockSocket(1), makeMockSocket(1)]
    let idx = 0

    const controller = createResilientRoomSocket({
      connect: () => sockets[idx++] as unknown as WebSocket,
      onMessage: vi.fn(),
      backgroundRefreshMs: 2000,
    })

    vi.advanceTimersByTime(0)
    expect(idx).toBe(1)
    sockets[0].onopen?.()

    // Simulate switching to WeChat for 5 seconds
    Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'hidden' })
    document.dispatchEvent(new Event('visibilitychange'))

    vi.advanceTimersByTime(5000)

    // Return to foreground — should close stale socket and open a fresh one immediately
    Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'visible' })
    document.dispatchEvent(new Event('visibilitychange'))

    expect(sockets[0].close).toHaveBeenCalledTimes(1)
    expect(idx).toBe(2)

    controller.dispose()
  })

  it('supports manual reconnectNow and stops reconnecting after stop()', () => {
    const sockets = [makeMockSocket(3), makeMockSocket(1)]
    let idx = 0

    const controller = createResilientRoomSocket({
      connect: () => sockets[idx++] as unknown as WebSocket,
      onMessage: vi.fn(),
      backoffDelaysMs: [5000],
    })

    vi.advanceTimersByTime(0)
    expect(idx).toBe(1)

    sockets[0].onclose?.()
    controller.reconnectNow()
    expect(idx).toBe(2)

    controller.stop()
    sockets[1].onclose?.()
    vi.advanceTimersByTime(10000)
    expect(idx).toBe(2)

    controller.dispose()
  })

  it('stops auto-reconnecting and notifies onSuperseded when closed with 4009', () => {
    const sockets = [makeMockSocket(1), makeMockSocket(1)]
    let idx = 0
    const onSuperseded = vi.fn()
    const onDisconnect = vi.fn()

    const controller = createResilientRoomSocket({
      connect: () => sockets[idx++] as unknown as WebSocket,
      onMessage: vi.fn(),
      onDisconnect,
      onSuperseded,
      backoffDelaysMs: [1000],
    })

    vi.advanceTimersByTime(0)
    expect(idx).toBe(1)
    sockets[0].onopen?.()

    sockets[0].onclose?.({ code: WS_CLOSE_SUPERSEDED })
    expect(onSuperseded).toHaveBeenCalledTimes(1)
    expect(onDisconnect).not.toHaveBeenCalled()

    vi.advanceTimersByTime(10000)
    expect(idx).toBe(1)

    controller.dispose()
  })
})
