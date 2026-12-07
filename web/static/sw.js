// Familista service worker (scope /). Makes the app shell open offline.
//
// Caching rules:
//  - Never touched: anything that is not a same-origin GET, /api/*, /i/* (invitation links),
//    /health and this file. Personal data only ever travels through /api, so it is never stored;
//    that includes the /api/ocasiones/{id}/directo event stream, which must never be cached or buffered.
//  - Precached on install: the static HTML shells (they hold no personal data, the data comes
//    from /api after load), the offline page and the CSS, fonts, scripts, icons and sprite they use.
//  - Navigations: network first; a good answer refreshes the cache, a failure or an answer that takes
//    over 3.5 s falls back to the cached page (the network answer still refreshes the cache) (the query string is ignored: /carta?perfil=3 is the same static page) and then to /sin-conexion.
//  - A 5xx navigation answer counts as a failure (fallback to the cached page) and is never cached.
//  - Static assets (css, js, fonts, images, icons): stale-while-revalidate.
// The server replaces __REVISION__ with the build revision when it serves this file, so every deploy installs a new worker and drops the old caches on activate.
const VERSION = '__REVISION__';
const CACHE = 'familista-' + VERSION;
const OFFLINE = '/sin-conexion';
const SHELLS = ['/', '/entrar', '/inicio', '/familia', '/carta', '/sugerencias', '/ajustes', OFFLINE];
const CORE = [
  '/css/tokens.css', '/css/components.css', '/css/layout.css', '/js/preferences.js', '/js/seasons.js',
  '/icons/sprite.svg', '/img/horizontal.svg', '/img/horizontal-reversed.svg',
  '/img/sin-conexion.svg', '/img/sin-conexion-dark.svg',
  '/fonts/AtkinsonHyperlegibleNext.woff2', '/fonts/SchibstedGrotesk.woff2',
  '/favicon.svg', '/icon-192.png', '/site.webmanifest',
];

const cacheable = (url) =>
  url.origin === self.location.origin &&
  !/^\/(api|i|health)(\/|$)/.test(url.pathname) &&
  url.pathname !== '/sw.js';

// The key of a page: its path without the query string.
const pageKey = (url) => new Request(url.origin + url.pathname);

async function put(cache, request, response) {
  if (response && response.ok && response.type === 'basic') await cache.put(request, response.clone());
}

// Local assets a shell page links to (/_astro bundles, css, js), found in its HTML.
function assetsOf(html) {
  const found = new Set();
  for (const m of html.matchAll(/(?:href|src)="(\/(?:_astro|css|js|fonts|img|icons)\/[^"#?]+)"/g)) found.add(m[1]);
  return [...found];
}

// Local chunks a script imports (from"./x.js", import"./x.js", import("./x.js")), as absolute paths.
function importsOf(js, from) {
  const found = new Set();
  for (const m of js.matchAll(/(?:from\s*|import\s*\(?\s*)["'`](\.\.?\/[^"'`?#]+\.js)["'`]/g)) {
    found.add(new URL(m[1], new URL(from, self.location.origin)).pathname);
  }
  return [...found];
}

async function precache() {
  const cache = await caches.open(CACHE);
  const assets = new Set(CORE);
  await Promise.all(
    SHELLS.map(async (path) => {
      try {
        const res = await fetch(path, { cache: 'reload' });
        if (!res.ok || res.redirected) return;
        assetsOf(await res.clone().text()).forEach((a) => assets.add(a));
        await cache.put(pageKey(new URL(path, self.location.origin)), res);
      } catch (_) {}
    }),
  );
  const seen = new Set();
  // Fetch and cache an asset; for a script also follow the chunks it imports (relative static and dynamic imports).
  const fetchAsset = async (a) => {
    if (seen.has(a)) return;
    seen.add(a);
    try {
      const res = await fetch(a, { cache: 'reload' });
      await put(cache, a, res);
      if (res.ok && /^\/_astro\/[^?#]+\.js$/.test(a)) {
        await Promise.all(importsOf(await res.clone().text(), a).map(fetchAsset));
      }
    } catch (_) {}
  };
  await Promise.all([...assets].map(fetchAsset));
}

self.addEventListener('install', (event) => {
  event.waitUntil(precache().then(() => self.skipWaiting()));
});

self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches
      .keys()
      .then((keys) => Promise.all(keys.filter((k) => k.startsWith('familista-') && k !== CACHE).map((k) => caches.delete(k))))
      .then(() => self.clients.claim()),
  );
});

const NAV_TIMEOUT_MS = 3500;

async function navigate(event, request, url) {
  const cache = await caches.open(CACHE);
  const network = fetch(request).then(async (res) => {
    if (res.status >= 500) throw new Error('server error');
    if (res.ok && !res.redirected) await put(cache, pageKey(url), res);
    return res;
  });
  const fallback = async () =>
    (await cache.match(pageKey(url))) || (await cache.match(pageKey(new URL(OFFLINE, url.origin)))) || Response.error();
  const slow = new Promise((resolve) => setTimeout(resolve, NAV_TIMEOUT_MS, null));
  try {
    const res = await Promise.race([network, slow]);
    if (res) return res;
  } catch (_) {
    return fallback();
  }
  // Too slow: show the cached page now, if there is one, and let the network answer refresh the cache.
  const cached = await cache.match(pageKey(url));
  if (!cached) return network.catch(fallback);
  event.waitUntil(network.catch(() => {}));
  return cached;
}

async function revalidate(request) {
  const cache = await caches.open(CACHE);
  const cached = await cache.match(request);
  const fresh = fetch(request)
    .then(async (res) => {
      await put(cache, request, res);
      return res;
    })
    .catch(() => cached || Response.error());
  return cached || fresh;
}

self.addEventListener('fetch', (event) => {
  const { request } = event;
  if (request.method !== 'GET') return;
  const url = new URL(request.url);
  if (!cacheable(url)) return;
  if (request.mode === 'navigate') {
    event.respondWith(navigate(event, request, url));
  } else if (['style', 'script', 'font', 'image', 'manifest'].includes(request.destination)) {
    event.respondWith(revalidate(request));
  }
});
