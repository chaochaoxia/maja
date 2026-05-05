import type { Room } from '../types/protocol'

export async function createRoom(payload: { nickname: string; totalRounds: number }) {
  const response = await fetch('/api/rooms', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
  return response.json()
}

export async function joinRoom(payload: { roomCode: string; nickname: string }) {
  const response = await fetch('/api/rooms/join', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
  return response.json()
}

export async function getRoom(roomCode: string): Promise<Room> {
  const response = await fetch(`/api/rooms/${roomCode}`)
  return response.json()
}
