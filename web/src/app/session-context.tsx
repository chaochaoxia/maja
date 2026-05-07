const PLAYER_ID_KEY = 'maja.playerId'
const PLAYER_TOKEN_KEY = 'maja.playerToken'
const ROOM_CODE_KEY = 'maja.roomCode'

export type SessionSnapshot = {
  playerId: string
  playerToken: string
  roomCode: string
}

export function readSession(): SessionSnapshot | null {
  const playerId = localStorage.getItem(PLAYER_ID_KEY)
  const playerToken = localStorage.getItem(PLAYER_TOKEN_KEY)
  const roomCode = localStorage.getItem(ROOM_CODE_KEY)
  if (!playerId || !playerToken || !roomCode) {
    return null
  }
  return { playerId, playerToken, roomCode }
}

export function writeSession(session: SessionSnapshot) {
  localStorage.setItem(PLAYER_ID_KEY, session.playerId)
  localStorage.setItem(PLAYER_TOKEN_KEY, session.playerToken)
  localStorage.setItem(ROOM_CODE_KEY, session.roomCode)
}

export function clearSession() {
  localStorage.removeItem(PLAYER_ID_KEY)
  localStorage.removeItem(PLAYER_TOKEN_KEY)
  localStorage.removeItem(ROOM_CODE_KEY)
}
