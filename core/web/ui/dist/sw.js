// A service worker only so the browser offers to install the board as an app.
// It has no fetch handler on purpose: a handler would sit in front of
// /api/events (the live stream) and every write, and the board has nothing to
// show offline anyway. Do not add one that calls respondWith.
self.addEventListener('install', () => self.skipWaiting());
self.addEventListener('activate', (e) => e.waitUntil(self.clients.claim()));
