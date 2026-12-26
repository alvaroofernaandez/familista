// Applies the saved personalisation (D6) to <html> before the first paint.
// A plain script, not a module, loaded blocking from <head>: the strict CSP
// forbids inline scripts, and a deferred module would flash the default look.
// It reads the copy kept in localStorage; the page module then asks the server,
// whose answer wins (see scripts/preferences.ts).
(function () {
  var KEY = 'familista.preferences';
  // Preference key -> data attribute. A value in NEUTRAL means "no attribute":
  // the stylesheet default already is that look.
  var ATTR = {
    theme: 'data-theme',
    accent: 'data-accent',
    textSize: 'data-text-size',
    density: 'data-density',
    font: 'data-font',
    headings: 'data-headings',
    motion: 'data-motion',
    contrast: 'data-contrast',
  };
  var NEUTRAL = { font: 'default', headings: 'handwritten', motion: 'system', contrast: 'system' };

  function apply(prefs) {
    if (!prefs || typeof prefs !== 'object') return;
    var root = document.documentElement;
    for (var key in ATTR) {
      var value = prefs[key];
      if (typeof value !== 'string' || !/^[a-z]{1,12}$/.test(value)) continue;
      if (NEUTRAL[key] === value) root.removeAttribute(ATTR[key]);
      else root.setAttribute(ATTR[key], value);
    }
  }

  function kept() {
    try {
      return JSON.parse(localStorage.getItem(KEY)) || {};
    } catch (e) {
      return {};
    }
  }

  // A single change keeps the rest of the copy.
  function remember(prefs) {
    try {
      localStorage.setItem(KEY, JSON.stringify(Object.assign(kept(), prefs)));
    } catch (e) {}
  }

  function forget() {
    try {
      localStorage.removeItem(KEY);
    } catch (e) {}
  }

  apply(kept());
  window.familistaPrefs = { apply: apply, kept: kept, remember: remember, forget: forget };
})();
