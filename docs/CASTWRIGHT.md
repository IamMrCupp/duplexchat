# duplexchat as a Castwright plugin

[Castwright](https://github.com/castwright/castwright) doesn't read chat itself.
It relays a chat stream, and duplexchat is what fills it. The same binary still
runs on its own for OBS — this mode only adds a connection to the engine. The
overlay, dock, panel, `/info`, `config.json` and your sign-ins work the same
either way.

**Supported plugin API majors: 1.** A new major gets added in a minor
release; an old one is dropped only in a later release.

## What it does

- Connects to the engine's `/ws` with its plugin token and says
  `plugin.hello`, with the address duplexchat is really serving on (3131, or
  wherever the port fallback put it).
- Publishes chat to the engine: messages, moderator deletes, bans and
  timeouts, and clears. Only for the platforms the engine picked duplexchat
  for (`chat.twitch` and `chat.youtube`, both by default).
- Offers the overlay as a browser source (`plugin://duplexchat/overlay`) and
  the reply dock as a desk dock (`plugin://duplexchat/dock`). `/info` isn't
  offered — under Castwright the engine owns the title, category and tags.
- Offers the dock's controls as actions, for the desk's chat panel, the
  tablet page and Stream Deck keys (below).
- Answers `GET /healthz`, which the engine checks every 10 s.
- If the engine goes away, duplexchat carries on as the standalone app and
  reconnects — 1 s, doubling to 30 s. Its own pages never wait on the engine.

## Actions

Each one runs the same code as the reply dock, with the same checks. They
come down duplexchat's own authenticated socket, so the page gate (Origin, the
dock token) doesn't apply. The JSON Schemas ship in the archive's `schemas/`.

| Action | Params | Does |
|---|---|---|
| `chat.send` | `{platform: twitch\|youtube\|both, text, target?}` | Sends as the signed-in account. Each platform's length limit applies, and a `both` that's too long for either sends nothing. `target` is the reply target keys the caller was showing (`{twitch: "<key>"}`); a platform whose key moved is refused with `target_changed`. Without it, messages go wherever the targets point now. |
| `chat.clear` | `{platform?}` | Clears the overlay, the dock and the engine's chat stream: one platform's, or both. Nothing is deleted on Twitch or YouTube. |
| `chat.target.get` | none | Where each platform's replies go: the target, its key, the sources to pick from, the sign-in. |
| `chat.target.set` | `{platform, source}` | Picks a source from `chat.target.get`'s choices, as the dock does. Saved. |

`chat.send` answers `{sent, results}` when at least one platform took the
message — each platform's outcome is in `results`, as the dock reads it. When
none did, it's an error: 400 for a bad request (too long, empty), 409 for
duplexchat's own state (not signed in, no target, target moved, another copy
owns sending), 429 for a rate limit, 502 when the platform said no or couldn't
be reached.

**Grant every permission duplexchat asks for.** A plugin can't see its grant
until after it says hello, and the engine refuses a hello that offers actions,
sources or docks it wasn't granted — so with `actions:provide`,
`sources:provide` or `docks:provide` left out, duplexchat can't connect.

## Managed: Castwright starts it

Each release archive has a `castwright-plugin.toml` beside the executable. Put
the archive's files in a folder named `duplexchat` in Castwright's plugins
folder:

| OS | Folder |
|---|---|
| Linux | `~/.config/castwright/plugins/duplexchat/` |
| macOS | `~/Library/Application Support/castwright/plugins/duplexchat/` |
| Windows | `%APPDATA%\castwright\plugins\duplexchat\` |

Then enable duplexchat in the booth's plugin manager. The engine starts it,
watches it, and stops it on exit. duplexchat's `config.json`, `secrets.json`
and `error.log` live in that folder too — or wherever `DUPLEXCHAT_DIR` points,
so a copy you already use keeps its sources and sign-ins.

On `plugin.shutdown` a managed copy exits within the 2 seconds the engine
gives it. If the engine disappears without saying so, a managed copy waits
15 s for it to come back, then exits.

## Attached: it's already running

When duplexchat already runs as a service — the streaming machine's systemd
unit, say — make a token for it in the plugin manager and save it to a file
only you can read. Then start duplexchat with:

```bash
duplexchat --castwright --castwright-token-file /path/to/token
```

`--castwright-api` points it at an engine that isn't on
`http://127.0.0.1:4466`. The token file is read on every connect, so a new
token takes effect on the next reconnect. The token is never printed or
logged.

An attached copy treats `plugin.shutdown` as "the engine is going", not
"stop": it keeps serving OBS and connects again when the engine is back. If
the engine turned the plugin off (`disabled`, `revoked`) it tries again only
once a minute.

## Not in this build

Built with `-tags nocastwright`, duplexchat leaves the adapter out
completely. The flags still parse and say the mode is off.
