import { api } from '~/lib/api';

/** unsupported: no Push API (e.g. iPhone outside the installed app); denied: blocked in the browser. */
export type PushState = 'unsupported' | 'denied' | 'off' | 'on';

const supported = () => 'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window;

async function subscription() {
  const reg = await navigator.serviceWorker.ready;
  return { reg, sub: await reg.pushManager.getSubscription() };
}

export async function pushState(): Promise<PushState> {
  if (!supported()) return 'unsupported';
  if (Notification.permission === 'denied') return 'denied';
  const { sub } = await subscription();
  return sub && Notification.permission === 'granted' ? 'on' : 'off';
}

/** VAPID keys are URL-safe base64; the Push API wants the raw bytes. */
function keyBytes(base64: string) {
  const b64 = (base64 + '='.repeat((4 - (base64.length % 4)) % 4)).replace(/-/g, '+').replace(/_/g, '/');
  return Uint8Array.from(atob(b64), (c) => c.charCodeAt(0));
}

/** Asks permission, subscribes this browser and registers it with the API. */
export async function enablePush(): Promise<PushState> {
  if (!supported()) return 'unsupported';
  if ((await Notification.requestPermission()) !== 'granted') return pushState();
  const { publicKey } = await api.get('push/key').json<{ publicKey: string }>();
  const { reg, sub: old } = await subscription();
  const sub =
    old ?? (await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: keyBytes(publicKey) }));
  await api.post('push/subscribe', { json: sub.toJSON() });
  return 'on';
}

export async function disablePush(): Promise<PushState> {
  const { sub } = await subscription();
  if (sub) {
    await api.delete('push/subscribe', { json: { endpoint: sub.endpoint } });
    await sub.unsubscribe();
  }
  return pushState();
}

export async function testPush() {
  await api.post('push/test');
}
