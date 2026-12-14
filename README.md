<p align="center">
  <img src="html/img/logo-reborn.png" alt="xTeVe Reborn" width="560">
</p>

# xteve-reborn
## M3U Proxy for Plex DVR, Emby Live TV, and Jellyfin Live TV.

A standalone, personally-maintained fork of [xteve-project/xteve](https://github.com/xteve-project/xteve),
started because upstream hadn't seen a real release in about five years. This fork modernizes the
toolchain, fixes bugs, hardens the Plex/Emby streaming path, and gives the web UI a serious visual
overhaul, on top of the original project. Not affiliated with the upstream xTeVe project.

Original documentation for setup and configuration (still largely applicable) is
[here](https://github.com/xteve-project/xTeVe-Documentation/blob/master/en/configuration.md).

Updates come from this repo's own GitHub releases, never upstream's binaries: the app checks for a
newer release daily and shows an "Update available" banner, and can install it (checksum-verified)
with one click or automatically if you turn that on in Settings.

There is a small project website with a quick start at
**[theantipopau.github.io/xteve-reborn](https://theantipopau.github.io/xteve-reborn/)**
(served from [`docs/`](docs/) — edit `docs/index.html` to change it).

---

## Highlights: what this fork fixes or adds over upstream xTeVe

Upstream's last release was `2.2.0`, from 2021. Since then this fork has modernised the build, fixed
bugs that ranged from annoying to genuinely dangerous, and given the web UI a real visual overhaul.
If you only read one section of this README, read this one — it's the summary. The sections after it
are the per-change detail, including how each fix was verified, and
[`runningchangelog.md`](runningchangelog.md) is the full running record.

**Security**
* **Fixed stored XSS in the web UI.** Channel names, group titles and similar fields come from
  whatever M3U/XMLTV provider you point the app at, and they were rendered with `innerHTML` rather
  than as text. A malicious or compromised provider could put markup in a channel name and have it
  execute inside your admin session.
* **Rebuilt password hashing.** The old scheme computed a fast single HMAC and silently ignored the
  per-user salt it was handed, so the same password produced the same hash on every installation.
  Now salted PBKDF2-HMAC-SHA256 at 210,000 iterations, with constant-time comparison.
* **The updater no longer points at upstream's binaries.** Upstream shipped it aimed at
  `xteve-project/xTeVe-Downloads` with automatic install *enabled*, which would have overwritten
  this fork with upstream's build the first time it checked. It now reads this repo's own GitHub
  Releases and verifies a SHA-256 checksum before installing anything.
* A malformed HTTP Basic-Auth header can no longer panic the request goroutine, and the session
  cookie is explicitly scoped (`Path=/`, `SameSite=Lax`).

**Crashes and hangs**
* **Fixed an unrecoverable crash in the core channel database.** `Data.XEPG.Channels` — the map
  behind every channel's mapping and EPG data — was read and rewritten from several goroutines with
  no coordination, and Go maps abort the whole process on concurrent access. A follow-up audit
  found **four more** instances of the same pattern, including the stream-URL cache that's read on
  every single stream start. Each fix was reproduced against `go test -race` *before* being fixed,
  and `-race` now runs in CI.
* **No HTTP client in the app had a timeout.** A provider that accepted a connection and then went
  silent hung a stream goroutine forever. Streams, playlist/EPG downloads, logo fetches and update
  checks now each bound how long they wait — while deliberately leaving long-running live streams
  unbounded so they aren't cut off.
* **Fixed the guide URL the app itself gave you.** The dashboard displayed `/xmltv/xteve.xml`,
  hardcoded, while the file it actually generated was named after the app — so pasting the address
  it showed you into Plex got a 404.
* **Fixed a UI-wide silent freeze.** Every request serialized through one global lock, which a
  10-second background log poll shared — a click landing on a poll was silently dropped, with no
  error and no sign anything had happened. The poll has its own lock now, and requests carry a 15s
  timeout instead of hanging the UI forever.

**Streaming**
* **Backup / failover channels** (ported from Threadfin): up to 3 backup stream URLs per channel. Before
  your client connects, xTeVe Reborn probes the primary and backups and picks a healthy one — preferring a
  source with no active viewers, then the least-loaded source, so the same channel from several providers
  doesn't get stacked onto one account until it hits its connection limit. Channels with no backups pay no
  cost.
* **Stream requests no longer 404** when the client appends a query string or connects through a
  proxy, and the configured User-Agent is now actually sent on M3U/XMLTV downloads (upstream set it
  on the response instead of the request, a no-op).

**The guide stays current**
* **Sources are re-checked every 60 minutes** (configurable, 0 turns it off) instead of only at the
  fixed daily refresh, so an EPG change upstream reaches Plex the same hour instead of the next day.
  Only a source whose content actually changed is re-downloaded, and the checks use conditional
  requests, so a server that supports ETag / Last-Modified answers "not modified" without
  resending the file. The dashboard shows the last refresh and the next check, with a
  **Check sources now** button.
* **The Log page actually works:** it no longer prints literal `&nbsp;`, no longer silently drops
  every other line once it reaches 500 entries, and its writes no longer race each other.
* **Rebuild flags are atomic**, so two rebuilds can't start together and one finishing can't clear
  the other's flag.

**Docker**
* **Runs as a normal user** — set `PUID`/`PGID` (default 1000) and the container takes ownership of
  `/config` at startup. Set `TZ` so scheduled refresh times match your local time.
* **Reports real health.** A `HEALTHCHECK` probes the tuner endpoint, so `docker compose ps`,
  Portainer and Unraid show actual container health and
  `depends_on: {condition: service_healthy}` works.
* The in-app updater is disabled inside a container — update by pulling the image.

**Setup is no longer a guessing game**
* The wizard ends by showing you **the exact address to paste into Plex/Emby/Jellyfin** in a
  copy-button box, with one-line instructions and a manual-entry fallback — and the copy button now
  reports failure honestly instead of always claiming success on plain HTTP.
* The wizard asks whether to **require a login** for the web interface (recommended — the Log page
  displays provider URLs, which usually contain your account credentials), and takes the tuner count
  as a number field.
* **Explains why non-US users see no guide data.** The "PMS" EPG source delegates to Plex/Emby's own
  guide database, which is overwhelmingly US/Canada-focused; the UI now says so and points
  international users at XEPG (bring your own XMLTV) or the dummy-schedule fallback.

**The web UI**
* **Full visual refresh** — a new dark navy/cyan design system built on CSS custom properties
  (colour, spacing, radius), a modern system-font stack, redesigned buttons/inputs/checkboxes/tables,
  a refined sidebar with active-state highlighting, and rounded cards and softer shadows throughout.
* **A light theme that follows your OS** (3.0.2) — the same design in a second colour scheme, picked
  automatically, with no in-app toggle to maintain.
* **Accessibility pass** (3.0.2) — pages declare their language, keyboard focus is visible again
  (buttons had their focus outline removed with nothing replacing it), the detail and mapping popups
  are real dialogs for screen readers, toasts announce through a live region, and the login and
  first-run forms carry autofill hints so password managers can fill them.
* **New icon set and logo.** The old sidebar icons were a mismatched grab-bag of raster PNGs — one of
  which was literally a heart on the *Filter* item. All 8 are now a consistent line-icon family. The
  new logo and favicon appear on every page, including the login and setup screens, which previously
  showed none at all.
* **Redesigned dashboard status bar** as a real stat grid instead of a dense monospace abbreviation
  table, with the long M3U/XEPG URLs broken out into their own row.
* **Real mobile support** — an abandoned `.phone` class that matched no CSS rule was finished, the
  dashboard's viewport tag was re-enabled, and the sidebar now collapses to an icon-only rail on
  phones instead of eating most of the screen.
* **Blocking `alert()` dialogs replaced with colour-coded, auto-dismissing toasts** — and three dead
  ones removed, including a password check that alerted the literal placeholder `"sdafsd"`.
* **Empty states** on every table, pointing at the next action rather than showing a bare header.
* Fixed dropdowns showing no arrow (a global `appearance: none` with nothing added back) and
  `Cancel` buttons rendering as a second primary button with red text on it.

**Under the hood**
* Go 1.16 → 1.24+ (tested on 1.27), every dependency updated, and the abandoned `kardianos/osext`
  dependency removed in favour of the standard library's `os.Executable()`.
* A GitHub Actions CI workflow (`gofmt`, `go vet`, `go build`, `go test` including `-race`) on every
  push and PR, plus a check that regenerates the embedded UI bundle and fails if it's stale.
* **Fixed the embedded web-asset bundle silently going stale**, which had been shipping an
  out-of-date UI inside release binaries. The generator is now deterministic and platform-stable,
  and CI fails the build if it drifts again.
* **Jellyfin is a first-class target** — it speaks the same HDHomeRun tuner protocol Plex and Emby
  do, and a contract suite now pins the discovery fields, lineup shape and generated XMLTV structure
  it depends on. A container-based end-to-end check drives a real Jellyfin through its own setup
  wizard and API, adds this app as a tuner and confirms it persists.
* **Releases are built by CI** from the tag across all five platforms, with the checksums file
  generated automatically, instead of from one Windows machine.
* Removed roughly 4,000 lines of dead legacy JavaScript that was still being embedded into every
  build.

---

## What's new in 3.0.7

Released as `v3.0.7`. It's a drop-in upgrade from 3.0.x: same config folder, same endpoints, no migration.

**Xtream Codes login.** For providers that only allow access through the Xtream API, use
`http://server:port/player_api.php?username=USER&password=PASS` as the playlist's M3U source. Add
`&output=m3u8` for HLS. For the guide, add `http://server:port/xmltv.php?username=USER&password=PASS` as an
XMLTV source.

**Backups without XMLTV.** Without XMLTV (guide source PMS), channels with the same name back each other up
automatically. With XMLTV, **Fill backups** now also uses the same provider's SD/HD/FHD versions, and
channels not mapped to the guide can be backups. A backup on the same account is used only when the main
stream is down.

**Fixed: configured backups were often ignored.** The stream address was stored before its backups were
attached. Backups now apply, and edits to them take effect at the next guide build.

**Guide time offset** per XMLTV source (−12 to +12 hours), for guides whose times are wrong by a fixed
amount.

**Starting channel number per filter.** New channels from a filter are numbered from its starting number.

## What's new in 3.0.6

Released as `v3.0.6` — a drop-in upgrade from 3.0.x: same config folder, same endpoints, no migration.

**Other websites can no longer control xteve-reborn.** With web authentication off (the default), any
website open in a browser on your network could send commands to the web interface, including setting
the ffmpeg path, which runs a program. Browser requests from another site are now refused. The web UI,
Plex, Emby, Jellyfin, curl and scripts are unaffected. Behind a reverse proxy that changes the `Host`
header, the proxy must pass `X-Forwarded-Host`. Turning on web authentication is still recommended if
other people can reach the server.

**Settings can't be corrupted by a crash.** Settings and the channel database are written to a temporary
file and then swapped in, so a crash or power cut mid-save no longer leaves them truncated.

**Streaming fixes.** A memory leak while watching, a tuner that could hold one CPU core at 100% after a
stream failed, the "all tuners busy" video sent with the wrong type, and miscounted tuners when two
clients tune at once are all fixed. A crash risk when the web UI and Plex made requests at the same
time is gone too.

**Faster with large playlists.** A first import of 20,000 channels took over five minutes and now takes a
fraction of a second. Building the guide is faster on large XMLTV files.

## What's new in 3.0.5

Released as `v3.0.5` — a drop-in upgrade from 3.0.x: same config folder, same endpoints, no migration.

**The XMLTV guide mapping works again.** Picking a guide in a channel's mapping popup showed no
channels and an error, because the guide dropdown saved the wrong value in this fork. It now saves
the guide's file name. If a channel was mapped while this was broken, re-select its guide once.

**Failover rejects non-stream responses.** A provider's HTML redirect or "too many connections" page
served with status 200 is no longer picked as a stream. HLS playlists and empty responses behave as
before.

**The server starts when a playlist is broken.** A playlist that can't be read used to stop the
server at startup, if it happened to be the last one loaded. It is now skipped.

**Smaller fixes.** A failed XMLTV file is now removed from the guide list instead of duplicating
entries. The restore, unsaved-settings and delete confirmations use the app's own dialog instead of
the browser's popup. The dashboard shows "Backups on: 0 of N" with a hint to fill backups, and it
shows provider names as text, not HTML.

## What's new in 3.0.4

Released as `v3.0.4` — a drop-in upgrade from 3.0.x. New settings get their defaults on first start,
and the XEPG database gains one field on its next rebuild: no migration step.

**Provider directives survive into the M3U this instance serves.** `#KODIPROP`,
`#EXTVLCOPT`, `#EXTHTTP`, `#EXTGRP` and any other per-stream directive a provider writes are now
parsed and re-emitted between a channel's `#EXTINF` and its URL. That is how a provider-mandated user
agent, custom request headers, or Widevine/clearkey DRM metadata reaches Kodi, TiviMate and VLC.
Plex, Emby and Jellyfin ignore these lines entirely — they are for M3U clients, and only in
no-buffer mode (a buffered re-stream re-produces the video, which drops DRM).

**Source selection now knows the provider's own account limit.** For Xtream Codes providers the
account status (`max_connections`, `active_cons`) is read in the background and folded into backup
selection: a source on an account that is full elsewhere is no longer treated as idle, and between
equally loaded sources the one with more free connections wins. Providers that don't expose it are
unchanged.

**Failover probing is cached for 15 seconds.** A channel with backups probes up to four URLs to pick
one; that is now at most one probe per source per 15s instead of one per play request, so popular
channels stop re-probing every upstream for every viewer.

**The dashboard shows whether failover can work at all.** `Backups on: 812 of 1200` counts active
channels with at least one backup configured, and `Sources: 3 ok` / `1 failing (Provider X)`
summarises the last check of every playlist and XMLTV source.

**Channel thresholds are settings now, not constants.** `plex.channel.limit` and
`unfiltered.channel.limit` (480 by default) are editable in Settings. Nothing above the unfiltered
limit activates automatically until a filter exists — which is why a large Jellyfin or Emby lineup
could look empty — so that is now a field to raise instead of a reason to write a dummy filter.

**Fixed: auto-fill backups silently did nothing after a guide rebuild.** The channel database holds
structs after a rebuild and maps after loading `xepg.json`, and auto-fill only understood maps, so it
skipped every channel and reported that nothing was there to fill. It now handles both. Auto-fill
also matches channel names tolerantly (`HD`, `FHD`, `(Backup)`, `-`/`_` separators) while keeping
numbered and time-shifted channels apart, and gained a **Preview backups** action that reports what
it would change without saving anything.

## What's new in 3.0.3

#### Backup channels that share the load
* **Load-aware source selection** — when a channel offers the same content from several providers,
  the tuner now picks a healthy source with no active viewers first, then the least-loaded one,
  instead of always the first responder. Channels with a healthy, idle primary are exactly as fast
  as before (one probe). The same channel from three providers no longer piles every viewer onto
  one account until the provider cuts it off for too many connections. (Idea credited to
  [c0y0t3d3n/iptv](https://github.com/c0y0t3d3n/iptv) — see Credits.)
* **Auto-fill backups across providers** — one click on the dashboard fills every channel's empty
  backup slots with the same channel's URLs from your *other* providers (case-insensitive name
  match, at most one backup per provider, existing backups preserved; "Rebuild backups" replaces
  them). Multi-provider setups get failover across their whole lineup without editing channels
  one by one.
* **UDPxy works with backups** — with an UDPxy relay configured, backup URLs are now rewritten
  through it too; previously a multicast backup could bypass the relay entirely.

#### Verified harder
* The Docker smoke test fails unless the container's own HEALTHCHECK reports `healthy`.
* The Jellyfin end-to-end workflow now seeds a real provider into the app, asserts a populated
  lineup, follows the `/stream/` redirect to the provider's bytes, and confirms Jellyfin imports
  the channel — previously it only proved tuner registration with an empty lineup.

#### Project
* A small project website: [theantipopau.github.io/xteve-reborn](https://theantipopau.github.io/xteve-reborn/).
* Xtream Codes account status (true provider-wide connection counts) is scoped in
  [issue #1](https://github.com/theantipopau/xteve-reborn/issues/1), not in this release.

---

## What's different from upstream xTeVe (v3.0.7)

Upstream's last tagged release was `2.2.0`, from 2021. Everything below is new in this fork — the
per-change detail behind the highlights above, kept in the order it landed.

#### Toolchain & dependencies
* Go bumped from 1.16 → 1.24+ (tested on 1.27); module renamed `xteve-reborn`
* All dependencies updated to current versions: `gorilla/websocket` v1.4.2 → v1.5.3,
  `koron/go-ssdp` v0.0.2 → v0.9.1, `golang.org/x/{crypto,net,sys,text}` bumped from
  2020-era pseudo-versions to current releases
* Removed the abandoned `kardianos/osext` dependency — it only existed to work around a gap
  in the standard library that hasn't existed since Go 1.8 (`os.Executable()`)
* Added a GitHub Actions CI workflow: `gofmt`, `go vet`, `go build`, `go test` on every push/PR
* `.gitattributes` added to stop line-ending churn on every commit
* Whole tree run through `gofmt`

#### Correctness fixes
* **Channel mapping bug**: the "no XMLTV file/mapping assigned" check in `xepg.go` tested
  `XmltvFile` twice instead of also checking `XMapping` — channels with one set but not the
  other were silently skipped
* **Silent JSON bug**: a stray space in the `buffer.size.kb` struct tag broke `omitempty` for
  that field without erroring
* Fixed several `fmt.Errorf(fmt.Sprintf(...))` redundancies that were tripping `go vet`'s
  format-string checks, and removed dead/unreachable code after unconditional returns
* **Windows build-asset bug**: the dev-mode/production web-asset bundler
  (`html-build.go`) built its generated Go source with raw string concatenation; on Windows,
  file paths contain backslashes, which produced invalid Go escape sequences and could silently
  corrupt or fail to compile the embedded web UI. Now uses `strconv.Quote` and forward-slash-
  normalized keys, so it's correct on every OS
* **Dev-mode fallback bug**: `-dev` mode was supposed to read UI files straight from disk so
  changes show up without recompiling, but it actually gated on the *compiled-in* asset map
  first and 404'd on any file added after the last build. Dev mode now reads from disk directly

#### Plex / Emby connection & streaming reliability
* The live-stream HTTP client was a bare `&http.Client{}` with **no timeout of any kind** — a
  provider that accepted the connection but never responded would hang the stream goroutine
  forever. Replaced with a shared client that bounds dial/TLS/response-header time (so a dead
  provider fails fast) while leaving the response body unbounded (so long-running live TV
  streams aren't cut off)
* Same problem existed for M3U/XMLTV downloads, channel-logo image fetches, and update-version
  checks — all used `http.DefaultClient`/a fresh no-timeout client with no bound at all. Each now
  has an appropriately-sized timeout for what it's fetching (a few seconds for small
  API calls, minutes for large playlist/EPG downloads)
* Disabled the built-in GitHub self-updater's upstream pointer — it shipped pointed at
  `xteve-project/xTeVe-Downloads` with auto-update *on*, which would have overwritten this
  fork with upstream's binaries the first time it checked

#### Web UI
* Full visual refresh of `html/css/base.css` and `html/css/screen.css`: new dark navy/cyan
  design system (CSS custom properties for color, spacing, radius), modern system-font stack
  instead of Arial, redesigned buttons/inputs/checkboxes/tables, refined sidebar navigation with
  active-state highlighting, softer shadows and rounded cards throughout
* New logo and favicon (`html/img/logo-reborn*.png`, `favicon-*.png`) wired into every page,
  including the login/first-run/setup-wizard screens, which previously showed no logo at all
  (`#header.imgCenter` existed in the markup but had never been styled)
* No markup/JS behavior changed by the visual refresh itself — every element ID and class the
  UI's TypeScript relies on was left intact, only the styling

#### UI/UX reliability
* **Found and fixed a silent-freeze race condition**: the whole web UI serializes every
  server request through one global "connection in flight" lock (`SERVER_CONNECTION`), and a
  background log poll (`updateLog`, firing every 10 seconds) shared that exact same lock with
  every user-initiated action. Any click — opening a mapping/user/file popup, Save, Bulk Edit —
  that happened to land while a poll was mid-flight was silently dropped: no error, no
  indication anything happened, just an unresponsive button until the next poll cycle left a
  gap. The log poll now has its own independent lock, so it can never block a real interaction.
  Found this by reading `network_ts.ts`/`menu_ts.ts` after reproducing exactly this symptom
  while testing the mapping editor.
* Added a client-side request timeout (15s): previously, a request that never got a response —
  dropped connection, server restarting mid-request — left the UI-wide lock stuck forever with
  no explanation, requiring a full page reload to recover. It now releases the lock and tells
  the user what happened.
* Set up a working TypeScript build (`ts/*.ts` → `html/js/*_ts.js`) to verify these fixes compile
  cleanly and match the project's existing compiled-output conventions, since the repo didn't
  have a documented, reproducible way to do this before.

#### Security
* **Fixed stored XSS**: channel names, group titles, and similar fields — all sourced from
  whatever M3U/XMLTV provider is configured — were injected into the Mapping/Playlist/XMLTV/
  Filter/Users tables via `innerHTML` instead of `textContent`. A malicious or compromised
  provider could embed markup/script in a channel name and have it execute in the admin's
  browser session. Fixed in the shared table-cell renderer plus three related spots (the
  mapping-detail popup's subtitle, the post-edit row refresh, and the log viewer).
* **Hardened password storage**: the password hashing scheme computed a fast, single HMAC-SHA256
  over a constant message and silently ignored the per-user salt it was given, meaning identical
  passwords hashed identically across every installation. Replaced with salted PBKDF2-HMAC-SHA256
  at 210,000 iterations, with constant-time comparison. **Breaking change**: delete
  `authentication.json` and recreate your user if upgrading from before this fix.
* Fixed a panic: a malformed HTTP Basic-Auth header could crash the request goroutine on an
  out-of-bounds slice access.
* Hardened the session cookie (explicit `Path=/`, `SameSite=Lax`).

#### Fixes sourced from upstream's stale open PRs
xteve-project/xteve has several small, correct, never-merged PRs sitting open for years. Ported
the ones that still apply:
* EPG programs with no poster of their own fell back to a blank image instead of the channel's
  logo, due to a variable-naming bug (`xteve-project/xteve#302`).
* The server's advertised IP was whichever non-loopback address enumeration happened to hit last
  — often wrong on a box with Docker bridges, VPN tunnels, or multiple NICs. Now detected via the
  OS's own outbound-routing decision, falling back to the old behavior if there's no route out
  (`xteve-project/xteve#266`).
* The configured User-Agent was never actually sent on M3U/XMLTV downloads — it was being set on
  the HTTP *response* instead of the *request*, a no-op (`xteve-project/xteve#398`, minus that
  PR's unrelated bundled Dockerfile changes).
* A few missing `resp.Body.Close()` calls and a defer-inside-a-loop that held every image-cache
  download's file handle open until the whole batch finished instead of per-item.

#### Concurrency and a broken guide URL
* **Fixed a crash-on-concurrent-access bug in the core channel database.** `Data.XEPG.Channels`
  (the map backing every channel's mapping/EPG data) was read and rewritten from several
  independent goroutines — WS command handlers, the maintenance loop's scheduled provider
  refresh, any HTTP handler building a lineup or M3U/XMLTV response — with zero coordination
  between them. Go maps panic with a fatal, unrecoverable error on concurrent read/write; this
  isn't a theoretical risk, it's a real crash waiting for the wrong two things to happen at once
  (e.g. editing a channel mapping right as a scheduled provider refresh rebuilds the database).
  Added a dedicated lock around every function that touches this map (`xepgLock` in
  `config.go`), verified it actually fixes the problem — not just that it compiles — by getting
  a C toolchain working so `go test -race` runs at all (it needs cgo), confirming the exact
  unlocked access pattern reliably triggers a data race, then confirming the locked version
  doesn't. `go test -race ./...` is now part of CI so this can't quietly regress.
* **Fixed a broken guide URL.** While testing the fix above end-to-end, found that the app's
  own reported XMLTV guide URL — the one shown in the dashboard and meant to be pasted into
  Plex/Emby — pointed at `/xmltv/xteve.xml`, hardcoded, while the actual generated file is named
  after the app (`xteve-reborn.xml` in this fork). Anyone copying the URL this app itself
  displayed would get a 404. Root cause: this fork's rename from `xTeVe` never propagated to
  these hardcoded literals. Fixed everywhere the filename was hardcoded instead of derived from
  the app name, so it's also correct for anyone who renames the binary again later.
* **Audited the rest of the shared state for the same class of bug**, since the XEPG fix was
  never really about XEPG specifically — it's about anything shared between the maintenance
  loop / WS handlers and the per-request response builder with no lock. Found and fixed four
  more: `Data.Cache.StreamingURLS` (written on every lineup/M3U rebuild, read on every single
  stream start — the hottest path in the app, had no lock at all; given its own dedicated
  `streamingURLsLock` rather than reusing `xepgLock` so a channel-surf never waits on a full EPG
  rebuild), `System.Notification` (same alias-escapes-into-a-response bug as the original XEPG
  fix, on a different map), `Data.XMLTV.Mapping` (the exact same bug, three lines away from
  where it had already been fixed for `Data.XEPG.Channels` — its writer had no lock either), and
  `Data.Streams.*`/`Data.StreamPreviewUI.*`/`Data.Filter`/`Data.Playlist.M3U.Groups.*` (all
  rebuilt wholesale with no lock, read by every WS response). Added regression tests for each,
  verified by temporarily removing a lock and confirming `go test -race` actually catches it
  before restoring the fix — same discipline as the original.

#### Ported from Threadfin
[Threadfin](https://github.com/Threadfin/Threadfin) is a more actively-developed community fork
of xTeVe (1.7k+ stars, regular releases, adds Jellyfin support). Rather than switching to it
wholesale, brought over the pieces that fit this fork's own architecture:
* **Backup/failover channels** — up to 3 backup stream URLs per channel. Before a client connects, each
  candidate is probed and a healthy source is chosen — an idle source first, then the least-loaded one —
  so one dead provider doesn't mean a dead channel, and viewers are spread across providers instead of
  overrunning one account's connection limit. Channels with no backups configured pay no cost — the check
  is skipped entirely.
* **Jellyfin listed as a supported target** — it speaks the same HDHomeRun tuner protocol Plex
  and Emby do, so this should already work; added to the docs accordingly.

#### Clearer EPG source guidance
Addressed a real complaint: Plex only ever showed guide data for US channels, nothing for
international channels (Sky Sports, Australian sports, etc.) or 24/7 loop channels. Root cause is
config, not a bug — the "PMS" EPG Source option delegates entirely to Plex/Emby's own built-in
guide database, which is overwhelmingly US/Canada-focused. The wizard and Settings screen now
explain this plainly and point non-US users at XEPG (bring your own XMLTV guide) instead, plus
mention the existing "xTeVe Dummy" placeholder-schedule fallback for channels with no real EPG
data at all.

#### Web UI structure & polish
* **Replaced the entire sidebar icon set.** The old one was a random mismatched grab-bag — flat
  raster PNGs in inconsistent styles, and the "Filter" nav item's icon was literally a heart
  (favorites, not filtering — clearly a leftover mistake, not a design choice). Redrew all 8 as a
  cohesive, consistent line-icon SVG family, including a proper funnel for Filter.
* **Redesigned the dashboard status bar** from a dense, monospace, table-of-abbreviations into a
  real stat grid: primary at-a-glance numbers (Streams, EPG Source, Errors, Warnings, etc.) up
  front with clear labels, technical details (OS/Arch, DVR IP, UUID) visually de-emphasized, and
  the long M3U/XEPG URLs broken out into their own row instead of competing for space in the same
  grid.
* **Actually implemented mobile responsiveness** that had been started and abandoned: the main
  dashboard's viewport meta tag was commented out (while every other page had it enabled — clearly
  an oversight), and a `.phone` CSS class was referenced throughout the markup but had no matching
  rule anywhere, so it did nothing. Re-enabled the viewport tag, removed the dead class, and built
  real mobile-first behavior: the sidebar collapses to an icon-only rail below 620px width instead
  of eating 60%+ of a phone screen, and the technical stats/URL row hide until there's room for
  them.
* **Added empty states.** Tables (Playlist, Filter, XMLTV, Users, Mapping) rendered as a bare
  header with nothing below when empty, with no indication of why or what to do next. Each now
  shows a short, specific message pointing at the right next action.
* **Removed a dead, misleading setting.** "Automatic update of xTeVe" in Settings still looked
  live and toggleable, but this fork's self-updater is unconditionally disabled at a lower level
  (see the "Plex / Emby connection & streaming reliability" section above) — the checkbox hasn't
  done anything since that change. Removed it rather than leave a control that lies about what it
  controls.
* **Replaced native `alert()` popups with toast notifications.** Blocking browser alerts looked
  jarring next to the rest of the redesigned UI and stop all interaction until dismissed. Added a
  small toast system (color-coded by severity, auto-dismissing, click to close now) and swapped
  every real alert over to it. While auditing every call site, found three that had nothing useful
  to say: a password-confirmation check that alerted the literal placeholder text `"sdafsd"`
  instead of the real inline error message it already sets, and two blank `alert()` calls (one
  fired every time a file picker was dismissed without choosing a file) that just popped an empty
  dialog for no reason. All three were dead debug leftovers - removed rather than converted.

#### Fixed the embedded web-asset bundle going stale, and made sure it can't again
Production builds serve the entire `html/` folder (markup, CSS, JS, images) from a single
generated Go file, `src/webUI.go`, embedded as base64 so the binary is self-contained. A
production-mode smoke test turned up new icon assets 404ing that worked fine in `-dev` mode —
the bundle had gone stale and never picked up several rounds of Web UI work. Root cause and fix,
in order:
* **The generator's map iteration order was random.** Every regeneration reordered its ~90+
  entries even when nothing under `html/` had actually changed, so a real diff and a
  same-content reshuffle looked identical — which is exactly how genuine changes kept getting
  discarded as "just noise" during testing. Fixed by sorting entries before writing them out, so
  regenerating with no source changes now produces a byte-identical file.
* **The sort itself wasn't platform-stable.** It sorted on the raw, OS-native path separator
  (`\` on Windows, `/` on Linux), which compare differently — so a bundle built on Windows and one
  built on Linux from the *same* `html/` tree could still legitimately disagree. Fixed by sorting
  on the already slash-normalized key instead.
* **A `.gitattributes` line-ending rule was silently corruption-prone.** `*.ts text eol=lf`,
  added for the TypeScript sources under `ts/`, also matched `html/video/stream-limit.ts` — an
  MPEG-TS binary video sample that just happens to share the extension. Git's clean filter would
  rewrite `\r\n` byte sequences inside that binary file on its next `git add`. Caught before any
  actual corruption landed (verified with `git hash-object`, filtered vs. `--no-filters`); fixed
  by scoping the TypeScript rule to `ts/*.ts` and explicitly marking the video file binary.
* **16 tracked files had stale CRLF sitting in the working tree.** Left over from before
  `.gitattributes` enforced `eol=lf` — git never retroactively fixes already-checked-out files,
  and `git status`/`diff` hide the discrepancy entirely since they normalize on the fly for
  comparison. The bundle generator reads files directly off disk, bypassing git's filters, so it
  was embedding those stale CRLF bytes. A fresh checkout never has this problem, which is exactly
  why the bug was invisible locally and only surfaced against a truly clean checkout.
* **Added a CI check** (`tools/verify-embedded-assets`) that regenerates the bundle on every push
  and fails the build if it doesn't match what's committed, so this class of bug gets caught
  immediately instead of shipping silently in a release binary.

#### Wizard now ends by telling you exactly what to paste into Plex
Feedback after `3.0.0-pre`: the setup wizard finished silently and dropped straight into the
dashboard, leaving the user to find the right address themselves among several stat-bar fields —
confusing on a box with more than one network interface — and figure out Plex/Emby setup
unassisted. It now ends on a dedicated step: the exact address in a copy-button box, plus one-line
instructions for Plex (Settings → Live TV & DVR → Set Up Plex DVR, with a manual-entry fallback if
auto-discovery doesn't find it) and Emby/Jellyfin. While building this, found and fixed a real bug:
the copy button called `navigator.clipboard.writeText()` unconditionally and always claimed
success — that API requires a secure context (HTTPS or localhost), but this app is normally reached
over plain `http://<lan-ip>:<port>`, so the write silently failed there and the toast lied. Added a
fallback (`copyTextToClipboard()`) that reports failure honestly instead.

#### Follow-up concurrency audit
The `Data.XEPG.Channels` race fix above was never really about XEPG specifically — it's about any
state shared between the maintenance loop / WS handlers and the per-request response builder with
no lock. Audited the rest of `Data`/`System` for the same pattern and found four more real
instances: **`Data.Cache.StreamingURLS`** (written on every lineup/M3U rebuild, read on every
single stream start — the hottest path in the app, had no lock at all; given its own dedicated
`streamingURLsLock` rather than reusing `xepgLock` so a channel-surf never waits on a full EPG
rebuild), **`System.Notification`** (the same alias-escapes-into-a-response bug as the original
XEPG fix, on a different map), **`Data.XMLTV.Mapping`** (the exact same bug, three lines away from
where it had already been fixed for `Data.XEPG.Channels`), and
**`Data.Streams.*`/`Data.StreamPreviewUI.*`/`Data.Filter`/`Data.Playlist.M3U.Groups.*`** (all
rebuilt wholesale with no lock, read by every WS response). Added regression tests for each,
verified by temporarily removing a lock and confirming `go test -race` actually catches it before
restoring the fix.

#### A real self-updater, pointed at this fork's own releases
Self-update was hardcoded off in this fork because upstream's version spoke a proprietary protocol
to the original author's own update server — pointing that at this fork's repo was never an option
since there's no server behind it here. Replaced it with a client for GitHub's public Releases
API, matching the asset naming this fork's own release process produces
(`xteve-reborn_<version>_<os>_<arch>.zip`). Checking for updates (at startup and once daily) is
always on and read-only/safe; installing one is opt-in — by default you'll see an "Update
available" banner and install it yourself with one click, rather than the binary silently
replacing itself and restarting. A settings checkbox turns on fully automatic installs for anyone
who wants that instead. Also fixed a real correctness bug found while building this: naive string
comparison gets prerelease version ordering wrong (`"v3.0.0-pre.10" < "v3.0.0-pre.2"` lexically,
even though pre.10 is newer) — added a small semver-ish comparator with full test coverage instead.

#### 3.0.1
* **The guide now updates itself when your source changes.** Previously the M3U/XMLTV sources were
  only re-downloaded at fixed schedule times (default: once a day at midnight), so an EPG change
  upstream didn't reach Plex until the next day. Now every source is also checked every 60 minutes
  (configurable, 0 = off) and the guide is rebuilt only when a source's content actually changed —
  and only the changed source is re-downloaded. Checks use conditional requests, so a server that
  supports ETag / Last-Modified answers "not modified" without resending the file. The dashboard
  shows when the guide last refreshed and when the next check is, with a "Check sources now" button.
* **Fixed the Log page showing literal `&nbsp;`.** The server encoded spaces as HTML entities, which
  the XSS-safe log viewer then displayed as text.
* **Fixed the log silently dropping new lines once full.** An off-by-range trim (inherited from
  upstream) threw away the newest line on every other write after 500 entries — errors included.
* **Fixed log writes racing.** Each log function created its own mutex per call, which locks
  nothing; all log access now goes through one lock.
* **Fixed stream requests 404ing** when a client adds a query string (or connects via a proxy):
  the stream handler read the raw request URI instead of the parsed path. Found by the new tests.
* **Hardened the updater:** downloads are time-bounded, every release now ships a SHA-256
  checksums file that the updater verifies before installing, only the expected binary is read
  from the zip (the old extractor was open to path traversal), and after a Windows update the new
  process waits for the old one to release the port instead of exiting.
* **Rebuild flags are now atomic.** "Is a rebuild running?" was checked and then set in two steps,
  so two rebuilds could start together, and one rebuild finishing could clear another's flag.
* **Docker runs as a normal user.** The image drops to `PUID`/`PGID` (default 1000) after fixing
  `/config` ownership, and the self-updater stays off in containers — update by pulling the image.
  CI now starts the container and checks it serves the tuner endpoints as a non-root user.
* **Setup wizard asks whether to require a login** (recommended — the Log page shows provider URLs,
  which usually contain your account credentials), and uses a number field for the tuner count.
* **Settings:** reorganized into Playlists & Guide / App Updates sections, number fields where
  they belong, and an "unsaved changes" bar that also warns before you navigate away and lose edits.
* **Maintenance page reloads itself** instead of telling you to "try again later".
* Leftover upstream branding and broken English in the UI cleaned up.
* New tests for the tuner/lineup/stream endpoints Plex actually calls (including backup-channel
  failover), log trimming, source-change detection, and the updater.

#### 3.0.2
No settings or data format changes — safe to drop in over an existing install or container.

* **The web UI has a light theme now.** It follows your OS/browser preference automatically
  (there's no in-app toggle); before this it was dark-only regardless of your system setting.
  The palette was already custom-property based, so this is the same design in a second scheme,
  not a redesign.
* **Accessibility pass.** Pages declare their language; keyboard focus is visible again (buttons
  had their focus outline removed with nothing replacing it, so keyboard users had no idea where
  they were); the detail/mapping popups are proper dialogs for screen readers; toasts are
  announced through a live region; the CSS-background logo is labelled; and the login and
  first-run forms carry autofill hints, so password managers can now fill them.
* **Dropdowns show a dropdown arrow again.** A global `appearance: none` had stripped the native
  indicator with nothing put back, so a `<select>` looked exactly like a read-only text field.
  In the same area, fixed `Cancel` buttons rendering as a *second primary button* with red text
  on it — a stylesheet shorthand was leaving the accent gradient in place.
* **The Docker image reports real health.** A `HEALTHCHECK` probes the tuner endpoint, so
  `docker compose ps`, Portainer and Unraid show actual container health and
  `depends_on: {condition: service_healthy}` works. If you change the app's port, set
  `XTEVE_REBORN_PORT` to match.
* **Smaller binaries.** Removed roughly 4,000 lines of dead legacy JavaScript. The UI moved to
  TypeScript, but the old hand-written files were left behind *and* were still being embedded
  into every build, since the bundler walks the whole `html/` folder.
* **Fixed a file-descriptor leak** in the XMLTV gzip writer — the output file was never closed,
  so every guide rebuild leaked a descriptor and on Windows left the `.gz` locked against being
  replaced. Rare when the guide only rebuilt daily; not rare since 3.0.1 rebuilds it whenever a
  source changes.
* **Jellyfin is covered by tests now.** A contract suite pins the HDHomeRun discovery fields,
  lineup entry shape and generated XMLTV guide structure Jellyfin depends on, and runs in CI on
  every push. A container-based end-to-end check also drives a real Jellyfin through its own setup
  wizard and API, adds this app as a tuner and confirms it keeps it — and it earned its keep on its
  first green run, by catching `/lineup.json` answering `null` instead of `[]` on an install with no
  provider source configured yet.
* **Releases are built by CI.** Tagging a `v*` release now builds all five platforms, packages
  the zips and generates the checksums file automatically, replacing a manual, Windows-only
  build script.

---

## Requirements
### Plex
* Plex Media Server (1.11.1.4730 or newer)
* Plex Client with DVR support
* Plex Pass
* Plex Desktop can crash its transcoder on AAC audio from some providers (reported against
  PMS 1.43.x on x64, see [issue #3](https://github.com/theantipopau/xteve-reborn/issues/3)).
  Mobile clients are unaffected. If a desktop session ends right after it starts, the provider's
  audio is the likely cause; this project does not transcode audio yet.

### Emby
* Emby Server (3.5.3.0 or newer)
* Emby Client with Live-TV support
* Emby Premiere

### Jellyfin
* Jellyfin Server (10.7.1 or newer)
* Jellyfin Client with Live TV support
* Add xteve-reborn as a Live TV tuner source of type "HDHomeRun" — the HDHomeRun tuner protocol
  this project emulates is a de facto standard, so Jellyfin detects it the same way Plex and Emby
  do. The tuner contract and the generated XMLTV guide are covered by tests that run in CI, and
  `.github/workflows/jellyfin.yml` drives a real Jellyfin container through its own setup wizard
  and API to confirm it accepts this app as a tuner and keeps it. Neither exercises a populated
  channel lineup or a playable stream — those need a real provider source — so please open an
  issue if you hit anything Jellyfin-specific.
* If one dead provider URL makes every Live TV channel open stall for up to 100 s, the cause is
  Jellyfin holding a lock across the tuner open ([jellyfin/jellyfin#17319](https://github.com/jellyfin/jellyfin/issues/17319),
  closed upstream, so check your version). Workaround: set `AllowStreamSharing` to `false` on this
  tuner in Jellyfin's `livetv.xml`. Jellyfin then reads the stream URL directly. This app already
  shares one provider connection across all viewers, so you lose only Jellyfin's local buffer.

---

## Features

#### Files
* Merge external M3U files
* Xtream Codes login as a playlist source, for providers that block playlist downloads: enter
  `http://server:port/player_api.php?username=USER&password=PASS` as the M3U source (add
  `&output=m3u8` for HLS). The guide is a normal XMLTV source:
  `http://server:port/xmltv.php?username=USER&password=PASS`
* Merge external XMLTV files
* Time offset per XMLTV source, for guides whose times are wrong by a fixed amount
* Automatic M3U and XMLTV update: a full refresh at scheduled times, plus a check of each source
  every 60 minutes (configurable in Settings → Playlists & Guide) that rebuilds the guide as soon
  as a source actually changes
* M3U and XMLTV export

#### Channel management
* Filtering streams
* Channel mapping
* Channel order
* Starting channel number per filter
* Channel logos
* Channel categories
* Up to 3 backup stream URLs per channel — if the primary fails to respond, the next reachable
  one is used automatically (see the Mapping editor's channel popup)
* Auto-fill backups by channel name, from other providers and from the same provider's SD/HD/FHD
  variants; channels without a guide mapping can be backups too. Without XEPG (guide source PMS),
  channels with the same name back each other up automatically

#### Streaming
* Buffer with HLS / M3U8 support
* Re-streaming
* Number of tuners adjustable
* Compatible with Plex / Emby / Jellyfin EPG

---

## Downloads
Prebuilt binaries (Windows/Linux/macOS, amd64+arm64) are published on the
[Releases page](https://github.com/theantipopau/xteve-reborn/releases). The current release is
`3.0.7`. Each release includes an `xteve-reborn_<version>_checksums.txt` file of SHA-256 hashes, and
is built by CI (`.github/workflows/release.yml`) rather than by hand. You can also build from
source (below).

#### Docker
Official multi-arch images (linux/amd64, linux/arm64) are published to GitHub Container Registry
on every tagged release:

```
docker pull ghcr.io/theantipopau/xteve-reborn:latest
```

```
docker run -d --name xteve-reborn --network host \
  -e PUID=1000 -e PGID=1000 -e TZ=Australia/Sydney \
  -v ./config:/config \
  ghcr.io/theantipopau/xteve-reborn:latest
```

The container runs as `PUID`:`PGID` (default 1000:1000 — use the output of `id` on the host) and
takes ownership of `/config` at startup. Set `TZ` so scheduled refresh times match your local
time; containers default to UTC. To update, pull the new image and recreate the container.

The image defines a `HEALTHCHECK` that probes the tuner endpoint, so Docker, compose
(`depends_on: {condition: service_healthy}`), Portainer and Unraid report real health rather than
just "the process started". It assumes the default port; if you change the app's port in
Settings, set `XTEVE_REBORN_PORT` to match or the container will report unhealthy while still
working.

**Start order matters for Plex.** Plex checks the tuner once, when Plex Media Server starts. If
this container comes up after Plex (common after a host reboot), Plex shows the DVR device as dead
even though tuning works. Start this container before Plex, or restart Plex afterwards.

A [`docker-compose.yml`](docker-compose.yml) example is in the repo. `--network host` (Linux only)
gives Plex/Emby the best shot at auto-discovering the tuner over SSDP, since Docker's default
bridge network doesn't forward the broadcast/multicast traffic that relies on; without it (e.g.
Docker Desktop on Mac/Windows, or if you'd rather keep the container network-isolated), just map
port 34400 and add the tuner in Plex/Emby manually with the address the setup wizard's last step
or the dashboard shows you — see [`Dockerfile`](Dockerfile) for the full image build.

#### Docker images from the original project (Linux 64 Bit)
For the *upstream* xTeve project (not this fork), thanks to @alturismo and @LeeD for creating
these Docker images.

**Created by alturismo:**  
[xTeVe](https://hub.docker.com/r/alturismo/xteve)  
[xTeVe / Guide2go](https://hub.docker.com/r/alturismo/xteve_guide2go)  
[xTeVe / Guide2go / owi2plex](https://hub.docker.com/r/alturismo/xteve_g2g_owi)

Including:  
- Guide2go: XMLTV grabber for Schedules Direct  
- owi2plex: XMLTV file grabber for Enigma receivers

**Created by LeeD:**  
[xTeVe / Guide2go / Zap2XML](https://hub.docker.com/r/dnsforge/xteve)  

Including:  
- Guide2go: XMLTV grabber for Schedules Direct  
- Zap2XML: Perl based zap2it XMLTV grabber  
- Bash: A Unix / Linux shell  
- Crond: Daemon to execute scheduled commands  
- Perl: Programming language

---

## Build from source code [Go / Golang]

#### Requirements
* [Go](https://golang.org) 1.24 or newer

#### Build
```
go build .
```

See [`README-DEV.md`](README-DEV.md) for build/test commands, the generated-artifact rules, and
the project's conventions if you're contributing.

---

## License
MIT — see [`LICENSE`](LICENSE), inherited unchanged from upstream xTeVe.

## Credits

* [c0y0t3d3n/iptv](https://github.com/c0y0t3d3n/iptv) — for two ideas: load-aware source selection (when
  the same channel is available from several providers, prefer the account with the most free connections
  instead of the first one that answers) and auto-merging lineups across providers once channels are
  matched by name — adapted here as the dashboard's "Fill backups from other providers" action. Their tuner
  ([@c0y0t3d3n](https://github.com/c0y0t3d3n)) targets Plex with provider-side EPG and no XMLTV; both ideas
  port cleanly to xTeVe Reborn's XMLTV-based, M3U-driven failover.
* [chtugha/xTeVe-dietpi](https://github.com/chtugha/xTeVe-dietpi) — pointed at by a user as a
  fork worth borrowing from. Nothing in it turned out to be missing here (its updater, manual update
  button, CLI flags, salted hashing and cookie hardening are all in this tree), but checking its
  "restreaming" fix is what surfaced the dead `Content-Length` sets in the buffered send path, and
  the per-stream metadata their own private build added is where 3.0.4's `#KODIPROP`/`#EXTVLCOPT`
  passthrough started.
* [Threadfin](https://github.com/Threadfin/Threadfin) — backup/failover channels and Jellyfin support.
* [xTeVe](https://github.com/xteve-project/xTeVe) — the original project, by [saroxan](https://github.com/saroxan).
