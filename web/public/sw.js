self.addEventListener('install', () => {
  self.skipWaiting()
})

self.addEventListener('activate', (event) => {
  event.waitUntil(self.clients.claim())
})

// Network-only pass-through so online Mahjong state & deploys are never stale.
self.addEventListener('fetch', () => {})
