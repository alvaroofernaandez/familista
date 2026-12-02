// Marks <html data-wp-theme="navidad"> from 1 December to 6 January (Europe/Madrid day)
// before the first paint, so the Christmas wallpaper never flashes the normal one.
// A plain blocking script (the CSP forbids inline ones). The rule is the same as
// themeFor() in src/lib/themes.ts; test/themes.test.ts keeps them in step.
// Local dev only: ?fecha=YYYY-MM-DD forces the date.
(function () {
  var now = new Date();
  var host = location.hostname;
  var forced = /^(localhost|127\.0\.0\.1)$/.test(host) && /[?&]fecha=(\d{4})-(\d{2})-(\d{2})/.exec(location.search);
  var month, day;
  if (forced) {
    month = Number(forced[2]);
    day = Number(forced[3]);
  } else {
    var parts = new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Madrid', month: 'numeric', day: 'numeric' }).formatToParts(now);
    month = Number(parts.filter(function (p) { return p.type === 'month'; })[0].value);
    day = Number(parts.filter(function (p) { return p.type === 'day'; })[0].value);
  }
  if (month === 12 || (month === 1 && day <= 6)) document.documentElement.setAttribute('data-wp-theme', 'navidad');
})();
