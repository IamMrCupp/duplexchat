'use strict';
// The theme editor's preview (#172): the overlay and dock, framed by the
// editor with ?preview=1, show sample chat instead of the live feed and take
// their theme from the editor's draft instead of the server. Kept out of the
// pages so Node can test the samples the pages show (test/theme-preview.test.js).
// Not in multichat.
(function (root, factory) {
  if (typeof module === 'object' && module.exports) module.exports = factory();
  else root.ThemePreview = factory();
})(typeof self !== 'undefined' ? self : this, function () {
  const KAPPA = 'https://static-cdn.jtvnw.net/emoticons/v2/25/default/dark/1.0';
  const HEART = 'https://static-cdn.jtvnw.net/emoticons/v2/9/default/dark/1.0';

  // One of every kind of line a theme has to look right on, both platforms.
  const LINES = [
    { platform: 'twitch', author: { name: 'lowend_larry', roles: ['mod', 'sub'] }, parts: [{ t: 'text', v: 'that drop was filthy ' }, { t: 'emote', url: KAPPA, alt: 'Kappa' }] },
    { platform: 'youtube', author: { name: 'Mira Okafor', roles: ['member'] }, parts: [{ t: 'text', v: 'first time catching this live, sounds huge' }] },
    { platform: 'twitch', kind: 'system', system: 'subwoofer_sam subscribed for 14 months!' },
    { platform: 'youtube', kind: 'super', amount: '$10.00', colors: { header: '#1de9b6', body: '#00bfa5' }, author: { name: 'Dee', roles: [] }, parts: [{ t: 'text', v: 'play the one from last week please' }] },
    { platform: 'twitch', author: { name: 'vip_vera', roles: ['vip'] }, parts: [{ t: 'text', v: 'chat is moving fast tonight ' }, { t: 'emote', url: HEART, alt: '<3' }] },
    { platform: 'youtube', kind: 'member', system: 'Welcome to the crew!', author: { name: 'Pat Q', roles: ['member'] }, parts: [] },
    { platform: 'twitch', kind: 'system', system: 'nightshift is raiding with 42 viewers' },
    { platform: 'youtube', author: { name: 'Jordan', roles: ['owner'] }, parts: [{ t: 'text', v: 'thanks for hanging out, everyone' }] },
  ];

  const VIEWERS = { twitch: { state: 'live', count: 128 }, youtube: { state: 'live', count: 57 } };

  // active reports whether this page is the editor's preview: ?preview=1,
  // inside a frame. Opened on its own it's an ordinary page.
  function active(q, win) {
    return q.get('preview') === '1' && !!win && win.parent !== win;
  }

  let n = 0;
  // line is sample i (wrapping round) as a message the pages take.
  function line(i) {
    const s = LINES[((i % LINES.length) + LINES.length) % LINES.length];
    n++;
    const m = JSON.parse(JSON.stringify(s));
    m.id = 'preview-' + n;
    m.source = 'preview-' + m.platform;
    m.kind = m.kind || 'chat';
    m.ts = Date.now();
    if (m.author) m.author.key = m.platform + ':' + m.author.name;
    return m;
  }

  // lines is the first screenful: every sample once.
  function lines() {
    return LINES.map((_, i) => line(i));
  }

  // attach turns the page's theme <link> off and puts the editor's draft in a
  // <style id="draft"> after it, so the page looks like the file the editor
  // would save. The editor rewrites that element as you change things.
  function attach(doc, link, win) {
    link.removeAttribute('href');
    link.disabled = true;
    const st = doc.createElement('style');
    st.id = 'draft';
    try {
      const f = win.parent.themeDraft;
      if (typeof f === 'function') st.textContent = String(f() || '');
    } catch (e) { /* not the editor's frame: no draft */ }
    link.after(st);
    return st;
  }

  return { active, line, lines, attach, VIEWERS, LINES };
});
