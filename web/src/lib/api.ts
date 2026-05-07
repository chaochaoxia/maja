import type { Room } from '../types/protocol'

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

export async function createRoom(payload: { nickname: string; totalRounds: number }) {
  const response = await fetch('/api/rooms', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
  return readJSONOrThrow<RoomEnvelope>(response)
}

export async function joinRoom(payload: { roomCode: string; nickname: string }) {
  const response = await fetch('/api/rooms/join', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
  return readJSONOrThrow<RoomEnvelope>(response)
}

export async function getRoom(roomCode: string): Promise<Room> {
  const response = await fetch(`/api/rooms/${roomCode}`)
  return readJSONOrThrow<Room>(response)
}
