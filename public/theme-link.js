'use strict';
// Themes (#171): which stylesheet a page's theme <link> points at, and when a
// change saved in the panel should reload it. Shared by the overlay and the
// dock, kept out of the pages so Node can test the same file they load
// (test/theme-link.test.js). Not in multichat.
//
// Without ?theme=, a page follows the theme saved in the panel:
// /theme/<kind>.css, reloaded when the panel changes it. ?theme=name pins
// this page to one theme and ignores the panel; ?theme=default pins the
// built-in look.
(function (root, factory) {
  if (typeof module === 'object' && module.exports) module.exports = factory();
  else root.ThemeLink = factory();
})(typeof self !== 'undefined' ? self : this, function () {
  // pinned is ?theme=, or null when the page follows the panel.
  function pinned(q) {
    const t = (q.get('theme') || '').trim();
    return t || null;
  }

  // href is the stylesheet for kind: the pinned theme's file, "" for a pinned
  // default (no theme at all), or the saved theme, with a cache-buster after
  // a change.
  function href(kind, pin, bump) {
    if (pin !== null) return pin === 'default' ? '' : '/themes/' + kind + '/' + encodeURIComponent(pin) + '.css';
    return '/theme/' + kind + '.css' + (bump ? '?v=' + encodeURIComponent(bump) : '');
  }

  // reloads reports whether an SSE frame changes this page's theme.
  function reloads(kind, pin, d) {
    return pin === null && !!d && d.type === 'theme' && d.kind === kind;
  }

  // apply points link at the right stylesheet; an empty href turns it off.
  function apply(link, kind, pin, bump) {
    const h = href(kind, pin, bump);
    if (h) { link.disabled = false; link.setAttribute('href', h); }
    else { link.removeAttribute('href'); link.disabled = true; }
  }

  return { pinned, href, reloads, apply };
});
