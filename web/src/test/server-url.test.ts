import { describe, expect, it } from 'vitest'
import { deriveWsBaseFromHttp, resolveApiUrl, resolveWsUrl } from '../lib/server'

describe('server url resolution', () => {
  it('keeps relative API paths when no base URL is configured', () => {
    expect(resolveApiUrl('/api/auth/login', '')).toBe('/api/auth/login')
  })

  it('prepends fixed remote origin for desktop builds and strips trailing slashes', () => {
    expect(resolveApiUrl('/api/auth/login', 'http://api.example.com:1127/')).toBe(
      'http://api.example.com:1127/api/auth/login',
    )
    expect(deriveWsBaseFromHttp('http://api.example.com:1127/')).toBe('ws://api.example.com:1127')
    expect(deriveWsBaseFromHttp('https://maja.example.com/')).toBe('wss://maja.example.com')
    expect(resolveWsUrl('/ws/rooms/824613?token=abc', 'ws://api.example.com:1127/')).toBe(
      'ws://api.example.com:1127/ws/rooms/824613?token=abc',
    )
  })
})
