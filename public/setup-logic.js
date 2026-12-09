'use strict';
// The sending setup page's wording, kept out of the page so it can be tested
// in Node (test/setup-logic.test.js) as well as loaded by public/setup.html.
(function (root, factory) {
  if (typeof module === 'object' && module.exports) module.exports = factory();
  else root.SetupLogic = factory();
})(typeof self !== 'undefined' ? self : this, function () {
  // What each Twitch events permission lets duplexchat see.
  const EVENT_SCOPES = {
    'moderator:read:followers': 'see new follows',
    'channel:read:redemptions': 'see channel-point redemptions',
    'channel:read:hype_train': 'see hype trains start and end',
    'channel:read:polls': 'see polls start and end',
    'channel:read:predictions': 'see predictions start, lock and end',
    'moderator:read:shoutouts': 'see shoutouts other channels give you',
    'channel:read:charity': 'see donations to your charity campaign',
    'channel:read:ads': 'see when an ad break starts',
  };

  function eventLine(s, how) { return `${s} — ${EVENT_SCOPES[s] || 'Twitch events'} on your own channel, ${how}`; }

  // The Twitch permissions line. It has to say what the sign-in holds, not
  // what a first sign-in asks for; signed out, what the next sign-in asks for.
  function twitchPermissions(p) {
    const missing = p.missingEventsScopes || [];
    const events = (p.eventsScopes || '').split(' ').filter(Boolean);
    const chat = `${p.scopes} — send chat messages as you`;
    if (p.signedIn) {
      // Every events permission the token holds, wanted now or not; an
      // older server only says what's missing from the wanted ones.
      const held = p.heldEventsScopes || events.filter(s => !missing.includes(s));
      if (held.length) {
        const lines = [chat];
        if (p.hasInfoScope) lines.push(`${p.infoScope} — change the stream's title, category and tags, granted from the stream info panel`);
        for (const s of held) lines.push(eventLine(s, 'granted for Twitch events'));
        return `Holds these Twitch permissions: ${lines.join('; ')}. Nothing else. Sign out drops them all.`;
      }
      if (p.hasInfoScope) {
        return `Holds two Twitch permissions: ${chat} — and ${p.infoScope} — change the stream's title, category and tags, granted from the stream info panel. Nothing else. Sign out drops both.`;
      }
    } else if (p.eventsWanted && events.length) {
      // With Twitch events on, Sign in asks for their permissions too.
      const lines = [chat, ...events.map(s => eventLine(s, 'for Twitch events'))];
      return `Asks Twitch for these permissions: ${lines.join('; ')}. Nothing else.`;
    }
    return `Asks Twitch for one permission: ${chat}. Nothing else.`;
  }

  return { EVENT_SCOPES, twitchPermissions };
});
