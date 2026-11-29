// Service worker: makes the app installable and shows the release reminders (CDC-14).
// It has no fetch handler on purpose, so every request, API included, goes to the
// network and the Authelia redirect keeps working.
self.addEventListener('install', () => self.skipWaiting());
self.addEventListener('activate', (event) => event.waitUntil(self.clients.claim()));

// Payload from the API (push.Message): { title, body, url, image?, tag? }.
self.addEventListener('push', (event) => {
  let m = {};
  try {
    m = event.data ? event.data.json() : {};
  } catch {
    m = { body: event.data ? event.data.text() : '' };
  }
  const scope = self.registration.scope;
  event.waitUntil(
    self.registration.showNotification(m.title || 'CinefiloDelCazzo', {
      body: m.body || '',
      icon: new URL('icon-192.png', scope).href,
      badge: new URL('icon-192.png', scope).href,
      image: m.image ? new URL(m.image, scope).href : undefined,
      tag: m.tag,
      data: { url: new URL(m.url || scope, scope).href },
    }),
  );
});

// Tapping the notification focuses an open window on that page, or opens one.
self.addEventListener('notificationclick', (event) => {
  event.notification.close();
  const url = event.notification.data?.url || self.registration.scope;
  event.waitUntil(
    self.clients.matchAll({ type: 'window', includeUncontrolled: true }).then((wins) => {
      for (const w of wins) {
        if (w.url === url && 'focus' in w) return w.focus();
      }
      const any = wins.find((w) => 'navigate' in w);
      return any ? any.navigate(url).then((w) => w && w.focus()) : self.clients.openWindow(url);
    }),
  );
});
