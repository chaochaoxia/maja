import { readAuthToken } from '../app/auth-context'
import { resolveApiUrl } from './server'
import type {
  ActiveRoomInfo,
  AdminOverview,
  AdminReplayRoundInfo,
  AdminRoomItem,
  AdminRoundReplay,
  ContinueVote,
  DirectMessage,
  FriendProfile,
  FriendRelation,
  FriendRequestItem,
  LeaderboardResponse,
  MatchSummary,
  OnlineRoomItem,
  Room,
  RoomInvitePayload,
  RoomRuleConfig,
  RuleSet,
  UserMatchHistoryResponse,
  UserProfile,
} from '../types/protocol'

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
    const err = new Error(message) as Error & { status?: number }
    err.status = response.status
    throw err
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

export async function checkUsernameAvailability(
  username: string,
): Promise<{ available: boolean; message: string }> {
  const response = await fetch(resolveApiUrl(`/api/auth/check-username?username=${encodeURIComponent(username)}`))
  return readJSONOrThrow<{ available: boolean; message: string }>(response)
}

export async function fetchFriends(): Promise<{ friends: FriendProfile[]; requests: FriendRequestItem[] }> {
  const response = await fetch(resolveApiUrl('/api/friends'), {
    headers: authHeaders(),
  })
  return readJSONOrThrow<{ friends: FriendProfile[]; requests: FriendRequestItem[] }>(response)
}

export async function searchFriend(query: string): Promise<FriendProfile> {
  const response = await fetch(resolveApiUrl(`/api/friends/search?q=${encodeURIComponent(query)}`), {
    headers: authHeaders(),
  })
  const data = await readJSONOrThrow<{ user: FriendProfile }>(response)
  return data.user
}

export async function getFriendRelation(userId: string): Promise<FriendRelation> {
  const response = await fetch(resolveApiUrl(`/api/friends/relation/${encodeURIComponent(userId)}`), {
    headers: authHeaders(),
  })
  const data = await readJSONOrThrow<{ relation: FriendRelation }>(response)
  return data.relation
}

export async function sendFriendRequest(targetUserId: string): Promise<{ autoAccepted: boolean }> {
  const response = await fetch(resolveApiUrl('/api/friends/requests'), {
    method: 'POST',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify({ targetUserId }),
  })
  return readJSONOrThrow<{ autoAccepted: boolean }>(response)
}

export async function respondFriendRequest(fromUserId: string, accept: boolean): Promise<void> {
  const response = await fetch(resolveApiUrl('/api/friends/requests/respond'), {
    method: 'POST',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify({ fromUserId, accept }),
  })
  await readJSONOrThrow(response)
}

export async function removeFriend(userId: string): Promise<void> {
  const response = await fetch(resolveApiUrl(`/api/friends/${encodeURIComponent(userId)}`), {
    method: 'DELETE',
    headers: authHeaders(),
  })
  if (!response.ok) {
    await readJSONOrThrow(response)
  }
}

export async function fetchDirectMessages(friendUserId: string, limit = 60): Promise<DirectMessage[]> {
  const response = await fetch(
    resolveApiUrl(`/api/dm/${encodeURIComponent(friendUserId)}?limit=${encodeURIComponent(String(limit))}`),
    { headers: authHeaders() },
  )
  const data = await readJSONOrThrow<{ messages: DirectMessage[] }>(response)
  return data.messages ?? []
}

export async function sendDirectMessage(
  friendUserId: string,
  payload: { msgType: 'text' | 'voice'; content?: string; audioUrl?: string; audioDurationMs?: number },
): Promise<DirectMessage> {
  const response = await fetch(resolveApiUrl(`/api/dm/${encodeURIComponent(friendUserId)}`), {
    method: 'POST',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify(payload),
  })
  const data = await readJSONOrThrow<{ message: DirectMessage }>(response)
  return data.message
}

