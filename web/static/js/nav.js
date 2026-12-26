// Tells the page-to-page transition (@view-transition in layout.css) which way the person is going, so a screen
// slides in when going deeper and back when coming out. A plain blocking script: `pagereveal` fires before the
// first paint, too early for a module. Browsers without it just change page.
(function () {
  var DEPTH = {
    '/inicio': 1, '/sugerencias': 1, '/ajustes': 1, '/ajustes/sesion': 2,
    '/familia': 2, '/familia/nueva': 2, '/familia/personas': 3, '/familia/ocasion': 3, '/familia/invitar': 4,
    '/carta': 4, '/carta/deseo': 5, '/perfil': 5,
  };
  function depth(path) {
    return DEPTH[path.replace(/\/+$/, '')] || 0;
  }

  addEventListener('pagereveal', function (e) {
    var from = window.navigation && navigation.activation && navigation.activation.from;
    // A person quicker than the transition cancels it: that is not an error.
    if (e.viewTransition) e.viewTransition.ready.catch(function () {});
    if (!e.viewTransition || !e.viewTransition.types || !from || !from.url) return;
    var before = depth(new URL(from.url).pathname);
    var now = depth(location.pathname);
    if (before && now && before !== now) e.viewTransition.types.add(now > before ? 'forward' : 'back');
  });

  // iOS only applies :active to a touched element when the page listens for touches.
  document.addEventListener('touchstart', function () {}, { passive: true });
})();
