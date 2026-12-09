'use strict';
// Event lines (follows, redemptions and later kinds): which kind a line is,
// the class a theme can style it by, and the ?events= filter. Shared by the
// overlay and the dock, kept out of the pages so Node can test the same file
// they load (test/event-lines.test.js). Not in multichat.
(function (root, factory) {
  if (typeof module === 'object' && module.exports) module.exports = factory();
  else root.EventLines = factory();
})(typeof self !== 'undefined' ? self : this, function () {
  // Kinds the overlay leaves out unless ?events= names them: things for the
  // streamer, not the viewers. The dock shows them. Ad breaks: the viewers
  // are watching the ads already.
  const DOCK_ONLY = ['ad_break'];

  // A line built from many follows at once ("+37 new followers") carries no
  // event object, only this id prefix (internal/twitchevents/notify.go).
  const FOLLOW_FLOOD = 'tw:es:follows:';

  const NAME = /^[a-z][a-z0-9_]{0,31}$/;

  // m → its event kind, or '' for chat and for system lines with no event.
  function kindOf(m) {
    if (!m) return '';
    const k = m.event && m.event.kind;
    if (typeof k === 'string' && NAME.test(k)) return k;
    if (typeof m.id === 'string' && m.id.startsWith(FOLLOW_FLOOD)) return 'follow';
    return '';
  }

  // The class for a line, ev-<kind>, or '' when it isn't an event.
  function className(m) {
    const k = kindOf(m);
    return k ? 'ev-' + k : '';
  }

  // ?events=follow,redemption — only those kinds. ?events=none — no event
  // lines at all. Absent or empty — every kind, except DOCK_ONLY on the
  // overlay. Chat and system lines without an event are never filtered.
  // where: 'overlay' or 'dock'.
  function filter(q, where) {
    const raw = (q.get('events') || '').trim().toLowerCase();
    if (!raw) return { kinds: null, dock: where === 'dock' };
    const kinds = new Set();
    if (raw !== 'none') {
      for (const k of raw.split(',')) {
        const t = k.trim();
        if (NAME.test(t)) kinds.add(t);
      }
    }
    return { kinds, dock: where === 'dock' };
  }

  function shows(f, m) {
    const k = kindOf(m);
    if (!k) return true;
    if (f.kinds) return f.kinds.has(k);
    return f.dock || !DOCK_ONLY.includes(k);
  }

  return { DOCK_ONLY, kindOf, className, filter, shows };
});