export async function inviteFriendToRoom(
  roomCode: string,
  targetUserId: string,
): Promise<{ message: DirectMessage; invite: RoomInvitePayload }> {
  const response = await fetch(resolveApiUrl(`/api/rooms/${encodeURIComponent(roomCode)}/invite`), {
    method: 'POST',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify({ targetUserId }),
  })
  return readJSONOrThrow<{ message: DirectMessage; invite: RoomInvitePayload }>(response)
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

export async function fetchUserMatchHistory(limit = 30): Promise<UserMatchHistoryResponse> {
  const response = await fetch(resolveApiUrl(`/api/account/history?limit=${encodeURIComponent(String(limit))}`), {
    headers: authHeaders(),
  })
  return readJSONOrThrow<UserMatchHistoryResponse>(response)
}

export async function uploadVoiceClip(
  blob: Blob,
  durationMs: number,
  scope: 'table' | 'dm' = 'table',
): Promise<{ audioUrl: string; durationMs: number }> {
  const ext = blob.type.includes('mp4') || blob.type.includes('m4a') || blob.type.includes('aac')
    ? 'm4a'
    : blob.type.includes('ogg')
      ? 'ogg'
      : 'webm'
  const form = new FormData()
  form.append('scope', scope)
  form.append('durationMs', String(Math.round(durationMs)))
  form.append('file', blob, `voice.${ext}`)
  const response = await fetch(resolveApiUrl('/api/voice/upload'), {
    method: 'POST',
    headers: authHeaders(),
    body: form,
  })
  return readJSONOrThrow<{ audioUrl: string; durationMs: number }>(response)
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

export async function createSoloMatch(payload: {
  nickname: string
  totalRounds: number
  avatar?: string
  ruleSet?: RuleSet
  ruleConfig?: RoomRuleConfig
  botCount?: number
  botDifficulty?: 'easy' | 'normal' | 'hard'
}) {
  const response = await fetch(resolveApiUrl('/api/rooms/solo'), {
    method: 'POST',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify(payload),
  })
  return readJSONOrThrow<RoomEnvelope>(response)
}

export async function createRoom(payload: {
  nickname: string
  totalRounds: number
  avatar?: string
  ruleSet?: RuleSet
  ruleConfig?: RoomRuleConfig
  password?: string
}) {
  const response = await fetch(resolveApiUrl('/api/rooms'), {
    method: 'POST',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify(payload),
  })
  return readJSONOrThrow<RoomEnvelope>(response)
}

export async function joinRoom(payload: { roomCode: string; nickname: string; avatar?: string; password?: string }) {
  const response = await fetch(resolveApiUrl('/api/rooms/join'), {
    method: 'POST',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify(payload),
  })
  return readJSONOrThrow<RoomEnvelope>(response)
}

export async function listOnlineRooms(params?: { q?: string; ruleSet?: RuleSet | '' }): Promise<OnlineRoomItem[]> {
  const search = new URLSearchParams()
  if (params?.q?.trim()) {
    search.set('q', params.q.trim())
  }
  if (params?.ruleSet) {
    search.set('ruleSet', params.ruleSet)
  }
  const query = search.toString()
  const response = await fetch(resolveApiUrl(`/api/rooms/online${query ? `?${query}` : ''}`))
  const data = await readJSONOrThrow<{ rooms?: OnlineRoomItem[] }>(response)
  return Array.isArray(data.rooms) ? data.rooms : []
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

export async function fetchActiveRoom(fallback?: {
  roomCode: string
  playerToken: string
}): Promise<ActiveRoomInfo | null> {
  const headers = authHeaders()
  const params = new URLSearchParams()
  if (fallback?.roomCode && fallback?.playerToken) {
    params.set('roomCode', fallback.roomCode)
    headers['X-Player-Token'] = fallback.playerToken
  }
  const query = params.toString()
  const response = await fetch(resolveApiUrl(`/api/rooms/active${query ? `?${query}` : ''}`), {
    headers,
  })
  const data = await readJSONOrThrow<{ activeRoom?: ActiveRoomInfo | null }>(response)
  return data.activeRoom ?? null
}

export type RoomProbeStatus = 'ok' | 'expired' | 'unreachable'

export async function probeRoomStatus(
  roomCode: string,
  playerId?: string,
  options?: { allowFinished?: boolean },
): Promise<RoomProbeStatus> {
  try {
    const response = await fetch(resolveApiUrl(`/api/rooms/${roomCode}`))
    if (response.status === 404 || response.status === 410) {
      return 'expired'
    }
    if (!response.ok) {
      return 'unreachable'
    }
    const room = (await response.json()) as Room
    if (room.status === 'finished' && !options?.allowFinished) {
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

export async function transferOwner(roomCode: string, playerToken: string, targetSeatIndex: number): Promise<Room> {
  const response = await fetch(resolveApiUrl(`/api/rooms/${roomCode}/transfer-owner`), {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${playerToken}`,
    },
    body: JSON.stringify({ targetSeatIndex }),
  })
  return readJSONOrThrow<Room>(response)
}

export async function addRoomBot(
  roomCode: string,
  playerToken: string,
  seatIndex: number,
  difficulty?: 'easy' | 'normal' | 'hard',
): Promise<Room> {
  const response = await fetch(resolveApiUrl(`/api/rooms/${roomCode}/bots`), {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${playerToken}`,
    },
    body: JSON.stringify({ seatIndex, ...(difficulty ? { difficulty } : {}) }),
  })
  return readJSONOrThrow<Room>(response)
}

export async function removeRoomBot(roomCode: string, playerToken: string, seatIndex: number): Promise<Room> {
  const response = await fetch(resolveApiUrl(`/api/rooms/${roomCode}/bots/${seatIndex}`), {
    method: 'DELETE',
    headers: {
      Authorization: `Bearer ${playerToken}`,
    },
  })
  return readJSONOrThrow<Room>(response)
}

export async function finishMatchEarly(roomCode: string, playerToken: string): Promise<MatchSummary> {
  const response = await fetch(resolveApiUrl(`/api/rooms/${roomCode}/finish`), {
    method: 'POST',
    headers: {
      Authorization: `Bearer ${playerToken}`,
    },
  })
  return readJSONOrThrow<MatchSummary>(response)
}

export async function setSoloRoomPaused(roomCode: string, playerToken: string, paused: boolean): Promise<{ paused: boolean }> {
  const response = await fetch(resolveApiUrl(`/api/rooms/${roomCode}/pause`), {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${playerToken}`,
    },
    body: JSON.stringify({ paused }),
  })
  return readJSONOrThrow<{ paused: boolean }>(response)
}

export async function proposeContinue(roomCode: string, playerToken: string, addedRounds: 4 | 8 | 16): Promise<ContinueVote> {
  const response = await fetch(resolveApiUrl(`/api/rooms/${roomCode}/continue/propose`), {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${playerToken}`,
    },
    body: JSON.stringify({ addedRounds }),
  })
  return readJSONOrThrow<ContinueVote>(response)
}

export async function respondContinue(
  roomCode: string,
  playerToken: string,
  voteId: string,
  decision: 'agree' | 'reject',
): Promise<ContinueVote> {
  const response = await fetch(resolveApiUrl(`/api/rooms/${roomCode}/continue/respond`), {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${playerToken}`,
    },
    body: JSON.stringify({ voteId, decision }),
  })
  return readJSONOrThrow<ContinueVote>(response)
}

export async function leaveFinishedRoom(roomCode: string, playerToken: string): Promise<void> {
  try {
    await fetch(resolveApiUrl(`/api/rooms/${roomCode}/continue/leave`), {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${playerToken}`,
      },
    })
  } catch {
    // best-effort notification when leaving match summary
  }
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
    const err = new Error(message) as Error & { status?: number }
    err.status = response.status
    throw err
  }
}

export async function fetchAdminOverview(): Promise<AdminOverview> {
  const response = await fetch(resolveApiUrl('/api/admin/overview'), {
    headers: authHeaders(),
  })
  const data = await readJSONOrThrow<{ overview: AdminOverview }>(response)
  return data.overview
}

export async function fetchAdminRooms(params?: {
  status?: string
  q?: string
  page?: number
  pageSize?: number
}): Promise<{ rooms: AdminRoomItem[]; total: number; page: number; pageSize: number }> {
  const search = new URLSearchParams()
  if (params?.status) {
    search.set('status', params.status)
  }
  if (params?.q?.trim()) {
    search.set('q', params.q.trim())
  }
  if (params?.page) {
    search.set('page', String(params.page))
  }
  if (params?.pageSize) {
    search.set('pageSize', String(params.pageSize))
  }
  const suffix = search.toString() ? `?${search.toString()}` : ''
  const response = await fetch(resolveApiUrl(`/api/admin/rooms${suffix}`), {
    headers: authHeaders(),
  })
  const data = await readJSONOrThrow<{ rooms?: AdminRoomItem[]; total?: number; page?: number; pageSize?: number }>(response)
  const rooms = Array.isArray(data.rooms) ? data.rooms : []
  return {
    rooms,
    total: typeof data.total === 'number' ? data.total : rooms.length,
    page: data.page ?? params?.page ?? 1,
    pageSize: data.pageSize ?? params?.pageSize ?? 10,
  }
}

export async function adminSweepExpiredRooms(): Promise<number> {
  const response = await fetch(resolveApiUrl('/api/admin/rooms/sweep'), {
    method: 'POST',
    headers: authHeaders(),
  })
  const data = await readJSONOrThrow<{ cleaned?: number }>(response)
  return data.cleaned ?? 0
}

export async function adminDismissRoom(roomCode: string): Promise<void> {
  const response = await fetch(resolveApiUrl(`/api/admin/rooms/${roomCode}/dismiss`), {
    method: 'POST',
    headers: authHeaders(),
  })
  await readJSONOrThrow<{ ok: boolean }>(response)
}

export async function adminFinishMatchEarly(roomCode: string): Promise<MatchSummary> {
  const response = await fetch(resolveApiUrl(`/api/admin/rooms/${roomCode}/finish`), {
    method: 'POST',
    headers: authHeaders(),
  })
  const data = await readJSONOrThrow<{ summary: MatchSummary }>(response)
  return data.summary
}

export async function adminTransferOwner(roomCode: string, targetSeatIndex: number): Promise<Room> {
  const response = await fetch(resolveApiUrl(`/api/admin/rooms/${roomCode}/transfer-owner`), {
    method: 'POST',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify({ targetSeatIndex }),
  })
  const data = await readJSONOrThrow<{ room: Room }>(response)
  return data.room
}

export async function adminClearRoomPassword(roomCode: string): Promise<Room> {
  const response = await fetch(resolveApiUrl(`/api/admin/rooms/${roomCode}/clear-password`), {
    method: 'POST',
    headers: authHeaders(),
  })
  const data = await readJSONOrThrow<{ room: Room }>(response)
  return data.room
}

export async function fetchAdminUsers(q?: string): Promise<{ users: UserProfile[]; todayNew: number }> {
  const search = new URLSearchParams()
  if (q?.trim()) {
    search.set('q', q.trim())
  }
  const suffix = search.toString() ? `?${search.toString()}` : ''
  const response = await fetch(resolveApiUrl(`/api/admin/users${suffix}`), {
    headers: authHeaders(),
  })
  const data = await readJSONOrThrow<{ users?: UserProfile[]; todayNew?: number }>(response)
  return {
    users: Array.isArray(data.users) ? data.users : [],
    todayNew: data.todayNew ?? 0,
  }
}

export async function adminUpdateUser(
  userID: string,
  payload: { nickname?: string; resetAvatar?: boolean; exp?: number; role?: string; banned?: boolean },
): Promise<UserProfile> {
  const response = await fetch(resolveApiUrl(`/api/admin/users/${userID}`), {
    method: 'PATCH',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify(payload),
  })
  const data = await readJSONOrThrow<{ user: UserProfile }>(response)
  return data.user
}

export async function adminResetUserPassword(userID: string, newPassword: string): Promise<void> {
  const response = await fetch(resolveApiUrl(`/api/admin/users/${userID}/reset-password`), {
    method: 'POST',
    headers: authHeaders({ 'Content-Type': 'application/json' }),
    body: JSON.stringify({ newPassword }),
  })
  await readJSONOrThrow<{ ok: boolean }>(response)
}

export async function adminKickUser(userID: string): Promise<number> {
  const response = await fetch(resolveApiUrl(`/api/admin/users/${userID}/kick`), {
    method: 'POST',
    headers: authHeaders(),
  })
  const data = await readJSONOrThrow<{ revokedSessions?: number }>(response)
  return data.revokedSessions ?? 0
}

export async function fetchAdminReplays(params?: {
  q?: string
  page?: number
  pageSize?: number
}): Promise<{ replays: AdminReplayRoundInfo[]; total: number; page: number; pageSize: number }> {
  const search = new URLSearchParams()
  if (params?.q?.trim()) {
    search.set('q', params.q.trim())
  }
  if (params?.page) {
    search.set('page', String(params.page))
  }
  if (params?.pageSize) {
    search.set('pageSize', String(params.pageSize))
  }
  const suffix = search.toString() ? `?${search.toString()}` : ''
  const response = await fetch(resolveApiUrl(`/api/admin/replays${suffix}`), {
    headers: authHeaders(),
  })
  const data = await readJSONOrThrow<{ replays?: AdminReplayRoundInfo[]; total?: number; page?: number; pageSize?: number }>(response)
  const replays = Array.isArray(data.replays) ? data.replays : []
  return {
    replays,
    total: typeof data.total === 'number' ? data.total : replays.length,
    page: data.page ?? params?.page ?? 1,
    pageSize: data.pageSize ?? params?.pageSize ?? 10,
  }
}

export async function fetchAdminRoundReplay(roomCode: string, roundIndex: number): Promise<AdminRoundReplay> {
  const response = await fetch(resolveApiUrl(`/api/admin/replays/${roomCode}/${roundIndex}`), {
    headers: authHeaders(),
  })
  const data = await readJSONOrThrow<{ replay: AdminRoundReplay }>(response)
  return data.replay
}

export async function fetchLeaderboard(limit = 20): Promise<LeaderboardResponse> {
  const response = await fetch(resolveApiUrl(`/api/leaderboard?limit=${encodeURIComponent(String(limit))}`), {
    headers: authHeaders(),
  })
  return readJSONOrThrow<LeaderboardResponse>(response)
}
