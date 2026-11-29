// Minimal service worker: it makes the app installable and will host push
// notifications (CDC-14). It has no fetch handler on purpose, so every request,
// API included, goes to the network and the Authelia redirect keeps working.
self.addEventListener('install', () => self.skipWaiting());
self.addEventListener('activate', (event) => event.waitUntil(self.clients.claim()));
