const CACHE = 'nsrelay-shell-v7'

self.addEventListener('install', (event) => {
  self.skipWaiting()
  event.waitUntil(
    caches.open(CACHE).then((c) => c.addAll(['/manifest.webmanifest', '/icon.svg?v=3', '/apple-touch-icon.png?v=3'])),
  )
})

self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches.keys().then((keys) =>
      Promise.all(keys.filter((k) => k !== CACHE).map((k) => caches.delete(k))),
    ),
  )
  self.clients.claim()
})

self.addEventListener('fetch', (event) => {
  const req = event.request
  if (req.method !== 'GET') return
  const url = new URL(req.url)
  if (url.pathname.startsWith('/api/')) return

  if (url.pathname.startsWith('/assets/')) {
    event.respondWith(
      caches.match(req).then(
        (hit) =>
          hit ||
          fetch(req).then((res) => {
            if (res.ok && res.status === 200) {
              const copy = res.clone()
              caches.open(CACHE).then((c) => c.put(req, copy))
            }
            return res
          }),
      ),
    )
  }
})

self.addEventListener('push', (event) => {
  let data = { title: 'NSRelay 新消息', body: '', url: '/', icon: '/icon.svg?v=3' }
  if (event.data) {
    try {
      data = { ...data, ...event.data.json() }
    } catch {
      data.body = event.data.text()
    }
  }
  event.waitUntil(
    self.registration.showNotification(data.title || 'NSRelay', {
      body: data.body || '',
      icon: data.icon || '/icon.svg?v=3',
      badge: '/icon.svg?v=3',
      data: { url: data.url || '/' },
    }),
  )
})

self.addEventListener('notificationclick', (event) => {
  event.notification.close()
  let targetUrl = (event.notification.data && event.notification.data.url) || '/'
  try {
    const parsed = new URL(targetUrl, self.location.origin)
    if (parsed.hostname === 'nsrelay.example.com') {
      targetUrl = `${self.location.origin}${parsed.pathname}${parsed.search}${parsed.hash}`
    }
  } catch {
    targetUrl = '/'
  }
  event.waitUntil(
    self.clients.matchAll({ type: 'window', includeUncontrolled: true }).then((windowClients) => {
      for (const client of windowClients) {
        if ('focus' in client) {
          client.focus()
          if ('navigate' in client) {
            return client.navigate(targetUrl)
          }
          return client
        }
      }
      return self.clients.openWindow(targetUrl)
    }),
  )
})
