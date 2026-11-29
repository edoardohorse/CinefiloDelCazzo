import type { ParentProps } from 'solid-js';
import { HydrationScript } from '@solidjs/web';

// Applies the OS colour scheme before first paint (solid-ui uses the .dark class).
const themeScript = `document.documentElement.classList.toggle('dark', matchMedia('(prefers-color-scheme: dark)').matches)`;

const base = import.meta.env.BASE_URL;
// Registers the service worker that makes the app installable (scope = base path).
const swScript = `'serviceWorker' in navigator && addEventListener('load', () => navigator.serviceWorker.register('${base}sw.js'))`;

export default function Document(props: ParentProps) {
  return (
    <html lang="it">
      <head>
        <meta charset="utf-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <meta name="color-scheme" content="light dark" />
        <link rel="icon" href={`${base}favicon.ico`} sizes="48x48" />
        <link rel="icon" href={`${base}favicon.svg`} type="image/svg+xml" />
        <link rel="apple-touch-icon" href={`${base}apple-touch-icon.png`} />
        {/* use-credentials: the manifest sits behind Authelia and needs the session cookie. */}
        <link rel="manifest" href={`${base}manifest.webmanifest`} crossorigin="use-credentials" />
        <meta name="theme-color" content="#881337" />
        <meta name="mobile-web-app-capable" content="yes" />
        <meta name="apple-mobile-web-app-capable" content="yes" />
        <meta name="apple-mobile-web-app-status-bar-style" content="black-translucent" />
        <meta name="apple-mobile-web-app-title" content="CinefiloDelCazzo" />
        <title>CinefiloDelCazzo</title>
        <script>{themeScript}</script>
        <script>{swScript}</script>
        <HydrationScript />
      </head>
      <body class="min-h-screen bg-background font-sans text-foreground antialiased">{props.children}</body>
    </html>
  );
}
