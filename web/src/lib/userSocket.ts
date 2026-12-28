import { readAuthToken } from '../app/auth-context'
import { resolveWsUrl } from './server'
import type { DirectMessage, FriendProfile, FriendRequestItem, RoomInvitePayload } from '../types/protocol'

export const SOCIAL_EVENTS = {
  FRIEND_REQUEST: 'maja:social:friend-request',
  FRIEND_ACCEPTED: 'maja:social:friend-accepted',
  DM_MESSAGE: 'maja:social:dm-message',
  ROOM_INVITE: 'maja:social:room-invite',
} as const

type UserSocketEvent =
  | { type: 'friend.request'; data: FriendRequestItem }
  | { type: 'friend.accepted'; data: FriendProfile }
  | { type: 'dm.message'; data: DirectMessage }
  | { type: 'room.invite'; data: RoomInvitePayload }

export function startUserSocialSocket(): () => void {
  if (typeof window === 'undefined' || typeof WebSocket === 'undefined') {
    return () => {}
  }

  let disposed = false
  let ws: WebSocket | null = null
  let reconnectTimer: number | null = null
  let attempt = 0

  const scheduleReconnect = () => {
    if (disposed || reconnectTimer !== null) {
      return
    }
    const token = readAuthToken()
    if (!token) {
      return
    }
    const delay = Math.min(12_000, 1500 * Math.pow(1.6, attempt))
    attempt += 1
    reconnectTimer = window.setTimeout(() => {
      reconnectTimer = null
      connect()
    }, delay)
  }

  const connect = () => {
    if (disposed) {
      return
    }
    const token = readAuthToken()
    if (!token) {
      return
    }
    try {
      const url = resolveWsUrl(`/ws/user?token=${encodeURIComponent(token)}`)
      const socket = new WebSocket(url)
      ws = socket

      socket.addEventListener('open', () => {
        attempt = 0
      })

      socket.addEventListener('message', (event) => {
        try {
          const payload = JSON.parse(String(event.data)) as UserSocketEvent
          if (payload.type === 'friend.request') {
            window.dispatchEvent(new CustomEvent(SOCIAL_EVENTS.FRIEND_REQUEST, { detail: payload.data }))
          } else if (payload.type === 'friend.accepted') {
            window.dispatchEvent(new CustomEvent(SOCIAL_EVENTS.FRIEND_ACCEPTED, { detail: payload.data }))
          } else if (payload.type === 'dm.message') {
            window.dispatchEvent(new CustomEvent(SOCIAL_EVENTS.DM_MESSAGE, { detail: payload.data }))
          } else if (payload.type === 'room.invite') {
            window.dispatchEvent(new CustomEvent(SOCIAL_EVENTS.ROOM_INVITE, { detail: payload.data }))
          }
        } catch {
          // ignore malformed messages
        }
      })

      socket.addEventListener('close', () => {
        if (ws === socket) {
          ws = null
        }
        scheduleReconnect()
      })

      socket.addEventListener('error', () => {
        try {
          socket.close()
        } catch {
          // ignore
        }
      })
    } catch {
      scheduleReconnect()
    }
  }

  connect()

  // Periodically check if authToken appeared after login
  const pollTimer = window.setInterval(() => {
    if (disposed) return
    const token = readAuthToken()
    if (token && !ws && reconnectTimer === null) {
      attempt = 0
      connect()
    } else if (!token && ws) {
      ws.close()
      ws = null
    }
  }, 2500)

  return () => {
    disposed = true
    window.clearInterval(pollTimer)
    if (reconnectTimer !== null) {
      window.clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
    if (ws) {
      try {
        ws.close()
      } catch {
        // ignore
      }
      ws = null
    }
  }
}
