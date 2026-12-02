// Install banner + service worker registration (see components/InstallBanner.astro).

const INSTALLED = 'familista.installed';
const DISMISSED = 'familista.install.dismissed';

interface InstallPromptEvent extends Event {
  prompt(): Promise<void>;
  userChoice: Promise<{ outcome: 'accepted' | 'dismissed' }>;
}

const store = (area: 'localStorage' | 'sessionStorage') => {
  try {
    return window[area];
  } catch {
    return null;
  }
};

const standalone = () =>
  matchMedia('(display-mode: standalone)').matches || (navigator as Navigator & { standalone?: boolean }).standalone === true;

// iPadOS 13+ reports itself as a Mac with a touch screen.
const isIOS = () =>
  /iphone|ipad|ipod/i.test(navigator.userAgent) || (navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1);

function registerWorker() {
  if (!('serviceWorker' in navigator)) return;
  // In dev the worker's cached CSS/JS would hide every edit until a second reload.
  if (import.meta.env.DEV) {
    navigator.serviceWorker.getRegistrations().then((rs) => rs.forEach((r) => r.unregister()));
    caches.keys().then((ks) => ks.filter((k) => k.startsWith('familista-')).forEach((k) => caches.delete(k)));
    return;
  }
  const register = () => navigator.serviceWorker.register('/sw.js', { scope: '/' }).catch(() => {});
  if (document.readyState === 'complete') register();
  else addEventListener('load', register);
}

export function setupInstall() {
  registerWorker();

  const banner = document.getElementById('install');
  if (!banner) return;
  const local = store('localStorage');
  const session = store('sessionStorage');
  const go = document.getElementById('install-go') as HTMLButtonElement;
  const android = document.getElementById('install-android') as HTMLElement;
  const ios = document.getElementById('install-ios') as HTMLElement;
  let prompt: InstallPromptEvent | null = null;

  const phone = matchMedia('(pointer: coarse), (max-width: 47.99rem)');
  const blocked = () =>
    standalone() || local?.getItem(INSTALLED) === '1' || session?.getItem(DISMISSED) === '1' || !phone.matches;

  // Dock the banner in the page flow, glued on top of the tab bar (or at the end of a public
  // page): a floating card let the content scroll behind it and grew the page.
  const bar = document.querySelector<HTMLElement>('.tabbar');
  if (bar) bar.before(banner);
  else document.querySelector('.wp-page')?.append(banner);
  const place = () => {
    const barHeight = bar && bar.offsetParent !== null ? bar.offsetHeight : 0;
    banner.style.insetBlockEnd = `${barHeight}px`;
  };

  const render = () => {
    const canPrompt = prompt !== null;
    const showIOS = !canPrompt && isIOS();
    banner.hidden = blocked() || !(canPrompt || showIOS);
    go.hidden = !canPrompt;
    android.hidden = !canPrompt;
    ios.hidden = !showIOS;
    place();
  };

  addEventListener('beforeinstallprompt', (e) => {
    e.preventDefault();
    prompt = e as InstallPromptEvent;
    render();
  });
  addEventListener('appinstalled', () => {
    local?.setItem(INSTALLED, '1');
    prompt = null;
    render();
  });
  go.addEventListener('click', async () => {
    if (!prompt) return;
    const p = prompt;
    prompt = null;
    await p.prompt();
    const { outcome } = await p.userChoice;
    if (outcome === 'accepted') local?.setItem(INSTALLED, '1');
    render();
  });
  document.getElementById('install-close')?.addEventListener('click', () => {
    session?.setItem(DISMISSED, '1');
    render();
  });
  addEventListener('resize', place);
  phone.addEventListener('change', render);
  matchMedia('(display-mode: standalone)').addEventListener('change', render);
  render();
}
