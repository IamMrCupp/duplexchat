'use strict';
// The theme editor's preview (#172): the sample chat the framed overlay and
// dock show. Not in multichat.
const test = require('node:test');
const assert = require('node:assert/strict');
const TP = require('../public/theme-preview');

test('only a framed page with ?preview=1 is a preview', () => {
  const q = s => new URLSearchParams(s);
  const top = {}; top.parent = top;
  const framed = { parent: {} };
  assert.equal(TP.active(q('preview=1'), framed), true);
  assert.equal(TP.active(q('preview=1'), top), false);
  assert.equal(TP.active(q(''), framed), false);
});

test('the samples cover every kind of line, on both platforms', () => {
  const ls = TP.lines();
  const kinds = new Set(ls.map(m => m.kind));
  for (const k of ['chat', 'super', 'system', 'member']) assert.ok(kinds.has(k), k);
  assert.deepEqual(new Set(ls.map(m => m.platform)), new Set(['twitch', 'youtube']));
  assert.ok(ls.some(m => (m.parts || []).some(p => p.t === 'emote')), 'an emote');
  assert.ok(ls.some(m => m.author && m.author.roles.length), 'badges');
});

test('every line is new: ids never repeat, samples stay untouched', () => {
  const a = TP.line(0), b = TP.line(0), c = TP.line(TP.LINES.length);
  assert.notEqual(a.id, b.id);
  assert.notEqual(b.id, c.id);
  assert.equal(TP.LINES[0].id, undefined);
  assert.equal(a.source, 'preview-twitch');
  assert.equal(a.author.key, 'twitch:lowend_larry');
});
