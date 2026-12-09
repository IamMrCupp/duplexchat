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
// As internal/twitchevents sends a hype train begin (amount: level, total, goal).
const hype = {
  id: 'tw:es:h1', kind: 'system', system: 'Hype Train level 1!',
  author: { name: 'Hype Train', color: null, roles: [], key: null },
  event: { platform_id: 'h1', platform: 'twitch', kind: 'hype_train', user: { display: '' }, amount: { level: 1, total: 137, goal: 500 } },
};

test('hype trains: ev-hype_train, shown by default on both, filtered by name', () => {
  assert.equal(EL.kindOf(hype), 'hype_train');
  assert.equal(EL.className(hype), 'ev-hype_train');
  assert.ok(EL.shows(EL.filter(q(''), 'overlay'), hype));
  assert.ok(EL.shows(EL.filter(q(''), 'dock'), hype));
  assert.ok(EL.shows(EL.filter(q('events=hype_train'), 'overlay'), hype));
  assert.equal(EL.shows(EL.filter(q('events=hype_train'), 'overlay'), follow), false);
  assert.equal(EL.shows(EL.filter(q('events=follow,redemption'), 'overlay'), hype), false);
  assert.equal(EL.shows(EL.filter(q('events=none'), 'dock'), hype), false);
});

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

test('polls and predictions: their own classes, shown by default, filtered by name', () => {
  const poll = { id: 'tw:es:p1', kind: 'system', system: 'Poll: Pizza? — Yes / No', event: { kind: 'poll' } };
  const pred = { id: 'tw:es:p2', kind: 'system', system: 'Prediction locked: Win?', event: { kind: 'prediction' } };
  assert.equal(EL.className(poll), 'ev-poll');
  assert.equal(EL.className(pred), 'ev-prediction');
  assert.ok(EL.shows(EL.filter(q(''), 'overlay'), poll));
  assert.ok(EL.shows(EL.filter(q('events=prediction'), 'overlay'), pred));
  assert.equal(EL.shows(EL.filter(q('events=prediction'), 'overlay'), poll), false);
});

test('shoutouts and charity: their own classes, shown by default on both', () => {
  const so = { id: 'tw:es:s1', kind: 'system', system: 'Shoutout from Friendly!', event: { kind: 'shoutout' } };
  const ch = { id: 'tw:es:c1', kind: 'system', system: 'Viewer donated 5.00 USD to Water.org', event: { kind: 'charity', amount: { micros: 5000000, currency: 'USD' } } };
  assert.equal(EL.className(so), 'ev-shoutout');
  assert.equal(EL.className(ch), 'ev-charity');
  for (const where of ['overlay', 'dock']) {
    assert.ok(EL.shows(EL.filter(q(''), where), so));
    assert.ok(EL.shows(EL.filter(q(''), where), ch));
  }
  assert.equal(EL.shows(EL.filter(q('events=charity'), 'overlay'), so), false);
});

test('ad breaks as the server sends them: dock by default, overlay only when named', () => {
  const ad2 = { id: 'tw:es:a1', kind: 'system', system: 'Ad break: 1 min 30 s', author: { name: 'Ad break' }, event: { platform_id: 'a1', platform: 'twitch', kind: 'ad_break', user: { display: '' } } };
  assert.equal(EL.className(ad2), 'ev-ad_break');
  assert.equal(EL.shows(EL.filter(q(''), 'overlay'), ad2), false);
  assert.ok(EL.shows(EL.filter(q(''), 'dock'), ad2));
  assert.ok(EL.shows(EL.filter(q('events=ad_break,follow'), 'overlay'), ad2));
});
