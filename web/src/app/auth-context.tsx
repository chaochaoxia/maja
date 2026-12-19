import type { GuestIdentity, UserProfile } from '../types/protocol'

const AUTH_TOKEN_KEY = 'maja.authToken'
const AUTH_USER_KEY = 'maja.authUser'
const GUEST_IDENTITY_KEY = 'maja.guestIdentity'

export function readAuthToken(): string {
  return localStorage.getItem(AUTH_TOKEN_KEY) ?? ''
}

export function readAuthUser(): UserProfile | null {
  const raw = localStorage.getItem(AUTH_USER_KEY)
  if (!raw) {
    return null
  }
  try {
    const parsed = JSON.parse(raw) as UserProfile
    if (parsed && typeof parsed.userId === 'string' && parsed.userId) {
      return parsed
    }
    return null
  } catch {
    return null
  }
}

export function writeAuthSession(authToken: string, user: UserProfile) {
  localStorage.setItem(AUTH_TOKEN_KEY, authToken)
  localStorage.setItem(AUTH_USER_KEY, JSON.stringify(user))
  localStorage.removeItem(GUEST_IDENTITY_KEY)
}

export function updateStoredAuthUser(user: UserProfile) {
  localStorage.setItem(AUTH_USER_KEY, JSON.stringify(user))
}

export function clearAuthSession() {
  localStorage.removeItem(AUTH_TOKEN_KEY)
  localStorage.removeItem(AUTH_USER_KEY)
}

export function readGuestIdentity(): GuestIdentity | null {
  const raw = localStorage.getItem(GUEST_IDENTITY_KEY)
  if (!raw) {
    return null
  }
  try {
    const parsed = JSON.parse(raw) as GuestIdentity
    if (parsed && typeof parsed.nickname === 'string' && parsed.nickname.trim()) {
      return parsed
    }
    return null
  } catch {
    return null
  }
}

export function writeGuestIdentity(guest: GuestIdentity) {
  localStorage.removeItem(AUTH_TOKEN_KEY)
  localStorage.removeItem(AUTH_USER_KEY)
  localStorage.setItem(GUEST_IDENTITY_KEY, JSON.stringify(guest))
}

export function clearGuestIdentity() {
  localStorage.removeItem(GUEST_IDENTITY_KEY)
}
