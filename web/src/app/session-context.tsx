const PLAYER_TOKEN_KEY = 'maja.playerToken'
const ROOM_CODE_KEY = 'maja.roomCode'

export type SessionSnapshot = {
  playerToken: string
  roomCode: string
}

export function readSession(): SessionSnapshot | null {
  const playerToken = localStorage.getItem(PLAYER_TOKEN_KEY)
  const roomCode = localStorage.getItem(ROOM_CODE_KEY)
  if (!playerToken || !roomCode) {
    return null
  }
  return { playerToken, roomCode }
}

export function writeSession(session: SessionSnapshot) {
  localStorage.setItem(PLAYER_TOKEN_KEY, session.playerToken)
  localStorage.setItem(ROOM_CODE_KEY, session.roomCode)
}

export function clearSession() {
  localStorage.removeItem(PLAYER_TOKEN_KEY)
  localStorage.removeItem(ROOM_CODE_KEY)
}
