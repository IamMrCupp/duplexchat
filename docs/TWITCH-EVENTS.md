# Twitch events

Anonymous IRC gives you chat, subs, raids and cheers. It never tells you about follows,
channel-point redemptions or hype trains. Twitch events fills that gap: duplexchat reads them from
[EventSub](https://dev.twitch.tv/docs/eventsub/) over a WebSocket and shows them as lines in
the chat, on the overlay and in the dock.

This isn't in multichat. It's off until you turn it on, and chat works the same with it off.

## What shows

- **Follows.** `Viewer followed!`
- **Custom channel-point rewards.** `Viewer redeemed Hydrate (500)` — the reward's name and
  cost. If the reward asks for text, that text already shows as the viewer's chat message
  (IRC carries it), so the event line doesn't repeat it.
- **Twitch's built-in channel-point rewards.** `Viewer redeemed Highlight My Message (100)`,
  and the same for Send a Message in Sub-Only Mode, Unlock a Random Sub Emote, Choose an
  Emote to Unlock and Modify a Single Emote. A built-in reward Twitch adds later shows under
  its type's words. The viewer's message, on the two that carry one, already shows as chat.
- **Hype trains.** One line when a train starts, `Hype Train level 1!`, and one when it ends,
  `Hype Train ended at level 3!`. Golden Kappa and Treasure trains, and trains shared with
  other channels, say so: `Shared Golden Kappa Train level 1!`. Progress in between isn't
  shown; it would be a line for every contribution.

Only your own channel: the one you're signed in to Twitch as on `/setup`. That channel also
has to be a source in the panel. The lines go out as that source's lines, so **Clear** and
**Remove** on it work on them as they do on chat.

**Follow floods.** Follow bots can send hundreds of follows a minute. The first five within
10 seconds show one by one. From the sixth on, they go into one line that counts up —
`+1 new follower`, `+2 new followers`, and so on — and replaces itself as it counts. Once
10 seconds pass with no follow, the next one shows on its own line again.

## What doesn't

- **Anything IRC already shows.** Subs, resubs, gift subs, raids, cheers, announcements and
  the rest still come from IRC, as before. EventSub doesn't send a second copy.
- **Hype train progress and top contributors.** Only the start and the end show.
- **Events while it's reconnecting.** EventSub doesn't replay what it sent while the
  connection was down. Those are lost; chat isn't affected.

## Turning it on

1. Sign in to Twitch on **http://127.0.0.1:3131/setup**, if you haven't
   ([SETUP-SENDING.md](SETUP-SENDING.md#twitch) has the steps).
2. Add your own channel as a source in the panel, if it isn't one.
3. In the panel's **Twitch events** card, press **Turn on**.
4. Go back to `/setup`. The Twitch section now says the events need more permissions and
   shows **Grant event permissions**. Press it: it's the same device-code sign-in again,
   this time asking for three more scopes. Approve the code.

The card should go to **on**. If you sign in with events already turned on, the first
sign-in asks for everything at once and step 4 is skipped.

### The permissions

| Scope | What it's for |
|---|---|
| `moderator:read:followers` | see new follows |
| `channel:read:redemptions` | see channel-point redemptions, custom and built-in |
| `channel:read:hype_train` | see hype trains start and end |

An ordinary sign-in doesn't ask for these. Once any of them is granted, later sign-ins from
`/setup` keep asking for all three, so signing in again doesn't quietly take them away.
**Sign out** forgets them; while events are on, the next sign-in from `/setup` asks for them
again.

### In `config.json`

The card writes `twitchEvents` to `config.json`. You can set it by hand too:

```json
"twitchEvents": true
```

`true` is the default kinds: `follow`, `redemption` and `hype_train`. A list turns on only
those:

```json
"twitchEvents": ["redemption"]
```

Turning the card off removes the key. Turning it on again keeps a list that's already there.
Names it doesn't know are kept, so a newer version's kinds survive a save by an older one.
multichat doesn't know the key and drops it if it saves `config.json`.

## The status line

The card shows one status, apart from the Twitch chat source's. A problem with events never
turns chat red.

| Card says | Means |
|---|---|
| **off** | turned off |
| **connecting…** | opening the connection, or waiting to reconnect; the note says why |
| **on** | connected and subscribed. A note lists any kind that isn't showing, and why |
| **on** · a note, grey dot | turned on, but it can't run yet: not signed in, your own channel isn't a source, or this copy doesn't own sending |
| **error** | it can't go on until something changes: no event permissions, the sign-in expired, or Twitch refused every kind |

The notes say what to do: `sign in to Twitch on /setup`, `add your own channel,
twitch.tv/<you>, as a source`, `Twitch events need permissions; grant them on /setup`,
`Twitch sign-in expired; sign in again on /setup`. When Twitch takes a permission back
(`Twitch permission was removed; sign in again on /setup`), only that kind stops.
Redemptions and hype trains are each two subscriptions under the hood; if only one of the
pair stops, the note names it (`built-in rewards: …`, `hype train starts: …`).

After a drop it reconnects on its own, waiting a little longer each time, up to 30 seconds.

**One copy.** If two copies of duplexchat run from the same folder, only the one that owns
sending reads events. The other one's card says `Twitch events come from the copy of the
server that owns sending.`

## On the overlay and the dock

Event lines are the same system lines the overlay already shows for subs and raids, with
one more class per kind: `ev-follow`, `ev-redemption`, `ev-hype_train`. A follow-flood line counts as
`ev-follow`. A theme can style or hide one kind in `overlay.css`:

```css
.msg.ev-follow { display: none; }
```

The `events=` parameter does the same from the URL, on the overlay and the dock:

- `http://127.0.0.1:3131/overlay?events=redemption` — only redemptions
- `http://127.0.0.1:3131/overlay?events=none` — no event lines
- `http://127.0.0.1:3131/dock?events=follow` — the dock takes it too

No `events=` shows every kind. Chat, subs and raids always show; the filter only touches
event lines.

Each line also carries an `event` object (`kind`, `at`, `user`, `platform_id`) for anything
that reads the feed. A follow-flood line doesn't have one.

## Tests

All of it runs against local fakes on `127.0.0.1`; nothing talks to real Twitch.

| What | Where |
|---|---|
| The WebSocket client: handshake, frame lengths, fragments, ping/pong, close, oversized and bad frames, stalls | `internal/ws/ws_test.go`, plus `FuzzReadFrame` |
| Subscribing on welcome, and the follow and redemption lines byte for byte | `internal/twitchevents/client_test.go`: `TestSubscribesAndShows` |
| Built-in channel-point rewards | `TestBuiltinRewards`, `TestBuiltinName` |
| Hype trains: lines, train names, odd payloads, when they're subscribed, one of the pair refused or revoked | `internal/twitchevents/hype_test.go`: `TestHypeTrainSubscribesAndShows`, `TestHypeTrainNames`, `TestHypeTrainOddPayload`, `TestHypeTrainGating`, `TestHypeTrainHalfRefused`, `TestHypeTrainRevocation`, `TestHypeTrainOffDetail` |
| Repeated and stale events dropped | `TestDuplicateAndStaleDropped`, `TestDedupRing` |
| Follow floods | `TestFollowFlood` |
| Missing permissions, Twitch refusing a kind, nothing subscribed | `TestPartialPermissions`, `TestNothingSubscribedGoesIdle` |
| Sign-in expired | `TestSignInExpired` |
| Twitch moving the session; reconnecting; keepalive and backoff | `TestReconnect`, `TestReconnectDialFails`, `TestKeepaliveAndBackoff`, `TestBackoffCaps` |
| Revocations and close codes | `TestRevocation`, `TestCloseCodes` |
| Off, signed out, no source; what restarts a session | `TestWhenItRuns` |
| Rate limits | `TestRateLimited`, `TestRateLimitedTooLong` |
| A panic or a bad event loses one line, not the session | `TestPanicInHandlerIsContained`, `TestInvalidEventShowsWithoutObject` |
| Trouble with events never stops chat | `internal/twitchevents/isolation_test.go`: `TestEventSubTroubleNeverStopsChat`, `TestNoImportOfTheChatReader` |
| The scopes: when they're asked for, kept, reported | `internal/twitchsend/events_test.go` |
| `twitchEvents` in `config.json` | `internal/config/config_test.go`: `TestTwitchEventKinds`, `TestTwitchEventsLoadAndSave`; `internal/sources/store_test.go`: `TestTwitchEventsSurviveSaves` |
| The panel card and its route | `internal/app/events_test.go`, `internal/server/events_test.go` |
| The `event` object | `internal/app/event_test.go`, goldens in `testdata/events/` |
| The real binary: subscribes and shows a follow; a second copy stays out | `events_test.go`: `TestTwitchEventsFromTheBinary` |
| `ev-<kind>` classes and the `events=` filter | `test/event-lines.test.js` (`node --test`) |
