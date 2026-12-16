# pintomind-cli

Command-line interface for the [Pintomind / Infoskjermen](https://infoskjermen.no) API. Control your screens, channels, resources, media, and themes from the terminal or from AI-agent skills.

## Installation

### One-line install (Linux and macOS)

```bash
curl -fsSL https://dl.pintomind.com/pintomind-cli/install.sh | sh
```

Downloads the pre-built binary for your OS and architecture to `~/.local/bin/pintomind`. Override the install directory with `INSTALL_DIR`:

```bash
INSTALL_DIR=/usr/local/bin curl -fsSL https://dl.pintomind.com/pintomind-cli/install.sh | sh
```

### Build from source

Requires [Go](https://go.dev/) 1.22+ (or `mise install go`):

```bash
git clone https://github.com/favo/pintomind-cli
cd pintomind-cli
make install
```

### Verify and update

```bash
pintomind version
pintomind version --check   # check for a newer release on GitHub
pintomind update            # self-update to the latest release
```

---

## First-time setup

The fastest way to get started is the guided wizard — it logs you in with your user in the browser (or takes an API key), verifies the connection, and (optionally) installs the AI skills and shell completion:

```bash
pintomind setup init
```

That's it. You can re-run any individual step later:

```bash
pintomind setup claude       # install the Claude Code skill
pintomind setup codex        # install the Codex / ChatGPT-compatible skill
pintomind setup completion   # install shell tab-completion
pintomind setup all          # all three at once (no connection prompt)
```

If you'd rather add the connection by hand, see [Connections](#connections) below.

---

## Connections

Config is stored in `~/.config/pintomind/config.json` (`$PINTOMIND_CONFIG_DIR` overrides the directory). You can have several connections — useful for keeping production and development apart. A connection either logs in with your own user (OAuth) or uses an API key.

> Tip: `pintomind setup init` is the easiest way to add your first connection. The commands below are for managing connections after that.

### Log in with your user (OAuth)

```bash
pintomind login                                        # https://app.infoskjermen.no
pintomind login --url https://app.pintomind.com
pintomind login --name develop --url https://develop.infoskjermen.no
pintomind login --network 7                            # act for network 7 without asking
pintomind login --no-browser                           # print the login URL instead of opening it
```

`login` opens the browser on the server's login page (SSO included). After logging in, the browser asks you to confirm that the Pintomind CLI may log in to your user; choose **Logg inn** to go on or **Avbryt** to cancel, which saves nothing. The browser then sends you back to the CLI on `http://127.0.0.1:<random port>/callback` (authorization code flow with PKCE). The connection is named after the host unless you pass `--name`; logging in again with the same name renews the login.

- **Tokens** are kept in the OS keychain (macOS Keychain, Secret Service on Linux, Windows Credential Manager). Without one they go in `config.json`, readable only by you (mode 0600). `connection show` says which.
- **Refreshing** is automatic: an expired access token, or a 401 from the API, refreshes the login. Parallel `pintomind` processes share one refresh lock, so a rotated refresh token is never sent twice (which would revoke the login). A login lasts as long as it is used; after 90 days without use, or when it is revoked elsewhere, run `pintomind login` again.
- **Client ID:** the CLI logs in as the OAuth client `pintomind-cli`, which has that ID on every server. `--client-id <id>` logs in with another client, which the connection then keeps. Connections saved with the generated develop ID switch to `pintomind-cli` by themselves.
- `login` needs a browser on the same machine. Over SSH, in CI or in scripts, use an API key.

```bash
pintomind logout                     # revoke the login on the server and remove the tokens
pintomind logout --connection develop
```

`logout` keeps the connection's settings, so `pintomind login --name <connection>` logs in again. `connection remove` on an OAuth connection logs out first.

### Accounts and networks

A login belongs to your user, not to one account. Each OAuth connection acts for **one account** (requests carry `Account-Id`) **or one network** (`Network-Id`). `login` asks which after logging in (or picks your only account); switch later without logging in again:

```bash
pintomind accounts                         # accounts your login may act for
pintomind networks                         # networks your login may act for
pintomind connection use-account 123       # act for an account
pintomind connection use-network 7         # act for a network
pintomind connection use-account           # no ID: pick from a list
pintomind --network-id 7 screens list      # another account or network for one command
pintomind --account-id 123 posts list
```

Acting for a network reaches what a network API key reaches: the screens of member accounts that let the network manage them (every account for some network roles) and the network's network-wide webhooks. Your role in the network's account decides: reading needs a role that may view the network, changes need one that may manage it (`CAN WRITE` in `networks`). Endpoints that need an account, such as posts and media, refuse a network connection. If an account requires SSO, `accounts` or `networks` says so; log in again through that SSO.

### Add a connection with an API key

```bash
pintomind connection add main sk-your-key
```

The first connection added becomes the default. You can add more connections if you have multiple api keys

```bash
pintomind connection add alternative-account sk-seondary-key
```

### Show active connection

```bash
pintomind connection show
```

### List connections

```bash
pintomind connection list
```

The active default is marked with `*`.

### Switch default connection

```bash
pintomind connection use alternative-account
```

### Remove a connection

```bash
pintomind connection remove alternative-account
```

### Override connection per command

Use `--connection` to target a specific connection without changing the default:

```bash
pintomind --connection alternative-account screens list
```

### Credentials via environment variables

For CI and headless/scripted use you can skip the stored config entirely. When
`PINTOMIND_API_KEY` is set (and no `--connection` is passed), the CLI uses it
instead of the config file:

```bash
export PINTOMIND_API_KEY=sk-your-key
pintomind me        # Connection: env
```

`PINTOMIND_API_URL` is optional and defaults to `https://app.infoskjermen.no`;
set it to target another endpoint. An explicit `--connection` flag always takes
precedence over the env vars. The env vars take only an API key: an OAuth login
needs the stored connection, so pass `--connection` (or unset `PINTOMIND_API_KEY`)
to use one.

---

## Global flags

| Flag | Description |
|------|-------------|
| `--connection <name>` | Override active connection for this command |
| `--account-id <id>` | Act for this account for one command (OAuth connections) |
| `--network-id <id>` | Act for this network for one command (OAuth connections) |
| `--json` | Output raw JSON (useful for scripting and piping to `jq`) |
| `--verbose` / `-v` | Print HTTP request URL and response status to stderr |

### Lists, pagination and errors

- List commands print `Total: N` from `pagination.total_count` (all matching records, not just the current page) and show `page X/Y` when there are more pages. `--json` output keeps the `pagination` object.
- `--per-page` defaults vary by endpoint (50 for posts, publications, notifications, poster templates, media and media boxes; 200 elsewhere); the maximum is 1000.
- With `--fields`, table output only shows the columns you asked for.
- API errors are printed once to stderr (no usage dump) and the command exits non-zero. Validation errors include the server's details, e.g. `unpermitted params` / `permitted params` and field errors.
- Screen updates and actions (single, `--ids` or `--all`) report each screen the server could not update on stderr, and exit non-zero when no screen was updated.

---

## Commands

### Quick publish

Upload a file or URL and publish it as an image post in one command — use `posts create image` with `--channel-id`:

```bash
pintomind posts create image --image ./photo.jpg --channel-id 7 --name "Lobby photo"
pintomind posts create image --image https://example.com/banner.jpg --channel-id 7 --channel-id 8
pintomind posts create image --image ./photo.jpg --channel-id 7 --duration 10 --full-screen
pintomind posts create image --image ./flyer.jpg --channel-id 7 --until 2026-06-30T17:00
```

Uploads the file, waits for processing, creates the post, and publishes it. Use `--until <YYYY-MM-DD[THH:MM]>` to auto-expire (unpublishes when the time is reached; for other expiry actions use `posts schedule set` after creation). See the [Posts](#posts) section for full flag reference.

### Identity

```bash
pintomind me           # Show user, account or network, and the OAuth client or API key
pintomind me --scopes  # ...with the scopes
pintomind accounts     # OAuth: accounts the login may act for
pintomind networks     # OAuth: networks the login may act for
pintomind network      # Network identity and member/screen stats
pintomind network 14   # OAuth: a given network (default: the one the connection acts for, or your only one)
```

### Screens

```bash
pintomind screens connect 12ABC                    # Connect a new screen using the code it displays
pintomind screens connect 12ABC --channel-id 17    # ...and show a channel immediately
pintomind screens connect 12ABC --name "Lobby screen" --notes "Reception desk"   # ...with name and notes
pintomind screens update 42 --name "Lobby screen"
pintomind screens update 42 --notes "Behind the reception desk"
pintomind screens list
pintomind screens list --online          # Only online screens
pintomind screens list --offline         # Only offline screens
pintomind screens list --page 2 --per-page 50
pintomind screens show <id>
pintomind screens stats                  # Online/offline counts
pintomind screens watch                  # Refresh screen list every N seconds
pintomind screens watch --interval 10
pintomind screens wait-online <id>       # Block until screen comes online
pintomind screens wait-online <id> --timeout 120
```

**Targeting flags** — all screen action commands accept:

| Flag | Description |
|------|-------------|
| `<id>` | Single screen by ID |
| `--ids 1,2,3` | Comma-separated screen IDs (bulk) |
| `--all` | All screens (fetches IDs automatically, uses bulk endpoint) |

**Commands:**

```bash
pintomind screens reload            [id|--ids ...|--all]
pintomind screens reboot            [id|--ids ...|--all]
pintomind screens clear-cache       [id|--ids ...|--all]
pintomind screens upgrade-firmware  [id|--ids ...|--all]
pintomind screens identify          [id|--ids ...|--all]
pintomind screens toggle-night-mode [id|--ids ...|--all]   # --on / --off forces a state instead of toggling
```

**Remote control signals:**

```bash
pintomind screens next          [id|--ids ...|--all]
pintomind screens previous      [id|--ids ...|--all]
pintomind screens play          [id|--ids ...|--all]
pintomind screens pause         [id|--ids ...|--all]
pintomind screens toggle-play   [id|--ids ...|--all]
pintomind screens forwards      [id|--ids ...|--all]
pintomind screens backwards     [id|--ids ...|--all]
```

**Effects:**

```bash
pintomind screens confetti-fire      [id|--ids ...|--all]
pintomind screens confetti-fireworks [id|--ids ...|--all]
pintomind screens school-parade      [id|--ids ...|--all]
pintomind screens snow               [id|--ids ...|--all]   # also: rain, thunderstorm, leaves, hearts, sparkles
pintomind screens snow 42 --duration 60 --intensity high    # seconds (0 = until stopped); low|medium|high
pintomind screens stop-effects       [id|--ids ...|--all]
```

Weather-like effects replace each other; confetti stacks on top. `confetti-fire` is a single burst (no `--duration`).

**Disconnect a screen:**

```bash
pintomind screens delete <id>    # the screen shows a new code and can be connected again
```

**Channel schedule** (day or week plan with channels, night mode and reboot; times in the standard channel's time zone):

```bash
pintomind screens schedule show 42
pintomind screens schedule set 42 --mode daily \
  --day-plan '[{"type":"channel","channel_id":12,"from_time":"08:00","to_time":"16:00"},{"type":"night","from_time":"22:00","to_time":"06:00"},{"type":"reboot","hour":4}]'
pintomind screens schedule set 42 --mode weekly --week-plan @week.json   # blocks carry "wday": 0 (Sun) … 6 (Sat)
pintomind screens schedule set 42 --template-id 3                        # apply and link a template
pintomind screens schedule add 42 --channel 12 --from 07:00 --to 09:30    # one block; --night, --reboot <hour>, --wday for the week plan
pintomind screens schedule show 42 --json | pintomind screens schedule set --ids 43,44 --data -   # copy one screen's schedule
pintomind screens schedule apply-template --ids 43,44 3
pintomind screens schedule clear 42                                         # set, apply-template and clear take --ids / --all

pintomind screens schedule templates list
pintomind screens schedule templates create --name Office --mode daily --day-plan @day.json
pintomind screens schedule templates update 3 --day-plan @day.json        # linked screens follow
pintomind screens schedule templates delete 3
```

Plans are given inline, as `@file.json`, or `-` for stdin, and replace the whole plan; gaps show the standard channel.

**Provisioning tokens** (a player redeems one on first contact to become a screen):

```bash
pintomind screens provisioning create --screen-id 42                 # the secret is shown only now
pintomind screens provisioning create --new-screen --name Lobby --channel-id 7 --expires-in 86400
pintomind screens provisioning list
pintomind screens provisioning revoke <token-id>
```

**Switch channel:**

```bash
pintomind screens set-channel <screen-id> <channel-id>
pintomind screens set-channel --ids 1,2,3 <channel-id>
pintomind screens set-channel --all <channel-id>
```

**Temporary channel override:**

```bash
pintomind screens temp-channel <screen-id> <channel-id> --duration 3600
pintomind screens temp-channel <screen-id> <channel-id> --until 2025-12-31T23:59:00Z
pintomind screens temp-channel --all <channel-id> --duration 1800
pintomind screens temp-channel <screen-id> <channel-id> --toggle
```

**Take a screenshot:**

Saves a JPEG of what the screen shows right now, videos and rotation included. Screenshots work only on screens
whose player supports them (Raspberry Pi and Samsung Tizen players, once updated); other screens give the
`screenshot_unsupported` error. The
screen must be online. Needs the
`screens:screenshot` scope, which OAuth logins get but new API keys don't by default; a login made before the server
offered it must run `pintomind login` again. The screen gets up to 25 seconds to answer, and you can take at most 12
screenshots a minute.

```bash
pintomind screens screenshot <screen-id>                     # saves screen-<id>-<timestamp>.jpg, prints the path and width x height
pintomind screens screenshot <screen-id> --size large        # small, medium (default) or large
pintomind screens screenshot <screen-id> --out lobby.jpg     # write to this file
pintomind screens screenshot <screen-id> --show              # draw it in the terminal (kitty, Ghostty, WezTerm); add --out to save it too
pintomind screens screenshot <screen-id> --out - | imv -     # JPEG on stdout (refused when stdout is a terminal)
pintomind screens screenshot <screen-id> --json              # path, width, height, size, taken_at, bytes
```

**Debug a screen:**

Runs remote console commands on a screen. Needs an API key with the `screens:debug` scope (not ticked by default
on new keys; an OAuth login never gets it) and a screen that is online with butler 0.17.0 or newer; reload the screen to update it. Elements can be
given as a CSS selector or as a path such as `@1/1/2`, which `dom` and `elements` print. Every command supports `--json`.

```bash
pintomind screens debug status <screen-id>                     # what each area shows, seconds left
pintomind screens debug posts <screen-id>                      # every post and whether it is ready, scheduled or hidden
pintomind screens debug post <screen-id> <post-id>             # the post's data as the screen has it
pintomind screens debug logs <screen-id> --level error -f      # recent log lines, keep following
pintomind screens debug network <screen-id> --sort size --desc # requests with service worker and browser cache status
pintomind screens debug network <screen-id> --errors --category image
pintomind screens debug elements <screen-id> .post.visible     # size, position, visibility
pintomind screens debug elements <screen-id> @1/1/2 --full     # all computed styles and the box model (JSON)
pintomind screens debug dom <screen-id> @1/1                   # walk the element tree
pintomind screens debug health <screen-id> --fps               # memory, connection, frames per second
pintomind screens debug eval <screen-id> 'document.title'      # run JavaScript in the screen view
pintomind screens debug eval <screen-id> --path @1/1/2 'return $0.children.length'
cat probe.js | pintomind screens debug eval <screen-id> -
pintomind screens debug loop <screen-id> pause                 # status, pause, resume, toggle, next, previous, next-part, previous-part
pintomind screens debug show-post <screen-id> <post-id>        # jump to a post
pintomind screens debug hide-post <screen-id> <post-id>        # hide until the screen reloads (unhide-post shows it again)
pintomind screens debug highlight <screen-id> .post.visible    # outline elements on the physical screen
```

### Channels

```bash
pintomind channels list
pintomind channels list --sort-by name
pintomind channels list --page 2 --per-page 50
pintomind channels show <id>
pintomind channels posts <id>            # Requires account token
pintomind channels posts <id> --visible                # only currently visible publications
pintomind channels posts <id> --hidden                 # only currently hidden publications
pintomind channels posts <id> --sort-by position       # play order (also: area, created_at, updated_at; append :desc)
pintomind channels posts <id> --sort-by area,position --page 2 --per-page 50
pintomind channels posts <id> --fields id,title,position,will_be_visible_at --json
pintomind channels stats                 # Requires channels:read:stats scope
pintomind channels stats <id>
pintomind channels set-theme <channel-id> <theme-id>
pintomind channels set-theme --all <theme-id>   # Apply to all channels

pintomind channels create --name Lobby                      # screen channel (template AB)
pintomind channels create --name Lobby --template ABC --orientation portrait --extension base-ticker-clock   # extensions: channels layouts
pintomind channels create --name "Our app" --type go
pintomind channels update <id> --name "New name" --theme-id 3
pintomind channels update <id> --template AB --orientation landscape        # screen channels
pintomind channels update <id> --board-label News --board-icon-color "#FFFFFF"   # Go channel header
pintomind channels delete <id>                              # soft-delete; run again to hard-delete
pintomind channels layouts --favorites                      # valid template / orientation / extension
pintomind channels move-post <channel-id> <post-id> --area B --position 0   # F11 = full screen
pintomind channels preview <id>                             # signed link valid for an hour, no login
pintomind channels search kirke                             # public Go channels (channels:search)
pintomind channels search --lat 60.39 --lng 5.32            # nearest first
```

**Share a channel in the Go app:**

```bash
pintomind channels sharing show <id>
pintomind channels sharing start <id> --code menighet       # everyone with the code (made up without --code)
pintomind channels sharing start <id> --invites --web       # only invited email addresses; also on the web
pintomind channels sharing update <id> --web=false
pintomind channels sharing stop <id>
pintomind channels sharing codes add|update|remove ...      # at most four codes
pintomind channels sharing invites list <id>
pintomind channels sharing invites add <id> kari@example.com ola@example.com
pintomind channels sharing invites rename|resend|remove ...
```

### Posts

```bash
pintomind posts list
pintomind posts list --type image
pintomind posts list --type feed,calendar   # comma-separated types
pintomind posts list --archived
pintomind posts list --sort-by created_at:desc
pintomind posts show <id>
pintomind posts update <id> --data '{"name":"Updated name"}'
pintomind posts delete <id>
pintomind posts delete <id> --force
pintomind posts archive <id>               # unpublishes it from every channel
pintomind posts restore <id>               # archived or soft-deleted; not republished
pintomind posts preview <id> --data '{"title":"Draft"}' --channel-id 7   # preview unsaved changes
pintomind posts preview --type plain --data '{"heading":"<p>Hi</p>"}'    # preview a new post
pintomind posts plain-layouts              # valid `variation` values for plain posts
```

Video posts take `video_media_id` for one video or `video_media_ids` for several (`--data`).

**Create posts with typed subcommands:**

Each subcommand accepts `--channel-id` (repeatable), `--area`, `--full-screen`, `--position <n>` (0-based play-order position within the channel area; omit for the channel default), `--background-media-box <id>` (MediaBox id used as the post background — create one first with `pintomind media-boxes create ...`), `--priority <value>` (playback priority, see below), `--document <file-or-url>` (repeatable; uploads to the document media collection and attaches it as a Go document attachment), plus `--until <YYYY-MM-DD[THH:MM]>` to auto-expire (unpublish) the post after creation.

```bash
# Image post — upload files and/or reference existing media IDs
pintomind posts create image --name "Gallery" --image ./a.jpg --image ./b.jpg --channel-id 7
pintomind posts create image --name "Promo" --media 42 --media 43 --duration 10
pintomind posts create image --name "Mix" --image ./photo.jpg --media 55 --channel-id 7
pintomind posts create image --image ./deck.pdf  # PDF is auto-extracted into pages
pintomind posts create image --image ./photo.jpg --template fullpane  # center | maxpane | fullpane | image_grid

# Plain text post
pintomind posts create plain --name "Welcome" --heading "<p>Hello</p>" --channel-id 7
pintomind posts create plain --name "Msg" --body "<p>Content</p>" --body-alignment center --body-fontsize 150
pintomind posts create plain --name "Duo" --heading "<p>Hi</p>" --body "<p>Text</p>" --media 42 --media 43 --variation R13-HTII

# Feed post (creates an RSS/Atom resource automatically)
pintomind posts create feed --name "News" --url https://rss.example.com --channel-id 7

# Calendar post (creates a calendar resource from an iCal/WebCal URL automatically)
pintomind posts create calendar --name "Events" --url https://calendar.example.com/feed.ics --channel-id 7

# Iframe post — embed a webpage, raw HTML, or a remote image
pintomind posts create iframe --name "Dashboard" --url https://dashboard.example.com --channel-id 7
pintomind posts create iframe --name "Announcement" --html "<h1>Hello world</h1>" --channel-id 7
pintomind posts create iframe --name "Banner" --image https://example.com/banner.png --channel-id 7

# HTML shortcut — iframe post displaying inline HTML (same as iframe --html)
pintomind posts create html --name "Notice" --html "<h1>Closed today</h1>" --channel-id 7

# Poster post
pintomind posts create poster --name "Spring campaign" --source-id <template-id> --channel-id 7
pintomind posts create poster --name "Brand poster" --source-id <template-id> --color-palette-id 5
```

**Raw create (any type, full JSON control):**

```bash
pintomind posts create --type image --data '{"name":"Spring","duration_per_item":7,"images":[{"media_id":42}],"template":"fullpane"}'
pintomind posts create --type plain --data '{"heading":"<p>Hello</p>","body":"<p>World</p>","media_box_ids":[201,202],"background_id":301}'
pintomind posts create --type plain --data '{"heading":"<p>Hello</p>","media_box_ids":[201,202],"variation":"R121-HIIT"}'
pintomind posts create --type poster --source-id <template-id> --data '{"name":"My poster"}'
```

Image templates: `center` (centered, full image), `maxpane` (fill, full image), `fullpane` (fill, cropped), `image_grid` (mosaic). The legacy `aspect_ratio` / `grid_layout` / `variation` fields are no longer accepted.

Plain post layout: by default the server picks a grid layout from the body content, media count, and media shape. Pass `--variation <name>` (or `"variation"` in `--data`) to force a named layout, or `auto` to re-run the automatic selection — useful in `posts update` since omitting `variation` there preserves the current layout. `pintomind posts plain-layouts` lists every layout name; `pintomind schemas show post_plain` has the same names, and its `x-variation-details` object describes each one (slot counts, composition, when auto picks it).

Any post type accepts `background_id` (a MediaBox id) as a post background. Pass `null` in `posts update --data` to clear.

Any post type also accepts `priority` (`--priority` on the create subcommands, or `"priority"` in `--data`), controlling how often the post plays in the rotation:

| Value | Behavior |
|---|---|
| `once_per_round` | Normal rotation (default) |
| `twice_per_round` | Shows twice each rotation |
| `between_each_post` | Inserted after every other post in its area |
| `only_post_in_area` | Suppresses the other posts in its area |
| `only_post_in_channel` | Suppresses all other channel posts and fills the screen |
| `every_other_round` | Shows once every two rotations |
| `once_per_hour` | Shows on publication, then at most hourly |

```bash
pintomind posts create image --image ./alert.jpg --channel-id 7 --priority only_post_in_channel
pintomind posts update <id> --data '{"priority":"once_per_round"}'   # back to normal rotation
```

**Publications — manage where a post is displayed:**

```bash
pintomind posts publications <post-id>                          # List a post's channel publications
pintomind posts publish <post-id> --channel-id 7                # Publish to one channel
pintomind posts publish <post-id> --channel-id 7 --channel-id 12  # Publish to multiple channels in one call
pintomind posts publish <post-id> --channel-id 7 --area F11
pintomind posts publish <post-id> --channel-id 7 --full-screen
pintomind posts publish <post-id> --channel-id 7 --position 0    # first in the area's play order
pintomind posts unpublish <post-id>                             # Unpublish from ALL channels
pintomind posts unpublish <post-id> --channel-id 7              # Unpublish from specific channel(s)
pintomind posts unpublish <post-id> --channel-id 7 --channel-id 12 --force
```

**Time schedule — control when a post is visible:**

Each post can carry one schedule combining recurring weekly windows and/or concrete date ranges. Times are evaluated in each channel's local time zone.

```bash
pintomind posts schedule get <post-id>
pintomind posts schedule set <post-id> \
  --recurring-rule 'from_wday=1,to_wday=5,from_time=08:00,to_time=18:00' \
  --period 'from_date=2026-06-01,to_date=2026-06-30,from_time=09:00,to_time=17:00' \
  --expiry-action archive
pintomind posts schedule set <post-id> --clear-periods   # empty just that section
pintomind posts schedule clear <post-id>                 # remove the schedule entirely
```

Flag syntax for `set`:

- `--period 'from_date=YYYY-MM-DD,to_date=YYYY-MM-DD[,from_time=HH:MM,to_time=HH:MM]'` (repeatable)
- `--recurring-rule 'from_wday=N,to_wday=N,from_time=HH:MM,to_time=HH:MM[,weeks=all|odd|even]'` (repeatable; `wday` 0=Sun–6=Sat)
- `--expiry-action delete|archive|unpublish` — behavior when the schedule has fully expired

For a quick "expire at X" use `--until` on `posts create *` / `publish` instead. See `pintomind posts schema time-schedule` for the JSON schema.

**Push notifications — alert the Go mobile app:**

Schedule push notifications for a post. Each is delivered to the notification-enabled devices of every channel the post is published to. Title (max 50) and body (max 150) are optional — leave them blank to auto-fill from the post at send time. A post may have at most 12 pending notifications.

```bash
pintomind posts notifications list <post-id>                    # All notifications (most recent first)
pintomind posts notifications list <post-id> --status queued    # Only pending (or --status sent)
pintomind posts notifications create <post-id> --send-at 2026-07-01T15:30:00Z
pintomind posts notifications create <post-id> --send-at 2026-07-01T15:30:00Z \
  --title "Breaking news" --body "New content has just been published"
pintomind posts notifications cancel <post-id> <notification-id> # Cancel a pending notification
```

`--send-at` is a required future ISO 8601 datetime. The list shows delivery counts (`SENT`) and opens (`READ`) for already-sent notifications.

**Attachments — extra content shown with a post in the Go mobile app:**

Three types: `text` (max one per post — edit it with `update` instead of adding another), `link` (a button; types: `link`, `mail`, `sms`, `tel`, `go_channel`), and `document` (references media in a document media collection). For `mail`, `sms`, and `tel` links, `--url` is the email address or phone number.

```bash
pintomind posts attachments list <post-id>
pintomind posts attachments add text <post-id> --text "<p>More info</p>" --alignment center
pintomind posts attachments add link <post-id> --url https://example.com --label "Sign up"
pintomind posts attachments add link <post-id> --url hi@example.com --link-type mail
pintomind posts attachments add link <post-id> --url +4712345678 --link-type tel
pintomind posts attachments add document <post-id> --media 42          # existing document media
pintomind posts attachments add document <post-id> --file ./menu.pdf   # upload, then attach
pintomind posts attachments update <post-id> <attachment-id> --text "<p>Updated</p>"
pintomind posts attachments delete <post-id> <attachment-id>
```

When creating a post, `--document <file-or-url>` (repeatable) does the document upload + attach in one go:

```bash
pintomind posts create image --image ./poster.jpg --document ./menu.pdf --channel-id 7
```

See `pintomind posts schema attachments` for the JSON schema.

### Resources

```bash
pintomind resources list
pintomind resources list --type feed
pintomind resources list --type feed,calendar   # comma-separated types
pintomind resources list --page 2 --per-page 50
pintomind resources list --include-shared        # also what the account's networks share with it
pintomind resources show <id>
pintomind resources teams <league-id>            # teams for scores_and_fixtures follow_team_id
pintomind resources stats
pintomind resources refresh <id>         # For external resources only
```

**Create resources with typed subcommands:**

```bash
pintomind resources create text --label "Greeting" --text "Hello world"
pintomind resources create feed --url https://rss.example.com --title "News"
pintomind resources create calendar --url https://calendar.example.com/feed.ics --color "#FF5733"
pintomind resources create external-webpage --url https://example.com
pintomind resources create external-image --url https://example.com/banner.png
pintomind resources create qr-code --url https://example.com --label-text "Scan me"
pintomind resources create html --html-code "<h1>Hello</h1>" --title "Notice"
pintomind resources create location --name "Oslo" --lat 59.9139 --lon 10.7522 --country-code NO --timezone Europe/Oslo
pintomind resources create youtube --url "https://www.youtube.com/watch?v=dQw4w9WgXcQ"
```

**Raw create (any type, full JSON control):**

```bash
pintomind resources create --type text --data '{"label":"Hello","text":"World"}'
```

**Update a resource:**

```bash
pintomind resources update <id> --data '{"label":"Updated label"}'
```

**Append items** (for resource types that support it):

```bash
pintomind resources append <id> --items '[{"text":"New item"}]'
```

**Delete a resource** (soft-delete on first call, hard-delete on second; the server's message says which happened):

```bash
pintomind resources delete <id>
pintomind resources delete <id> --force  # Skip confirmation prompt
```

### Media Collections

```bash
pintomind media-collections list
pintomind media-collections list --sort-by title
pintomind media-collections list --page 2 --per-page 50
pintomind media-collections show <id>
pintomind media-collections create --title "Campaign photos" --category image
pintomind media-collections update <id> --title "Updated title"
pintomind media-collections delete <id>
pintomind media-collections delete <id> --force
```

Categories are `background`, `logo`, `image`, `video`, and `document`.

### Media

```bash
pintomind media list <collection-id>
pintomind media list <collection-id> --sort-by created_at:desc
pintomind media show <id>
pintomind media update <id> --name "Lobby photo"
pintomind media update <id> --collection-id <target-collection-id>
pintomind media delete <id>
pintomind media delete <id> --force
```

**Upload a file** (the CLI handles checksum, direct upload, and media record creation):

```bash
pintomind media upload <collection-id> ./photo.jpg --name "Lobby photo"
pintomind media upload <collection-id> https://example.com/photo.jpg --name "Lobby photo"
pintomind media upload <collection-id> ./deck.pdf
```

PDF pages are extracted automatically when a PDF is uploaded to an image or video collection. Word, Excel, PowerPoint and OpenDocument files are split into pages the same way where the server has document conversion enabled. The old `--extract-pages` flag is deprecated and has no effect (it is still accepted so existing scripts keep working).

Uploads return a task immediately (`202 Accepted`). Use `--wait` to block until processing finishes and print the resulting media IDs:

```bash
pintomind media upload <collection-id> ./deck.pdf --wait
```

For advanced flows, claim an already-created direct upload signed ID:

```bash
pintomind media create <collection-id> --source <signed-id> --name "Uploaded file"
pintomind media create <collection-id> --source <signed-id> --wait
```

### Tasks

Media uploads are processed asynchronously. `posts create image` waits automatically. For raw uploads (`media upload` / `media create` without `--wait`), inspect or wait for the task manually:

```bash
pintomind tasks show <id>    # Current state: pending / processing / completed / failed
pintomind tasks wait <id>    # Block until done, print resulting media IDs
```

A failed task's `error` is `too_many_pages` (the document has more pages than allowed), `no_pages` (no pages could be made from the document) or `transcoding_failed` (the video could not be processed).

Task responses include `id`, `status`, `progress` (0–100), `result.media_ids`, and `error`.

### Poster Templates

Poster templates are poster posts shared via the account's content networks that can be duplicated into new account-owned poster posts.

```bash
pintomind poster-templates list
pintomind poster-templates list --sort-by name
pintomind poster-templates show <id>   # includes raw_poster_data
```

### Poster Posts

Poster posts are backed by a `PosterPageResource` that holds the design data.

**Create from a network template (easiest):**

```bash
pintomind posts create poster --name "Spring campaign" --source-id <template-id> --channel-id 7
pintomind posts create poster --name "Brand poster" --source-id <template-id> --color-palette-id 5
```

**Create from scratch:**

```bash
# Create the post, then update the backing resource with poster_data
pintomind posts create --type poster --data '{"name": "Lobby poster"}'
pintomind resources update <resource-id> --data '{"poster_data": "{\"backgroundFill\":\"#ffffff\",\"templateDimensions\":{},\"templates\":{},\"aspectRatio\":\"16/9\"}","color_palette_id": 123}'
```

**Update poster content:**

```bash
pintomind resources update <resource-id> --data '{"poster_data": "<json-string>"}'
```

### Media Boxes

Media boxes are reusable visual slots for plain posts. Create boxes first, then pass their IDs to a plain post in `media_box_ids` slot order. The API picks the plain-post grid variation from the body content, the number of boxes, and their shape — or use `variation` to pick a named layout yourself.

```bash
pintomind media-boxes list
pintomind media-boxes list --type media,emoji
pintomind media-boxes list --post-id <post-id>
pintomind media-boxes show <id>

# Create boxes
pintomind media-boxes create media --media-id 42
pintomind media-boxes create media --media-id 42 --background-size cover --x 0.5 --y 0.5
pintomind media-boxes create icon --icon-name rocket-launch               # icon type defaults to regular
pintomind media-boxes create icon --icon-name rocket-launch --icon-type duotone
pintomind media-boxes create emoji --emoji '✨'
pintomind media-boxes create gif --gif-id xT9IgG50Fb7Mi0only
pintomind media-boxes create unsplash --photo-id abc123
pintomind media-boxes create qr-code --url https://example.com
pintomind media-boxes create pattern --pattern radial     # a theme background pattern: bokha, polygon, tiles or radial
pintomind media-boxes create mascot --animal cat --mood party        # animated animal; --still for the resting pose
pintomind media-boxes create hand --gesture wave                     # animated hand gesture; --still for the resting pose

# Update or delete boxes
pintomind media-boxes update <id> --data '{"icon_name":"fire"}'
pintomind media-boxes delete <id>
pintomind media-boxes delete <id> --force

# Attach boxes to a plain post
pintomind posts create --type plain --data '{
  "name":"Welcome",
  "heading":"<p>Hello</p>",
  "body":"<p>Welcome to the office</p>",
  "media_box_ids":[201,202]
}'
```

Media box types: `media` (requires `media_id`), `icon` (requires `icon_name`; optional `icon_type`: `regular` (default), `thin`, `light`, `bold`, `fill`, `duotone`), `emoji` (requires `emoji`), `gif` (requires `gif_id`), `unsplash` (requires `photo_id`), `qr_code` (requires `url`), `pattern` (requires `pattern`), `mascot` (requires `animal` and `mood`; optional `animated`, default `true`) and `hand` (requires `gesture`; optional `animated`). `--background-size` accepts `cover` or `contain`. Inspect exact fields with `pintomind schemas show media_box_image`, `media_box_icon`, `media_box_emoji`, `media_box_gif`, `media_box_unsplash`, `media_box_qr_code`, `media_box_pattern`, `media_box_mascot` or `media_box_hand`.

Browse available icon names:

```bash
pintomind icons
pintomind icons --json | jq '[.[] | select(.category == "communication")]'
```

### Schemas

Inspect the API schema for resource types (useful for knowing which fields are valid in `--data`):

```bash
pintomind schemas list             # uses GET /schemas.json (falls back to the HTML index on older servers)
pintomind schemas show <id>
pintomind schemas show text
pintomind schemas show feed
pintomind schemas show calendar
```

### Themes

```bash
pintomind themes list
pintomind themes list --page 2
pintomind themes show <id>
pintomind themes stats
pintomind themes create --data '{"name":"Brand","font_family_header_id":1,"font_family_body_id":2,"background_color":"#1a1a2e","text_color":"#ffffff"}'
pintomind themes create --data @theme.json      # every --data flag also takes @file or - (stdin)
pintomind themes update <id> --data '{"color_palette_id":5}'
pintomind themes areas <id>                      # theme areas, extensions (with ids) and the area mapping
pintomind themes set-areas <id> --data '{"*:*:*":{"B":{"style":"accent"}},"*:portrait:*":{"A":{"style":"glass"}}}'
pintomind themes set-effect <id> snow            # snow, rain, thunderstorm, leaves, hearts, sparkles or none
pintomind themes preview-url <id>                # signed preview link, valid one hour
pintomind themes preview-image <id>              # PNG of the preview, saved as theme-<id>-1920x1080.png
pintomind themes preview-image <id> --width 1080 --height 1920 --out portrait.png
pintomind themes preview-image <id> --show       # draw it in the terminal (kitty, Ghostty, WezTerm)
pintomind themes delete <id>
```

Theme areas and extensions are nested in `--data` as `theme_areas_attributes` and
`theme_extensions_attributes`: leave out `id` to add one, pass an `id` from `themes areas` to change
it, and add `"_destroy": true` to remove it. Extensions include `glass_extension` (frosted glass on a
theme area, API only). `areas` (or `set-areas`) replaces the whole mapping of layout areas onto
theme areas; keys may target one orientation (`*:portrait:*`). The skill's
`references/themes.md` has the full field list.

Background image and logo are media boxes. `set-background` and `set-logo` create the box and attach it in one step:

```bash
pintomind themes set-background <id> --file ./background.jpg   # uploads, wraps, attaches
pintomind themes set-logo <id> --file ./logo.png
pintomind themes set-background <id> --media-id 42 --background-size cover
pintomind themes set-background <id> --unsplash-photo-id abc123
pintomind themes set-background <id> --media-box 4711   # attach an existing box
pintomind themes set-logo <id> --media-id 77
pintomind themes set-logo <id> --clear
```

### Color Palettes

```bash
pintomind color-palettes list   # alias: pintomind palettes list
pintomind color-palettes show <id>
pintomind color-palettes create --name "Brand" --primary-color "#1F8A8A" --secondary-color "#F5A623"
pintomind color-palettes update <id> --name "Brand v2"
pintomind color-palettes update <id> --primary-color "#AA2222"   # regenerates that colour's weights
pintomind color-palettes delete <id>
pintomind color-palettes stats
```

A palette update changes every theme using it, and their screens reload.

### Categories

The account's own categories for sorting screens, channels, posts, themes and resources.

```bash
pintomind categories list
pintomind categories show <id>
pintomind categories create --name "Staff" --color blue
pintomind categories create --name "Building A" --scopes screens,channels   # default: all five
pintomind categories update <id> --name "Staff room" --color "#3366FF"
pintomind categories delete <id>             # removed from everything that has it
pintomind categories schema category

pintomind channels update <id> --category-ids 12,15   # replaces the channel's categories
pintomind screens update <id> --category-ids 12
pintomind posts update <id> --category-ids ""         # clears them
pintomind posts list --category 12,15                 # also: channels list, screens list
```

Reading needs `categories:read`; creating, changing and deleting need `categories:write` /
`categories:delete` and an account owner or admin. Themes and resources take
`{"category_ids": [...]}` in `--data`.

### Font Families

```bash
pintomind font-families list   # alias: pintomind fonts list
pintomind font-families list --type remote_css
pintomind font-families show <id>
pintomind font-families stats

# Remote CSS font (e.g. Google Fonts)
pintomind font-families create remote-css --name "Inter" --url "https://fonts.googleapis.com/css2?family=Inter:wght@400;700"

# Upload font files (.ttf/.otf/.woff/.woff2)
pintomind font-families create uploaded --name "MyFont" --font-normal ./MyFont-Regular.ttf --font-bold ./MyFont-Bold.ttf

# Force a text-transform: initial, none, uppercase, lowercase or capitalize (empty clears it)
pintomind font-families create remote-css --name "Bebas" --url "https://fonts.googleapis.com/css2?family=Bebas+Neue" --force-text-transform uppercase

pintomind font-families update <id> --name "Renamed"
pintomind font-families update <id> --force-text-transform none
pintomind font-families delete <id>
```

### Icons, emojis, Unsplash and Giphy

Look up values for media boxes:

```bash
pintomind icons                       # icon names, types and categories
pintomind icons arrow --category ui
pintomind emojis heart                # media_box.emoji
pintomind unsplash forest --page 2    # media_box.photo_id (credit the photographer)
pintomind giphy party --offset 25     # media_box.gif_id ("Powered by GIPHY")
```

### Integrations

Integrations (calendars, social media, Microsoft 365 …) and the resources made from them. Connecting a new one goes through the provider's login in the web app or the Go app.

```bash
pintomind integrations list
pintomind integrations types                    # what the account may connect
pintomind integrations show <id>                # with the resources made from it
pintomind integrations available <id>           # what the provider offers, numbered
pintomind integrations available <id> --group-id <workspace>   # Power BI: one workspace at a time
pintomind integrations add-resource <id> 3      # make a resource from offer number 3
pintomind integrations remove-resource <id> <resource-id>
pintomind integrations delete <id> [--with-resources]
```

A resource used in posts or shared with the network is not deleted; the error says why. An integration with resources is only deleted with `--with-resources`, which deletes them too.

### Webhooks

```bash
pintomind webhooks events
pintomind webhooks list
pintomind webhooks create --event screen.offline --url https://example.com/hook [--screen-id 42]
pintomind webhooks update <id> --enabled=false
pintomind webhooks test <id>
pintomind webhooks deliveries <id>
pintomind webhooks delete <id>
```

The secret is shown only in the create response. **Network-wide webhooks:** with a connection acting for a network (`connection use-network`, or `--network-id`), webhooks are the network's own. A `screen.online`, `screen.offline`, `screen.paired` or `screen.unpaired` webhook created that way fires for every screen the network may manage, including member accounts that join later. Deliveries are batched: events are collected for 30 seconds and sent together with a `screens` list instead of `screen` (at most 500 per delivery), each entry with the screen's `account_id` and its own `occurred_at`. A test delivery uses the same shape.

```bash
pintomind --network-id 7 webhooks create --event screen.offline --url https://example.com/hook
```

### Raw API access

Send any API request directly — useful for endpoints not yet covered by a dedicated command:

```bash
pintomind api /screens
pintomind api /screens/42
pintomind api GET /channels?sort_by=name
echo '{"screen":{"command":"reload"}}' | pintomind api PATCH /screens/42
```

`METHOD` defaults to `GET`. For `POST`, `PATCH`, and `PUT`, the JSON body is read from stdin. The response body is always printed; the command exits non-zero when the server answers with HTTP 4xx/5xx.

---

## Shell completion

Install completions for your user without needing root:

```bash
pintomind setup completion        # auto-detects your shell
pintomind setup completion bash
pintomind setup completion zsh
pintomind setup completion fish
```

**Bash** — writes to `~/.local/share/bash-completion/completions/pintomind`, auto-loaded by bash-completion 2.x. If it doesn't activate immediately, add to `~/.bashrc`:
```bash
source ~/.local/share/bash-completion/completions/pintomind
```

**Zsh** — writes to `~/.zfunc/_pintomind`. Make sure your `~/.zshrc` contains:
```zsh
fpath=(~/.zfunc $fpath)
autoload -U compinit && compinit
```
Then reload: `exec zsh`

**Fish** — writes to `~/.config/fish/completions/pintomind.fish`, auto-loaded immediately.

To just print the completion script (e.g. for manual setup), use `pintomind completion bash|zsh|fish` without `install`.

---

## Scripting examples

Get all screen IDs:

```bash
pintomind screens list --json | jq '[.items[].id]'
```

Reload all online screens:

```bash
pintomind screens reload --all
```

Wait for a screen to come back online after a reboot:

```bash
pintomind screens reboot 42 && pintomind screens wait-online 42
```

Find all channels and pick one by name:

```bash
pintomind channels list --json | jq '.items[] | select(.name | test("lobby"; "i"))'
```

Set a theme on every channel:

```bash
pintomind channels set-theme --all 5
```

Upload a PDF, wait for page extraction, then create an image post from all pages:

```bash
pintomind posts create image --image ./brochure.pdf --name "Brochure" --channel-id 7
```

Inspect valid fields for a resource type:

```bash
pintomind schemas show text
pintomind schemas show location
```

---

## AI Agent Skills

The Pintomind skill is embedded in the binary: a short `SKILL.md` that tells the agent which
reference to read, and `references/` with the details per area (screens, channels, posts,
resources, media, themes, theme design, admin). The agent loads a reference only when the task
needs it.

For Claude Code:

```bash
pintomind setup claude
```

This writes the skill to `~/.claude/skills/pintomind/` (`SKILL.md` and `references/`), making `/pintomind` available as a slash command in any Claude Code session.

For Codex and ChatGPT/OpenAI-compatible agents:

```bash
pintomind setup codex
```

This writes the same files plus `agents/openai.yaml` to `$CODEX_HOME/skills/pintomind`, or `~/.codex/skills/pintomind` when `CODEX_HOME` is unset. The command also works as `pintomind setup openai` or `pintomind setup chatgpt`.

Re-running either command upgrades the installation, including an older single-file one: `SKILL.md` is overwritten and `references/` is replaced as a whole. Other files in the folder are left alone. Run it again after `pintomind update`.

Once installed, agents can interact with your screens on your behalf — listing screens, sending commands, switching channels, uploading media, creating posts, and more.