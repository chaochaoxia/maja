import type { Room, RuleSet } from '../types/protocol'

type RoomEnvelope = {
  room: Room
  playerId: string
  playerToken: string
}

async function readJSONOrThrow<T>(response: Response): Promise<T> {
  const payload = await response.json()
  if (!response.ok) {
    const message = typeof payload?.error === 'string' ? payload.error : 'request failed'
    throw new Error(message)
  }
  return payload as T
}

async function postRoomAction(roomCode: string, path: string, playerToken: string): Promise<Room> {
  const response = await fetch(`/api/rooms/${roomCode}${path}`, {
    method: 'POST',
    headers: {
      Authorization: `Bearer ${playerToken}`,
    },
  })
  return readJSONOrThrow<Room>(response)
}

export async function createSoloMatch(payload: { nickname: string; totalRounds: number; avatar?: string; ruleSet?: RuleSet }) {
  const response = await fetch('/api/rooms/solo', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
  return readJSONOrThrow<RoomEnvelope>(response)
}

export async function createRoom(payload: { nickname: string; totalRounds: number; avatar?: string; ruleSet?: RuleSet }) {
  const response = await fetch('/api/rooms', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
  return readJSONOrThrow<RoomEnvelope>(response)
}

export async function joinRoom(payload: { roomCode: string; nickname: string; avatar?: string }) {
  const response = await fetch('/api/rooms/join', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
  return readJSONOrThrow<RoomEnvelope>(response)
}

export async function selectSeat(roomCode: string, playerToken: string, seatIndex: number): Promise<Room> {
  const response = await fetch(`/api/rooms/${roomCode}/seat`, {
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
  const response = await fetch(`/api/rooms/${roomCode}/avatar`, {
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
  const response = await fetch(`/api/rooms/${roomCode}`)
  return readJSONOrThrow<Room>(response)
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
  const response = await fetch(`/api/rooms/${roomCode}/dismiss`, {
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
