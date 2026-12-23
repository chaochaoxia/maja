export const WS_CLOSE_SUPERSEDED = 4009

export type ResilientSocketCallbacks = {
  connect: () => WebSocket
  onOpen?: (socket: WebSocket) => void
  onMessage: (event: MessageEvent<string>, socket: WebSocket) => void
  onDisconnect?: () => void
  onSuperseded?: () => void
  onSocketChange?: (socket: WebSocket | null) => void
  /** Backoff delays in ms between automatic reconnect attempts. */
  backoffDelaysMs?: number[]
  /** If page was hidden for at least this long (ms), proactively refresh socket on iOS/mobile resume. */
  backgroundRefreshMs?: number
}

export type ResilientSocketController = {
  reconnectNow: () => void
  stop: () => void
  dispose: () => void
}

const DEFAULT_BACKOFF_MS = [1000, 2000, 3000, 5000]
const DEFAULT_BACKGROUND_REFRESH_MS = 2000

function isSocketDead(socket: WebSocket | null): boolean {
  if (!socket) {
    return true
  }
  const readyState = (socket as { readyState?: number }).readyState
  if (typeof readyState !== 'number') {
    return false
  }
  // WebSocket.CLOSING = 2, WebSocket.CLOSED = 3
  return readyState >= 2
}

/**
 * Manages a room WebSocket lifecycle with:
 * 1. Deferred initial connect (StrictMode-safe).
 * 2. Exponential-backoff automatic reconnect on drop.
 * 3. Instant reconnect & stale-socket recovery on iOS/mobile foreground resume
 *    (visibilitychange / pageshow / online).
 */
export function createResilientRoomSocket(options: ResilientSocketCallbacks): ResilientSocketController {
  const backoffDelays = options.backoffDelaysMs ?? DEFAULT_BACKOFF_MS
  const backgroundRefreshMs = options.backgroundRefreshMs ?? DEFAULT_BACKGROUND_REFRESH_MS

  let disposed = false
  let stopped = false
  let activeSocket: WebSocket | null = null
  let retryTimer: number | undefined
  let attempt = 0
  let disconnected = false
  let hiddenAt: number | null = null

  const clearRetryTimer = () => {
    if (retryTimer !== undefined) {
      window.clearTimeout(retryTimer)
      retryTimer = undefined
    }
  }

  const detachActiveSocket = (shouldClose: boolean) => {
    const prev = activeSocket
    activeSocket = null
    options.onSocketChange?.(null)
    if (prev && shouldClose) {
      try {
        prev.close()
      } catch {
        // Ignore close errors on already-closed sockets.
      }
    }
  }

  const scheduleReconnect = () => {
    if (disposed || stopped || retryTimer !== undefined) {
      return
    }
    const delay = backoffDelays[Math.min(attempt, backoffDelays.length - 1)] ?? 3000
    attempt += 1
    retryTimer = window.setTimeout(() => {
      retryTimer = undefined
      openSocket()
    }, delay)
  }

  const handleDrop = (socket: WebSocket) => {
    if (disposed || socket !== activeSocket) {
      return
    }
    activeSocket = null
    disconnected = true
    options.onSocketChange?.(null)
    options.onDisconnect?.()
    if (!stopped) {
      scheduleReconnect()
    }
  }

  const openSocket = () => {
    if (disposed || stopped) {
      return
    }
    clearRetryTimer()
    detachActiveSocket(true)

    const socket = options.connect()
    activeSocket = socket
    options.onSocketChange?.(socket)

    socket.onopen = () => {
      if (disposed || socket !== activeSocket) {
        return
      }
      attempt = 0
      disconnected = false
      options.onOpen?.(socket)
    }

    socket.onmessage = (event) => {
      if (disposed || socket !== activeSocket) {
        return
      }
      attempt = 0
      disconnected = false
      options.onMessage(event as MessageEvent<string>, socket)
    }

    socket.onerror = () => {
      handleDrop(socket)
    }

    socket.onclose = (event) => {
      if (disposed || socket !== activeSocket) {
        return
      }
      if ((event as CloseEvent | undefined)?.code === WS_CLOSE_SUPERSEDED) {
        stopped = true
        clearRetryTimer()
        activeSocket = null
        disconnected = true
        options.onSocketChange?.(null)
        options.onSuperseded?.()
        return
      }
      handleDrop(socket)
    }
  }

  const reconnectNow = () => {
    if (disposed || stopped) {
      return
    }
    attempt = 0
    clearRetryTimer()
    openSocket()
  }

  const handleForegroundResume = (force = false) => {
    if (disposed || stopped) {
      return
    }
    const hiddenDuration = hiddenAt !== null ? Date.now() - hiddenAt : 0
    hiddenAt = null

    if (force || disconnected || isSocketDead(activeSocket) || hiddenDuration >= backgroundRefreshMs) {
      reconnectNow()
    }
  }

  const onVisibilityChange = () => {
    if (document.visibilityState === 'hidden') {
      hiddenAt = Date.now()
      return
    }
    if (document.visibilityState === 'visible') {
      handleForegroundResume(false)
    }
  }

  const onPageHide = () => {
    hiddenAt = Date.now()
  }

  const onPageShow = (event: PageTransitionEvent) => {
    if (event.persisted) {
      handleForegroundResume(true)
    } else if (hiddenAt !== null) {
      handleForegroundResume(false)
    }
  }

  const onOnline = () => {
    if (disconnected || isSocketDead(activeSocket)) {
      handleForegroundResume(true)
    }
  }

  document.addEventListener('visibilitychange', onVisibilityChange)
  window.addEventListener('pagehide', onPageHide)
  window.addEventListener('pageshow', onPageShow)
  window.addEventListener('online', onOnline)

  const initialTimer = window.setTimeout(() => {
    openSocket()
  }, 0)

  const stop = () => {
    stopped = true
    clearRetryTimer()
  }

  const dispose = () => {
    disposed = true
    stopped = true
    window.clearTimeout(initialTimer)
    clearRetryTimer()
    document.removeEventListener('visibilitychange', onVisibilityChange)
    window.removeEventListener('pagehide', onPageHide)
    window.removeEventListener('pageshow', onPageShow)
    window.removeEventListener('online', onOnline)
    detachActiveSocket(true)
  }

  return {
    reconnectNow,
    stop,
    dispose,
  }
}
