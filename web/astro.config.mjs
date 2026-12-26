import { writeFile } from 'node:fs/promises';
import { defineConfig } from 'astro/config';
import { versionSprite } from './src/lib/assets.js';

// The Go binary serves the built site (embedded) and the API; in dev, Astro
// proxies those paths to the Go server on :8080.
const go = 'http://localhost:8080';

// Astro empties dist/ on build; web/dist/.keep is tracked so `go:embed` always
// has a file, so put it back after every build.
const keepEmbedPlaceholder = {
  name: 'keep-embed-placeholder',
  hooks: {
    'astro:build:done': async ({ dir }) => {
      await writeFile(new URL('.keep', dir), '');
    },
  },
};

// Sources write /icons/sprite.svg#i-name; the build adds the hash of the sprite, in pages and scripts alike.
const spriteVersion = {
  name: 'sprite-version',
  enforce: 'pre',
  transform: (code, id) => (/\/src\/(?!lib\/assets)/.test(id) && code.includes('/icons/sprite.svg#') ? { code: versionSprite(code), map: null } : undefined),
};

export default defineConfig({
  output: 'static',
  // No landing for now: the root goes straight to sign-in.
  redirects: { '/': '/entrar' },
  publicDir: 'static',
  outDir: 'dist',
  server: { port: 4321 },
  integrations: [keepEmbedPlaceholder],
  vite: {
    plugins: [spriteVersion],
    // Never inline scripts: the CSP allows same-origin script files only.
    build: { assetsInlineLimit: 0 },
    server: {
      proxy: { '/api': go, '^/i/': go, '/health': go },
    },
  },
});
