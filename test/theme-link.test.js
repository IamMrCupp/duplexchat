'use strict';
// Themes on the overlay and dock (#171): the stylesheet a page loads and when
// a panel change reloads it, from the same file the pages load. Not in multichat.
const test = require('node:test');
const assert = require('node:assert/strict');
const TL = require('../public/theme-link');

const q = s => new URLSearchParams(s);

test('no ?theme= follows the saved theme', () => {
  assert.equal(TL.pinned(q('size=20')), null);
  assert.equal(TL.pinned(q('theme=')), null);
  assert.equal(TL.pinned(q('theme=%20%20')), null);
  assert.equal(TL.href('overlay', null), '/theme/overlay.css');
  assert.equal(TL.href('dock', null, 1700000000000), '/theme/dock.css?v=1700000000000');
});

test('?theme=name pins the page to that theme', () => {
  assert.equal(TL.pinned(q('theme=minimal')), 'minimal');
  assert.equal(TL.href('overlay', 'minimal'), '/themes/overlay/minimal.css');
  assert.equal(TL.href('dock', 'My Brand', 5), '/themes/dock/My%20Brand.css', 'a bump never applies to a pinned theme');
  assert.equal(TL.href('overlay', '../x'), '/themes/overlay/..%2Fx.css', 'a name never becomes a path');
});

test('?theme=default pins the built-in look: no stylesheet', () => {
  assert.equal(TL.href('overlay', 'default'), '');
});

test('a panel change reloads only pages that follow it, only for their kind', () => {
  const ev = { type: 'theme', kind: 'overlay', name: 'minimal' };
  assert.equal(TL.reloads('overlay', null, ev), true);
  assert.equal(TL.reloads('dock', null, ev), false);
  assert.equal(TL.reloads('overlay', 'high-contrast', ev), false);
  assert.equal(TL.reloads('overlay', null, { type: 'msg' }), false);
  assert.equal(TL.reloads('overlay', null, null), false);
});

test('apply sets or clears the link', () => {
  const link = {
    attrs: {}, disabled: false,
    setAttribute(k, v) { this.attrs[k] = v; },
    removeAttribute(k) { delete this.attrs[k]; },
  };
  TL.apply(link, 'overlay', 'minimal');
  assert.deepEqual([link.attrs.href, link.disabled], ['/themes/overlay/minimal.css', false]);
  TL.apply(link, 'overlay', 'default');
  assert.deepEqual([link.attrs.href, link.disabled], [undefined, true]);
  TL.apply(link, 'overlay', null, 7);
  assert.deepEqual([link.attrs.href, link.disabled], ['/theme/overlay.css?v=7', false]);
});
