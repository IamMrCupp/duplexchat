'use strict';
// The sending setup page's wording (public/setup-logic.js).
const test = require('node:test');
const assert = require('node:assert/strict');
const L = require('../public/setup-logic.js');

const EVENTS = ['moderator:read:followers', 'channel:read:redemptions', 'channel:read:hype_train'];
// What /api/setup/state gives the Twitch card (internal/twitchsend SetupState).
const base = {
  scopes: 'user:write:chat', infoScope: 'channel:manage:broadcast',
  eventsScopes: EVENTS.join(' '), missingEventsScopes: EVENTS, eventsWanted: false,
  signedIn: true, hasInfoScope: true,
};

test('chat and stream info, no event permissions: holds two, sign out drops both', () => {
  for (const eventsWanted of [false, true]) {
    const line = L.twitchPermissions({ ...base, eventsWanted });
    assert.match(line, /^Holds two Twitch permissions: user:write:chat .* and channel:manage:broadcast /);
    assert.match(line, /Sign out drops both\.$/);
    for (const s of EVENTS) assert.ok(!line.includes(s), s);
  }
});

test('event permissions granted: lists all five, sign out drops them all', () => {
  const line = L.twitchPermissions({ ...base, missingEventsScopes: [], eventsWanted: true });
  assert.match(line, /^Holds these Twitch permissions: /);
  for (const s of ['user:write:chat', 'channel:manage:broadcast', ...EVENTS]) assert.ok(line.includes(s), s);
  assert.ok(line.includes('see new follows'));
  assert.ok(!line.includes('two'));
  assert.match(line, /Sign out drops them all\.$/);
  // The token still holds them with the toggle off.
  assert.equal(L.twitchPermissions({ ...base, missingEventsScopes: [], eventsWanted: false }), line);
});

test('only what the sign-in holds is listed', () => {
  const line = L.twitchPermissions({ ...base, hasInfoScope: false, missingEventsScopes: EVENTS.slice(1) });
  assert.ok(line.includes('moderator:read:followers'));
  assert.ok(!line.includes('channel:read:redemptions') && !line.includes('channel:manage:broadcast'));
});

test('chat only: one permission', () => {
  assert.equal(L.twitchPermissions({ ...base, hasInfoScope: false }),
    'Asks Twitch for one permission: user:write:chat — send chat messages as you. Nothing else.');
});

test('signed out: says what Sign in will ask for', () => {
  const out = { ...base, signedIn: false, hasInfoScope: false };
  assert.match(L.twitchPermissions(out), /^Asks Twitch for one permission: user:write:chat /);
  const line = L.twitchPermissions({ ...out, eventsWanted: true });
  assert.match(line, /^Asks Twitch for these permissions: user:write:chat /);
  for (const s of EVENTS) assert.ok(line.includes(s), s);
});

test('a permission held for a kind that is off now is still listed', () => {
  const line = L.twitchPermissions({ ...base, missingEventsScopes: [], heldEventsScopes: [...EVENTS, 'channel:read:predictions'] });
  assert.ok(line.includes('channel:read:predictions — see predictions start, lock and end'));
  assert.ok(line.includes('see new follows'));
});

test('signed out with polls on: the sign-in asks for their permission too', () => {
  const line = L.twitchPermissions({ ...base, signedIn: false, hasInfoScope: false, eventsWanted: true, eventsScopes: [...EVENTS, 'channel:read:polls'].join(' ') });
  assert.match(line, /^Asks Twitch for these permissions: /);
  assert.ok(line.includes('channel:read:polls — see polls start and end on your own channel, for Twitch events'));
});
