import tailwindcss from '@tailwindcss/vite';
import { fileRoutes } from 'filesystem-routing/vite';
import { defineConfig } from 'vitest/config';
import solid from '@solidjs/vite-plugin';
import { execSync } from 'node:child_process';

// Version shown in the footer (git describe: tag, or tag-N-gSHA, or bare SHA): from the Docker build arg, else from git in dev.
function version() {
  if (process.env.CINEFILO_VERSION) return process.env.CINEFILO_VERSION;
  try {
    return execSync('git describe --tags --always --dirty', { stdio: ['ignore', 'pipe', 'ignore'] }).toString().trim();
  } catch {
    return 'dev';
  }
}

export default defineConfig({
  // Path the app is served under: "/" in dev, "/cinefilodelcazzo/" behind the shared gateway.
  base: process.env.CINEFILO_BASE ?? '/',
  resolve: { tsconfigPaths: true },
  define: { __WEB_VERSION__: JSON.stringify(version()) },
  // Turnkey client mode: no index.html and no mount file — the plugin generates
  // the entries around src/App.tsx (wrapped in src/Document.tsx) and `vite build`
  // prerenders the shell into a purely static dist/client.
  plugins: [
    // `extensions` makes @solidjs/vite-plugin also compile the `?pick=` route
    // modules the fileRoutes plugin emits (their ids end in a query string).
    solid({ start: true, extensions: ['.jsx', '.tsx'], diagnostics: true }), // add `ssr: true` for streaming SSR
    fileRoutes({ types: true }),
    tailwindcss(),
  ],
  server: {
    port: 3000,
    // Listen on the LAN too, to open the app from a phone (http://<pc-ip>:3000).
    host: true,
    strictPort: true,
    // In dev there is no Caddy/Authelia: forward /api to the Go server and
    // impersonate DEV_USER (the API trusts Remote-User from localhost).
    proxy: {
      '/api': {
        target: process.env.API_URL ?? 'http://localhost:8080',
        headers: { 'Remote-User': process.env.DEV_USER ?? 'dev', 'Remote-Name': process.env.DEV_USER ?? 'dev' },
      },
    },
  },
  test: {
    environment: 'jsdom',
    globals: false,
    setupFiles: ['./vitest-setup.ts'],
    // if you have few tests, try commenting this
    // out to improve performance:
    isolate: false,
  },
  build: {
    target: 'esnext',
    assetsInlineLimit: 0,
  },
});
