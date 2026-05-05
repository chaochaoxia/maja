export function connectRoomSocket(roomCode: string, playerToken: string) {
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const url = `${protocol}//${window.location.host}/ws/rooms/${roomCode}?token=${encodeURIComponent(playerToken)}`
  return new WebSocket(url)
}
