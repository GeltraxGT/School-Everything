// Keeps the app's own files on the device, so it opens on a weak signal or
// with none. vite.config.ts fills in the two values below at build time.
// School data (/api) is never stored: these can be shared computers.
const CACHE = 'educonnect-' + '__VERSION__';
const FILES = ['__FILES__'];

self.addEventListener('install', (e) => {
  e.waitUntil(caches.open(CACHE).then((c) => c.addAll(FILES)));
});

// Runs once every tab on the old version is closed, so no open page loses its files.
self.addEventListener('activate', (e) => {
  e.waitUntil((async () => {
    for (const key of await caches.keys()) if (key.startsWith('educonnect-') && key !== CACHE) await caches.delete(key);
    await self.clients.claim();
  })());
});

self.addEventListener('fetch', (e) => {
  const url = new URL(e.request.url);
  if (e.request.method !== 'GET' || url.origin !== location.origin || url.pathname.startsWith('/api') || url.pathname.startsWith('/health')) return;
  if (e.request.mode === 'navigate') {
    // The newest page if it comes quickly, else the saved one.
    e.respondWith((async () => {
      const saved = await caches.match('/');
      const fresh = fetch(e.request);
      if (!saved) return fresh;
      const slow = new Promise((resolve) => setTimeout(resolve, 3000, saved));
      return Promise.race([fresh.then((r) => (r.ok ? r : saved), () => saved), slow]);
    })());
    return;
  }
  e.respondWith(caches.match(e.request).then((hit) => hit ?? fetch(e.request)));
});
