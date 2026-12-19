import { resolveWsUrl } from './server'

export function connectRoomSocket(roomCode: string, playerToken: string) {
  const url = resolveWsUrl(`/ws/rooms/${roomCode}?token=${encodeURIComponent(playerToken)}`)
  return new WebSocket(url)
}
