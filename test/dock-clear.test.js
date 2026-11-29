'use strict';
// Clearing from the dock (#92): not in multichat, so not in its suite. A
// second press between CLEAR_GAP and CLEAR_WINDOW clears; anything else only
// arms, or is ignored.
const test = require('node:test');
const assert = require('node:assert/strict');
const L = require('../public/dock-logic');

test('clearPress: the first press arms, it does not clear', () => {
  assert.deepEqual(L.clearPress(null, 1000), { fire: false, armedAt: 1000 });
});

test('clearPress: a second press inside the window clears and disarms', () => {
  assert.deepEqual(L.clearPress(1000, 1000 + L.CLEAR_GAP), { fire: true, armedAt: null });
  assert.deepEqual(L.clearPress(1000, 1000 + L.CLEAR_WINDOW - 1), { fire: true, armedAt: null });
});

test('clearPress: a double-click arms and does not clear', () => {
  // two clicks 120 ms apart, the way a double-click lands
  let s = L.clearPress(null, 1000);
  s = L.clearPress(s.armedAt, 1120);
  assert.deepEqual(s, { fire: false, armedAt: 1000 });
  // same millisecond, and a triple-click: still nothing
  assert.deepEqual(L.clearPress(1000, 1000), { fire: false, armedAt: 1000 });
  assert.deepEqual(L.clearPress(1000, 1000 + L.CLEAR_GAP - 1), { fire: false, armedAt: 1000 });
});

test('clearPress: after a double-click, a deliberate press still clears', () => {
  let s = L.clearPress(null, 1000);
  s = L.clearPress(s.armedAt, 1100);
  assert.deepEqual(L.clearPress(s.armedAt, 2000), { fire: true, armedAt: null });
});

test('clearPress: a press after the window only arms again', () => {
  assert.deepEqual(L.clearPress(1000, 1000 + L.CLEAR_WINDOW), { fire: false, armedAt: 1000 + L.CLEAR_WINDOW });
  assert.deepEqual(L.clearPress(1000, 999999), { fire: false, armedAt: 999999 });
});

test('clearPress: a clock that went backwards arms, never clears', () => {
  assert.deepEqual(L.clearPress(5000, 4000), { fire: false, armedAt: 4000 });
});

test('clearPress: the gap outlasts a double-click and the window leaves time to aim', () => {
  assert.ok(L.CLEAR_GAP >= 500, 'Windows allows up to 500 ms between the clicks of a double-click');
  assert.ok(L.CLEAR_WINDOW - L.CLEAR_GAP >= 2000);
});
