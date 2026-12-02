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

  // Keep the banner above the tab bar (the sticky bar is in the flow, so measure it). The room
  // under the content is a spacer inside the 100dvh shell (CSS), not body padding: padding the
  // body made every page taller than the screen and scrollable.
  const place = () => {
    const bar = document.querySelector<HTMLElement>('.tabbar');
    const barHeight = bar && bar.offsetParent !== null ? bar.offsetHeight : 0;
    banner.style.insetBlockEnd = barHeight ? `${barHeight + 12}px` : '';
    const root = document.documentElement;
    root.classList.toggle('install-open', !banner.hidden);
    root.style.setProperty('--install-room', banner.hidden ? '0px' : `${banner.offsetHeight + 24}px`);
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
