'use strict';
// Event lines on the overlay and dock: kind, class and ?events= filter, from
// the same file the pages load. Not in multichat.
const test = require('node:test');
const assert = require('node:assert/strict');
const EL = require('../public/event-lines');

const q = s => new URLSearchParams(s);
const chat = { id: 'tw:1', kind: 'chat', parts: [{ t: 'text', v: 'hi' }] };
const sub = { id: 'tw:2', kind: 'system', system: 'X subscribed' };
const follow = { id: 'tw:es:a', kind: 'system', system: 'X followed!', event: { kind: 'follow' } };
const redeem = { id: 'tw:es:b', kind: 'system', system: 'X redeemed Hydrate (500)', event: { kind: 'redemption' } };
const flood = { id: 'tw:es:follows:f6:3', kind: 'system', system: '+3 new followers' };
const ad = { id: 'tw:es:c', kind: 'system', system: 'Ad break: 90 s', event: { kind: 'ad_break' } };

test('kind: from the event object, or a follow flood by its id', () => {
  assert.equal(EL.kindOf(follow), 'follow');
  assert.equal(EL.kindOf(redeem), 'redemption');
  assert.equal(EL.kindOf(flood), 'follow');
  assert.equal(EL.kindOf(chat), '');
  assert.equal(EL.kindOf(sub), '');
  assert.equal(EL.kindOf(null), '');
});

test('class: ev-<kind>, and nothing a theme could be tricked by', () => {
  assert.equal(EL.className(follow), 'ev-follow');
  assert.equal(EL.className(flood), 'ev-follow');
  assert.equal(EL.className(sub), '');
  for (const k of ['Follow', 'a b', 'x"y', '', 7, null, 'a'.repeat(40), '_x']) {
    assert.equal(EL.className({ id: 'x', event: { kind: k } }), '', String(k));
  }
});

test('filter: absent shows every kind on the dock, all but dock-only ones on the overlay', () => {
  for (const s of ['', 'events=', 'events=%20']) {
    const o = EL.filter(q(s), 'overlay');
    const d = EL.filter(q(s), 'dock');
    for (const m of [chat, sub, follow, redeem, flood]) {
      assert.ok(EL.shows(o, m), s + ' ' + m.id);
      assert.ok(EL.shows(d, m), s + ' ' + m.id);
    }
    assert.equal(EL.shows(o, ad), false, s);
    assert.ok(EL.shows(d, ad), s);
  }
});

test('filter: a list shows only those kinds, a flood counts as follows', () => {
  const f = EL.filter(q('events=Follow,%20ad_break,bad"kind'), 'overlay');
  assert.ok(EL.shows(f, follow));
  assert.ok(EL.shows(f, flood));
  assert.ok(EL.shows(f, ad), 'named, so a dock-only kind shows');
  assert.equal(EL.shows(f, redeem), false);
  const r = EL.filter(q('events=redemption'), 'dock');
  assert.equal(EL.shows(r, follow), false);
  assert.equal(EL.shows(r, flood), false);
  assert.ok(EL.shows(r, redeem));
});

test('filter: none hides event lines and nothing else', () => {
  for (const where of ['overlay', 'dock']) {
    const f = EL.filter(q('events=none'), where);
    for (const m of [follow, redeem, flood, ad]) assert.equal(EL.shows(f, m), false, where + ' ' + m.id);
    assert.ok(EL.shows(f, chat));
    assert.ok(EL.shows(f, sub));
  }
});
