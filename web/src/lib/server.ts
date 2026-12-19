function trimTrailingSlash(url: string): string {
  return url.trim().replace(/\/+$/, '')
}

export function deriveWsBaseFromHttp(apiBase: string): string {
  const normalized = trimTrailingSlash(apiBase)
  if (!normalized) {
    return ''
  }
  if (normalized.startsWith('https://')) {
    return `wss://${normalized.slice('https://'.length)}`
  }
  if (normalized.startsWith('http://')) {
    return `ws://${normalized.slice('http://'.length)}`
  }
  return normalized
}

export function getApiBaseUrl(): string {
  const envUrl = typeof import.meta !== 'undefined' ? import.meta.env?.VITE_API_BASE_URL : ''
  return typeof envUrl === 'string' ? trimTrailingSlash(envUrl) : ''
}

export function getWsBaseUrl(): string {
  const envWs = typeof import.meta !== 'undefined' ? import.meta.env?.VITE_WS_BASE_URL : ''
  if (typeof envWs === 'string' && envWs.trim()) {
    return trimTrailingSlash(envWs)
  }
  return deriveWsBaseFromHttp(getApiBaseUrl())
}

export function resolveApiUrl(path: string, apiBase = getApiBaseUrl()): string {
  const normalizedPath = path.startsWith('/') ? path : `/${path}`
  const normalizedBase = trimTrailingSlash(apiBase)
  return normalizedBase ? `${normalizedBase}${normalizedPath}` : normalizedPath
}

export function resolveWsUrl(path: string, wsBase = getWsBaseUrl()): string {
  const normalizedPath = path.startsWith('/') ? path : `/${path}`
  const normalizedBase = trimTrailingSlash(wsBase)
  if (normalizedBase) {
    return `${normalizedBase}${normalizedPath}`
  }
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  return `${protocol}//${window.location.host}${normalizedPath}`
}
