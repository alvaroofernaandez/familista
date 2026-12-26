import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { runInNewContext } from 'node:vm';

const source = readFileSync(new URL('../static/sw.js', import.meta.url), 'utf8');
const ORIGIN = 'https://familista.test';
type Handler = (event: Record<string, unknown>) => void;

// The worker in a sandbox with an in-memory CacheStorage and a scripted network.
function worker(revision: string, network: (url: string) => Promise<Response>, caches = new Map<string, Map<string, Response>>()) {
  const key = (r: unknown) => new URL(typeof r === 'string' ? r : (r as Request).url, ORIGIN).href;
  const cache = (name: string) => {
    if (!caches.has(name)) caches.set(name, new Map());
    const m = caches.get(name)!;
    return {
      put: async (r: unknown, res: Response) => void m.set(key(r), res),
      match: async (r: unknown) => m.get(key(r))?.clone(),
    };
  };
  const storage = {
    open: async (name: string) => cache(name),
    keys: async () => [...caches.keys()],
    delete: async (name: string) => caches.delete(name),
    match: async (r: unknown) => {
      for (const m of caches.values()) if (m.has(key(r))) return m.get(key(r))!.clone();
      return undefined;
    },
  };
  const on: Record<string, Handler> = {};
  const self = {
    location: { origin: ORIGIN },
    clients: { claim: async () => {} },
    skipWaiting: async () => {},
    addEventListener: (type: string, h: Handler) => (on[type] = h),
  };
  const fetch = async (r: unknown) => {
    const res = await network(new URL(key(r)).pathname + new URL(key(r)).search);
    Object.defineProperty(res, 'type', { value: 'basic' }); // what a same-origin answer says in a browser
    return res;
  };
  runInNewContext(source.replaceAll('__REVISION__', revision), { self, caches: storage, fetch, URL, Request, Response, Promise, Set, setTimeout });
  const waiting: Promise<unknown>[] = [];
  return {
    caches,
    settle: () => Promise.all(waiting),
    run: async (type: string) => {
      const waits: Promise<unknown>[] = [];
      on[type]({ waitUntil: (p: Promise<unknown>) => waits.push(p) });
      await Promise.all(waits);
    },
    get: async (path: string, extra: Record<string, unknown> = { mode: 'navigate', destination: 'document' }) => {
      let answer: Promise<Response> | undefined;
      on.fetch({
        request: { method: 'GET', url: ORIGIN + path, cache: 'default', ...extra },
        respondWith: (p: Promise<Response>) => (answer = p),
        waitUntil: (p: Promise<unknown>) => waiting.push(p),
      });
      return answer && (await answer);
    },
  };
}

const html = (body: string) => new Response(body, { headers: { 'content-type': 'text/html' } });
const never = () => new Promise<Response>(() => {});

test('a page seen before opens from the cache without waiting for the network', async () => {
  const caches = new Map([['familista-b', new Map([[`${ORIGIN}/carta`, html('carta')]])]]);
  const sw = worker('b', never, caches);
  assert.equal(await (await sw.get('/carta?perfil=3'))!.text(), 'carta');
});

test('the cached page is refreshed in the background, so the next visit has the new one', async () => {
  const caches = new Map([['familista-b', new Map([[`${ORIGIN}/carta`, html('old')]])]]);
  const sw = worker('b', async () => html('new'), caches);
  assert.equal(await (await sw.get('/carta'))!.text(), 'old');
  await sw.settle();
  assert.equal(await (await sw.get('/carta'))!.text(), 'new');
});

test('a reload asks the network first', async () => {
  const caches = new Map([['familista-b', new Map([[`${ORIGIN}/carta`, html('old')]])]]);
  const sw = worker('b', async () => html('new'), caches);
  assert.equal(await (await sw.get('/carta', { mode: 'navigate', destination: 'document', cache: 'no-cache' }))!.text(), 'new');
});

test('a page never seen comes from the network, and the offline page covers a failure', async () => {
  const caches = new Map([['familista-b', new Map([[`${ORIGIN}/sin-conexion`, html('offline')]])]]);
  assert.equal(await (await worker('b', async () => html('fresh'), caches).get('/carta'))!.text(), 'fresh');
  const failing = worker('b', async () => Promise.reject(new Error('down')), new Map([['familista-b', new Map([[`${ORIGIN}/sin-conexion`, html('offline')]])]]));
  assert.equal(await (await failing.get('/perfil'))!.text(), 'offline');
});

test('activating keeps the build before this one, so its open pages still find their scripts', async () => {
  const caches = new Map(['familista-a', 'familista-b', 'familista-c', 'otro'].map((n) => [n, new Map<string, Response>()]));
  caches.get('familista-b')!.set(`${ORIGIN}/_astro/amigo.old.js`, new Response('old chunk'));
  const sw = worker('c', async () => new Response('', { status: 404 }), caches);
  await sw.run('activate');
  assert.deepEqual([...caches.keys()].sort(), ['familista-b', 'familista-c', 'otro']);
  const chunk = await sw.get('/_astro/amigo.old.js', { mode: 'cors', destination: 'script' });
  assert.equal(await chunk!.text(), 'old chunk');
});

test('the versioned stylesheets and icons a page links to are precached under their exact address', async () => {
  const page = '<link rel="stylesheet" href="/css/layout.css?v=0a1b2c3d4e" /><use href="/icons/sprite.svg?v=0a1b2c3d4e#i-mas"></use>';
  const sw = worker('b', async (url) => (url === '/inicio' ? html(page) : new Response(url)));
  await sw.run('install');
  assert.ok(sw.caches.get('familista-b')!.has(`${ORIGIN}/css/layout.css?v=0a1b2c3d4e`));
  assert.ok(sw.caches.get('familista-b')!.has(`${ORIGIN}/icons/sprite.svg?v=0a1b2c3d4e`));
});

test('the API, invitation links and the worker itself are never answered from here', async () => {
  const sw = worker('b', never);
  for (const p of ['/api/perfiles', '/i/abc', '/health', '/sw.js']) assert.equal(await sw.get(p), undefined, p);
});
