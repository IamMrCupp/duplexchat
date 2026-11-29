'use strict';
// Clearing from the dock (#92): not in multichat, so not in its suite. Two
// presses inside the window clear; anything else only arms.
const test = require('node:test');
const assert = require('node:assert/strict');
const L = require('../public/dock-logic');

test('clearPress: the first press arms, it does not clear', () => {
  assert.deepEqual(L.clearPress(null, 1000), { fire: false, armedAt: 1000 });
});

test('clearPress: a second press inside the window clears and disarms', () => {
  assert.deepEqual(L.clearPress(1000, 1000 + L.CLEAR_WINDOW - 1), { fire: true, armedAt: null });
  assert.deepEqual(L.clearPress(1000, 1000), { fire: true, armedAt: null });
});

test('clearPress: a press after the window only arms again', () => {
  assert.deepEqual(L.clearPress(1000, 1000 + L.CLEAR_WINDOW), { fire: false, armedAt: 1000 + L.CLEAR_WINDOW });
  assert.deepEqual(L.clearPress(1000, 999999), { fire: false, armedAt: 999999 });
});

test('clearPress: a clock that went backwards arms, never clears', () => {
  assert.deepEqual(L.clearPress(5000, 4000), { fire: false, armedAt: 4000 });
});

test('clearPress: the window is a few seconds, long enough to aim twice', () => {
  assert.ok(L.CLEAR_WINDOW >= 2000 && L.CLEAR_WINDOW <= 10000);
});
