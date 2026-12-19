import { readAuthToken } from '../app/auth-context'
import { resolveApiUrl } from './server'
import type { Room, RuleSet, UserProfile } from '../types/protocol'

type RoomEnvelope = {
  room: Room
  playerId: string
  playerToken: string
}

type AuthEnvelope = {
  user: UserProfile
  authToken: string
}

function authHeaders(extra: Record<string, string> = {}): Record<string, string> {
  const headers: Record<string, string> = { ...extra }
  const token = readAuthToken()
  if (token) {
    headers['X-Auth-Token'] = token
  }
  return headers
}

async function readJSONOrThrow<T>(response: Response): Promise<T> {
  const raw = await response.text()
  let payload: Record<string, unknown> | null = null
  if (raw) {
    try {
      payload = JSON.parse(raw) as Record<string, unknown>
    } catch {
      payload = null
    }
  }
  if (!response.ok) {
    const message =
      typeof payload?.error === 'string' && payload.error.trim()
        ? payload.error
        : response.status >= 500
          ? '服务暂不可用，请稍后重试'
          : '请求失败'
    throw new Error(message)
  }
  return (payload ?? {}) as T
}

async function postRoomAction(roomCode: string, path: string, playerToken: string): Promise<Room> {
  const response = await fetch(resolveApiUrl(`/api/rooms/${roomCode}${path}`), {
    method: 'POST',
    headers: {
      Authorization: `Bearer ${playerToken}`,
    },
  })
  return readJSONOrThrow<Room>(response)
}

export async function registerAccount(payload: {
  username: string
  password: string
  confirmPassword: string
  nickname: string
  avatar?: string
}): Promise<AuthEnvelope> {
  const response = await fetch(resolveApiUrl('/api/auth/register'), {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
  return readJSONOrThrow<AuthEnvelope>(response)
}

export async function loginAccount(payload: { username: string; password: string }): Promise<AuthEnvelope> {
  const response = await fetch(resolveApiUrl('/api/auth/login'), {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
  return readJSONOrThrow<AuthEnvelope>(response)
}

export async function logoutAccount(): Promise<void> {
  const token = readAuthToken()
  if (!token) {
    return
  }
  await fetch(resolveApiUrl('/api/auth/logout'), {
    method: 'POST',
    headers: { 'X-Auth-Token': token },
  })
}

export async function fetchCurrentUser(): Promise<UserProfile> {
  const response = await fetch(resolveApiUrl('/api/auth/me'), {
    headers: authHeaders(),
  })
  const data = await readJSONOrThrow<{ user: UserProfile }>(response)
  return data.user
}

export async function updateAccountProfile(payload: { nickname?: string; avatar?: string }): Promise<UserProfile> {
  const response = await fetch(resolveApiUrl('/api/account/profile'), {
    method: 'PUT',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify(payload),
  })
  const data = await readJSONOrThrow<{ user: UserProfile }>(response)
  return data.user
}

export async function changeAccountPassword(payload: {
  oldPassword: string
  newPassword: string
  confirmPassword: string
}): Promise<void> {
  const response = await fetch(resolveApiUrl('/api/account/password'), {
    method: 'PUT',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify(payload),
  })
  await readJSONOrThrow<{ ok?: boolean }>(response)
}

export async function createSoloMatch(payload: { nickname: string; totalRounds: number; avatar?: string; ruleSet?: RuleSet }) {
  const response = await fetch(resolveApiUrl('/api/rooms/solo'), {
    method: 'POST',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify(payload),
  })
  return readJSONOrThrow<RoomEnvelope>(response)
}

export async function createRoom(payload: { nickname: string; totalRounds: number; avatar?: string; ruleSet?: RuleSet }) {
  const response = await fetch(resolveApiUrl('/api/rooms'), {
    method: 'POST',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify(payload),
  })
  return readJSONOrThrow<RoomEnvelope>(response)
}

export async function joinRoom(payload: { roomCode: string; nickname: string; avatar?: string }) {
  const response = await fetch(resolveApiUrl('/api/rooms/join'), {
    method: 'POST',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify(payload),
  })
  return readJSONOrThrow<RoomEnvelope>(response)
}

export async function selectSeat(roomCode: string, playerToken: string, seatIndex: number): Promise<Room> {
  const response = await fetch(resolveApiUrl(`/api/rooms/${roomCode}/seat`), {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${playerToken}`,
    },
    body: JSON.stringify({ seatIndex }),
  })
  return readJSONOrThrow<Room>(response)
}

export async function selectAvatar(roomCode: string, playerToken: string, avatar: string): Promise<Room> {
  const response = await fetch(resolveApiUrl(`/api/rooms/${roomCode}/avatar`), {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${playerToken}`,
    },
    body: JSON.stringify({ avatar }),
  })
  return readJSONOrThrow<Room>(response)
}

export async function getRoom(roomCode: string): Promise<Room> {
  const response = await fetch(resolveApiUrl(`/api/rooms/${roomCode}`))
  return readJSONOrThrow<Room>(response)
}

export type RoomProbeStatus = 'ok' | 'expired' | 'unreachable'

export async function probeRoomStatus(roomCode: string, playerId?: string): Promise<RoomProbeStatus> {
  try {
    const response = await fetch(resolveApiUrl(`/api/rooms/${roomCode}`))
    if (response.status === 404 || response.status === 410) {
      return 'expired'
    }
    if (!response.ok) {
      return 'unreachable'
    }
    const room = (await response.json()) as Room
    if (room.status === 'finished') {
      return 'expired'
    }
    if (playerId && Array.isArray(room.seats) && !room.seats.some((seat) => seat.playerId === playerId)) {
      return 'expired'
    }
    return 'ok'
  } catch {
    return 'unreachable'
  }
}

export async function startMatch(roomCode: string, playerToken: string): Promise<Room> {
  return postRoomAction(roomCode, '/start', playerToken)
}

export async function leaveRoom(roomCode: string, playerToken: string): Promise<Room> {
  return postRoomAction(roomCode, '/leave', playerToken)
}

export async function startNextRound(roomCode: string, playerToken: string): Promise<Room> {
  return postRoomAction(roomCode, '/rounds/next', playerToken)
}

export async function dismissRoom(roomCode: string, playerToken: string): Promise<void> {
  const response = await fetch(resolveApiUrl(`/api/rooms/${roomCode}/dismiss`), {
    method: 'POST',
    headers: {
      Authorization: `Bearer ${playerToken}`,
    },
  })
  if (!response.ok) {
    let message = 'request failed'
    try {
      const payload = (await response.json()) as { error?: string }
      if (typeof payload.error === 'string') {
        message = payload.error
      }
    } catch {
      message = 'request failed'
    }
    throw new Error(message)
  }
}
