import type { ParentProps } from 'solid-js';
import { HydrationScript } from '@solidjs/web';

// Applies the OS colour scheme before first paint (solid-ui uses the .dark class).
const themeScript = `document.documentElement.classList.toggle('dark', matchMedia('(prefers-color-scheme: dark)').matches)`;

export default function Document(props: ParentProps) {
  return (
    <html lang="it">
      <head>
        <meta charset="utf-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <meta name="color-scheme" content="light dark" />
        <link rel="icon" href={`${import.meta.env.BASE_URL}favicon.ico`} />
        <title>CinefiloDelCazzo</title>
        <script>{themeScript}</script>
        <HydrationScript />
      </head>
      <body class="min-h-screen bg-background font-sans text-foreground antialiased">{props.children}</body>
    </html>
  );
}
