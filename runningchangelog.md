# Running changelog

A working log of changes as they land, newest first. One section per change set,
with what changed, why, and how it was verified.

Distinct from `changelog-beta.md` (upstream's old 2.x beta history) and from the
per-release notes written for GitHub Releases. This file is the running record;
entries here can be rolled into release notes when a version is tagged.

Convention: add new entries at the top under `## Unreleased` (or the version
being worked on), and say plainly what has *not* been verified yet.

---

## 3.0.7 — released

Version `3.0.7.0307` (`xteve.go`), tagged `v3.0.7`, release notes in `tools/release/notes-v3.0.7.md`. README
"What's new in 3.0.7", current-release line, feature list and the docs site updated with the tag.

### Guide time offset per XMLTV source (upstream xteve #205)

- XMLTV source popup has a **Time offset** select (−12 to +12 h, half-hour steps), stored as `offset` on
  the source. `getProgramData` shifts each programme's start/stop (`shiftXMLTVTime`, keeps the zone;
  unparseable times pass through). `saveFiles` rebuilds the guide when an existing source's offset
  changes (other edits to an existing source still do not rebuild, as before).
- Verified: `TestXMLTVOffset`. End to end: a 20:00 programme came out at 19:00 with −1 h; changing it to
  +2 h in the web UI and saving rebuilt the guide with 22:00.

### Starting channel number per filter (upstream xteve #235)

- Filter popup has **Starting channel number** (`startingNumber`). `filterThisStream` returns the matched
  filter's number, stored on the stream as `_filter.start`; `createXEPGDatabase` numbers new channels
  from it, with one search position per starting number over the shared set of used numbers, so ranges
  never collide. Existing channels keep their numbers. Filters are now applied in creation order
  (`createFilterRules` sorted the map keys), so a stream matching two filters always gets the same one.
- Verified: `TestCreateXEPGDatabaseUsesFilterStartingNumber`. End to end: Sport filter at 500 gave
  "Sky Sport" 500 while News channels got 1000/1001; the field shows and keeps its value in the UI.

### Not done, from the same review

- Pruning the output guide to the lineup (m3u-stream-merger-proxy's idea): already the case, `xteve.xml`
  only carries programmes of active, mapped channels.
- Name-based auto-mapping to XMLTV (upstream #367), the cold-tune bootstrap and the other open items in
  issue #3: not started.

### Dashboard wording

- The backup buttons said "from other providers" / "multi-provider"; reworded for same-provider variants.

### Xtream Codes login as a playlist source (issue #4)

- **New** (`src/xtream.go`). An M3U source of the form
  `http://server:port/player_api.php?username=USER&password=PASS` is read through the Xtream API: login
  check (`auth` 1, status Active), `get_live_categories`, `get_live_streams`. The result is written as a
  normal M3U, so filters, mapping, backups and the guide all work unchanged. Channels get
  `channel-id="<stream_id>"`, so channel identity is stable; the order is group, then the provider's
  `num`, so an unchanged lineup is byte-identical and the hourly change check (`src/refresh.go`) does not
  rebuild for nothing. Streams are `/live/<user>/<pass>/<id>.ts`, or `.m3u8` with `&output=m3u8`. The
  guide is added as a normal XMLTV source (`xmltv.php`). Hint text added under the M3U field and in the
  setup wizard.
- Errors never contain the source URL (it holds the password), and the download log line shows only the
  host. The existing `Check File:`/`Save File:` log lines still print the full source URL, as they always
  have for `get.php` URLs with credentials.
- Verified: `TestParseXtreamSource`, `TestBuildXtreamM3U` (mixed string/number ids, a quote in a group
  name, a newline in a name, a stream without id skipped), `TestBuildXtreamM3ULoginFailed`. End to end
  against a fake panel whose `get.php` returns 403: lineup of 3 channels from the API, streams played.
  Not verified against a real Xtream panel.

### Backups without XMLTV and same-provider variants (issue #5)

- **Auto-fill** (`src/autobackup.go`) no longer needs two providers. The same provider's SD/HD/FHD
  variants fill too, after other providers' streams. Channels that are not active (in XEPG mode: no
  guide mapping) are now used as backups; they still do not receive backups.
- **Same-account backups are failover only** (`src/buffer.go`, `sourceAccount`). The load-spreading
  rule moved viewers off a busy-but-working primary to an idle backup. For a variant on the same
  account that would open a second connection on the account instead of sharing the running stream,
  so such a backup is now used only when the primary does not answer. Account = host, plus the user
  for `/live/<user>/...` URLs.
- **PMS mode** (no XEPG, no channel database) has no configured backups. `getLineup` now gives each
  channel the other channels with the same normalised name as backups (`nameMatchedBackups`).
- **Bug: backups never reached the stream in most cases** (`src/system.go`, `createStreamingURL`).
  The streaming-URL cache kept an entry as first created. `buildM3U` registers every channel without
  backups during each guide build, before the lineup does, so the lineup's backups were dropped, and
  later backup edits were never picked up. The entry is now refreshed on every call (same id, so
  client URLs do not change), and `buildM3U` passes the backups too.
- Verified: `TestAutoFillBackupsUsesSameProviderVariants`, `TestAutoFillBackupsPrefersOtherProviders`,
  `TestAutoFillBackupsInactiveChannelsServeAsBackupsOnly` (replacing the two tests that pinned the old
  rules), `TestNameMatchedBackups`, `TestStreamingURLPicksUpBackupChanges` (failed before the fix),
  `TestResolveReachableStreamURLKeepsSameAccountVariantForFailover`. End to end in PMS mode: a dead
  "CNN HD" (503) played from "CNN" on the same panel. `go test -race ./...` clean; race build of the
  end-to-end run reported no races. XEPG-mode auto-fill was tested by unit tests only, not in the UI.

## 3.0.6 — released

Version `3.0.6.0306` (`xteve.go`), tagged `v3.0.6`, release notes in `tools/release/notes-v3.0.6.md`. README
"What's new in 3.0.6", current-release line and the docs site updated with the tag. Fixes from a whole-program review.

### Security

- **Cross-site requests to the web UI and API are rejected** (`src/webserver.go`, `sameOrigin`). The
  websocket's origin check was commented out, and web authentication is off by default, so any website open
  in a browser on the LAN could drive `/data/`. That interface sets the ffmpeg/VLC path and options, which
  makes it command execution. Browser requests whose `Origin` host is not the `Host` (or a reverse proxy's
  `X-Forwarded-Host`) now get 403, on `/data/` and `/api/`. Requests without `Origin` (curl, scripts, Plex)
  are unaffected. Test: `TestSameOrigin`.
- **`ReadHeaderTimeout` of 10 s** on the HTTP server. No read/write timeout, since a stream is one long
  response.

### Data safety

- **Config files are written atomically** (`writeByteToFile`, used by `saveMapToJSONFile` and
  `settings.json`): temp file in the same folder, fsync, rename. A crash mid-write used to leave
  `settings.json` or `xepg.json` truncated. Test: `TestWriteByteToFileReplaces`.

### Streaming (`bufferingStream`, `src/buffer.go`)

- `defer file.Close()` inside the endless send loop queued one deferred call per segment for as long as a
  client watched. Each segment is now copied with `io.Copy`, closed, and flushed.
- The wait-for-first-segment loop spun at 100% CPU when the playlist entry disappeared (no sleep, no exit).
  It now returns, and also exits when the client disconnects.
- The tuner-limit clip set `Content-type` after `WriteHeader`, so it was dropped; it is now `video/mpeg`.
  The same dead header code in the stream path is removed; the stream's type is still sniffed by net/http,
  as before.
- `http.CloseNotifier` (deprecated) replaced by `r.Context().Done()`.
- Registering a client (load, change, store of the shared playlist maps) now runs under `Lock`, as
  `killClientConnection` already did. The buffer's `defaultSegment` map write is also locked now.
- Not fixed here: other buffer goroutines still read the playlist maps unlocked. The buffer keeps segments
  on disk and polls; an in-memory buffer is the larger rewrite, planned for 3.1.

### Speed

- **XEPG database build**: new channels' IDs and channel numbers were allocated with a re-sort and linear
  scan per channel. First import of 20,000 channels: **5 min 27 s before, 0.12 s after**, with identical
  IDs and numbers (sorted digest compared). Test: `TestCreateXEPGDatabaseAllocatesFreeIDsAndNumbers`.
- **Guide build**: programmes are grouped by channel once per guide file instead of scanned per channel,
  and the XML is encoded straight into one buffer. 1,201 channels / 180,096 programmes: 2.13 s before,
  1.63 s after, identical output (sorted digest). The rest is stdlib XML decoding and encoding.
- `mapToJSON` is compact instead of indented. It mostly feeds `json.Unmarshal` thousands of times per build.
  `settings.json` is still written indented.
- `ioutil` replaced by `os`/`io` throughout; `os.ReadDir` skips the per-file stat in the stream loop.

### Build

- CI, Jellyfin and Release workflows take the Go version from `go.mod` (they said 1.24 while `go.mod` says
  1.26).
- CI now compiles `ts/` with TypeScript 5.6.3 (`npx -p typescript@5.6.3 tsc`) and fails on a type error or
  if `html/js` differs. `ts/compileJS.sh` uses the same pinned version. The first push of this check failed:
  the `npx typescript@5.6.3 tsc` form does not run `tsc`, and the three type errors already in
  `ts/base_ts.ts` made `tsc` exit 2. Fixed: the textarea in `legacyCopy` is typed with a cast (same JS), and
  `xValue == NaN` in `sortTable`, which is always false, is removed (same behaviour; one line of
  `html/js/base_ts.js` and `src/webUI.go` change). `tsc` now exits 0 with no diff.

### Checked, no change

- `innerHTML` in `ts/`: every sink with variable input gets a translation string, or provider text that is
  already escaped or set with `textContent`.

### Verified

- `gofmt`, `vet`, `go test ./...`, `go test -race ./...` pass; `src/webUI.go` unchanged.
- Local instance (port 34411) with a fake provider streaming TS at ~600 KB/s, buffer `xteve`, 1 tuner:
  stream starts with `0x47`; a second client on the same channel restreams; a second channel while the
  tuner is busy gets the limit clip as `video/mpeg`; after clients leave, the tuner is released and the
  other channel plays. Repeated with a `-race` build and concurrent clients: 0 races on the streaming path
  (one, in `defaultSegment`, was found this way and fixed).
- Websocket handshake: same origin 101, other origin 403, no origin 101; cross-site API POST 403.
- Browser: the web UI loads and works over the websocket; changing EPG source to XEPG and saving wrote
  `settings.json` with no temp files left, built the XEPG database (1000, 1001) and a valid guide.

### Data race on System.Domain / System.Addresses

`setGlobalDomain` (src/system.go) rewrote `System.Domain` and `System.Addresses.DVR/M3U/XML` from
`r.Host` on every Web/WS/API request. The browser loads the UI's assets in parallel, so these writes raced
each other and every reader (HDHR discover/capability/lineup, M3U/XMLTV builders, stream URLs, image
cache URLs, the WS defaults). A `-race` binary driven by the web UI reported 8 `DATA RACE` warnings at
system.go setGlobalDomain called from webserver.go `Web()`. Racing string writes can tear.

- New `domainLock` (src/config.go), a plain `sync.Mutex` like the other named locks. `setGlobalDomain`
  builds the new values locally and stores all four under the lock in one go.
- Reads go through `getDomain()` and `getAddresses()`; no non-test code reads the fields directly.
  `getDiscover` and the WS status response take one snapshot so a response cannot mix two hosts.
- Behaviour unchanged: the fields still hold the Host of the most recent request (the existing global
  design), now without the race.

**Verified:** `gofmt -l .` empty, `go vet ./...`, `go test ./...` and `go test -race ./...` pass. New
`TestGlobalDomainConcurrentAccess` (src/concurrency_test.go) runs writers against `getDiscover`,
`getCapability`, `getDomain` and `getAddresses`; with the writer's lock removed it fails with 9
`DATA RACE` warnings, with the lock it passes (`-count=3`).
**Verified after merging into 3.0.6:** a `-race` build of the merged tree loaded the web UI in a browser,
then took 200 parallel requests to `/web/`, `/discover.json`, `/lineup.json` and `/device.xml` under two
Host names, plus three concurrent stream clients: 0 `DATA RACE` warnings (8 before the fix).

### Still open

- Not tested against Plex or a real provider.

## 3.0.5 — released

Version `3.0.5.0305`, tagged `v3.0.5` on `92401f3`; all five platform assets and checksums verified.

### Source drift: the shipped JS had changes the TypeScript did not

While preparing this release, `html/js/*.js` was compared with a fresh compile of `ts/*.ts` (TypeScript
5.6.3, fetched into the scratchpad only). Two features shipped in the compiled output but were missing from
the sources, so a `compileJS.sh` run would have removed them:

- `autoFillBackups` (3.0.3, "Fill backups" / "Preview backups" / "Rebuild backups") existed only in
  `html/js/base_ts.js`.
- The `plex.channel.limit` and `unfiltered.channel.limit` settings (3.0.4) existed only in
  `html/js/settings_ts.js`.

Both are now in `ts/base_ts.ts` and `ts/settings_ts.ts`. The `temp.path` placeholder pointed at a
missing key (`tmpPath`); the key that exists is `tempPath`. All five compiled files were regenerated from
the sources. The only other differences are compiler formatting (`} else {` style and a `__extends` helper).
Type errors: the same three that HEAD already had; no new ones.

**Verified:** `node --check` on every compiled file; `go run ./tools/verify-embedded-assets` regenerates the
bundle; `gofmt`, `vet` and `go test ./...` pass.
**Verified in a browser** (local test instance on port 34401, a local M3U and guide served over localhost,
epgSource XEPG, Chrome driven through the Claude in Chrome tools):
- The dashboard reports version 3.0.5 (0305), streams, and the "0 of 3 (none yet: try Fill backups)" hint.
- XMLTV mapping (#2): the mapping popup's guide dropdown has `X1.xml`, not `undefined`, and the channel list
  is populated with `ch1`, `ch3`, `ch2`, with `ch1` selected.
- Unsaved settings: leaving Settings shows the in-page dialog ("You have unsaved settings. Discard them?",
  Cancel/Discard). Cancel keeps the page and the dirty flag; Discard clears the flag and opens Mapping.
- Delete playlist: "Delete this playlist?" with Cancel/Delete. Cancel leaves the playlist in place.
- Dashboard sources text is set with `textContent`: a crafted `sources` value (markup in it) shows as text, no
  element is created and no handler runs. Run by calling the page's `createLayout()` with a changed value, not
  from a live failing provider, which did not reach the source status path in this test.

### Fixes in this batch

- **XMLTV slice removal** (`src/xepg.go`, `createXEPGMapping`). A failed XMLTV file was removed with
  `append(Files, Files[i+1:]...)`, which kept the bad file and duplicated the tail. It is now
  `append(Files[:i], Files[i+1:]...)`. A standalone check on the same list: before `[a.xml bad.xml c.xml c.xml]`,
  after `[a.xml c.xml]`. Not covered by a Go test, because the function reloads its input from disk.
- **Native confirm() replaced** with `askConfirm()` in `ts/base_ts.ts`, which uses the existing
  `popup-custom` dialog. Converted: restore (`restore`), unsaved settings (`openThisMenu`), and delete
  (`savePopupData`). The new `button.discard` label is in `html/lang/en.json`.
- **Mapping popup guard**: `getPrograms` uses `xmltvMap[file] || {}`, so an unknown saved guide shows an
  empty list instead of throwing.
- **Dashboard text, not HTML**: `createLayout` writes server values with `textContent`. The "sources" value
  names a failing provider, which is provider-controlled text. The M3U and XMLTV address strings (which
  contain `<br>`) have no matching element on the dashboard, so nothing that used to render markup changes.
- **Zero backups hint**: "Backups on: 0 of N" shows "(none yet: try Fill backups)" when N > 0.
- **Server exited at startup on a broken playlist** (`src/data.go`, `buildDatabaseDVR`). A playlist whose
  file could not be parsed set the function's named `err` and was removed from the list with
  `append(playlistFile[:n], playlistFile[n+1:]...)` while the loop ranged over it, which also skipped
  entries. When the broken playlist was the last one read, `err` was returned, `config.go` called
  `ShowError` and `os.Exit(0)`. The parse error now lives in a local `parseErr`, and the broken file is
  skipped with `continue`. The removal was not needed: `playlistFile` is only used by that loop.
  Regression test `src/playlist_load_test.go` (`TestBuildDatabaseDVRSkipsBrokenPlaylist`): fails on HEAD with
  "Broken: Local copy of the file no longer exists, want nil", passes with the fix.
  This was found by running the 3.0.5 build with a deliberately broken provider.

### Still open

- A browser test of the dialogs, the dashboard, and the mapping popup on a running build from this tree.
- The `-info` config-folder side effect, noted earlier, is not changed.


### XMLTV channel mapping lists nothing (#2)

The guide dropdown in the mapping popup took each option's value from `getValueFromProviderFile(..., "file.xteve")`.
That key is `"file." + System.AppName`, and `AppName` is `xteve-reborn` in this fork, so the lookup returned
`undefined` for every XMLTV file. The saved value became the string `"undefined"`, and `getPrograms` then called
`getObjKeys(undefined)` and threw. The channel list stayed empty and the user saw an error, which is the report.

Fix: the option value is now the file's basename, the same key `xmltvMap` and the backend already use
(`ts/menu_ts.ts`, mirrored by hand into `html/js/menu_ts.js`, since there is no `tsc` on this machine).
Existing mappings saved as `undefined` need the guide re-selected once.

**Verified:** ran the compiled `menu_ts.js` in a Node VM with a stub DOM against a sample server state. Before:
the guide option value is `"undefined"` and `getPrograms` throws. After: the value is `"X1.xml"` and the channel
list is populated. Embedded bundle regenerated and idempotent; full `go test` suite green.
**Not verified:** clicked through in a real browser against a live provider.

### Probe rejects non-TS 200 responses (#3 §2)

`isStreamURLReachable` returned true on any 200. It now reads the first packet boundaries of the body and
requires the MPEG-TS sync byte (`0x47`) at each 188-byte boundary it received. A provider's HTML redirect or
error page with a 200 status no longer wins failover. An empty or stalled body keeps the old status-only answer,
and `.m3u8` URLs are exempt because HLS playlists are not TS. The read is bounded by a 5 s context.
Covered by `TestIsStreamURLReachable` (HTML rejected, TS accepted, HLS accepted).

**Not caught:** a connection-cap card that the provider sends as valid TS on a 200 (the report's second case). That needs
content-level detection and is not in this change.

### Docs from #3 §5

README now notes the Plex start-order problem (Plex checks the tuner once at startup), the Jellyfin Live TV stall
and its `AllowStreamSharing=false` workaround (upstream jellyfin/jellyfin#17319, closed upstream), and the Plex
Desktop AAC transcoder crash as reported.

### Known, not yet done (from #3, roughly by value)

1. Cold tune: the first press often fails because Plex gives up after ~6 s with no bytes. A "tuning in" TS bootstrap
   could hold the connection. The reporter found that Plex rejects synthetic bootstraps unless audio leads the mux,
   so this needs real work and a real Plex test, not a quick patch.
2. Audio: serve AC3 (or MP2) from the tuner, or add a "re-encode audio to AC3 for Plex" option, to avoid the Plex
   Desktop AAC crash. Browser clients cannot decode AC3, so this has a cost.
3. Warm joins start mid-GOP, which shows as pixelation on direct-play clients. Fix: scan to the next SPS and start at
   the preceding PAT.
4. Connect-once: fold the probe into the real connection so a probe does not burn a provider slot on 1- or 2-slot accounts.

---

## 3.0.4 — released

Tagged `v3.0.4` on `1b1b3ce`, published by the release workflow with all six assets and marked
*Latest* (so `releases/latest` and the in-app updater both resolve to it). Verified from the
published assets, not just from CI: `sha256sum -c` passes for the Windows zip, its only zip-root
entry is `xteve-reborn.exe`, and that binary carries `3.0.4.0304` plus `v3.0.4` (the `-ldflags`
`ReleaseTag` it upgrades against). Release body matches `tools/release/notes-v3.0.4.md` byte for
byte. On `main` before tagging, all four workflows were green — CI ran gofmt, vet, build, `go test`
**and `go test -race`** plus the embedded-bundle drift check, the Jellyfin workflow's containerised
end-to-end check passed, Docker's container health assertion passed, and Pages deployed the updated
site. The multi-arch `ghcr.io/theantipopau/xteve-reborn:v3.0.4` image built and pushed from the tag.

### Per-stream directive passthrough (#KODIPROP, #EXTVLCOPT, #EXTHTTP)

A user on the launch post pointed at [chtugha/xTeVe-dietpi](https://github.com/chtugha/xTeVe-dietpi) and
mentioned that their private build (based on it) raised the channel limit and added "metadata inclusion
for each stream (e.g. kodiprop, clearkey)". The fork itself adds nothing that isn't already here — its
updater, manual update button, `-restore`/`-branch`/`-info` flags, salted hashing, cookie
`Path`/`SameSite` and dependency versions are all in this tree already — but its headline "Plex
restreaming" fix prompted a check of the buffered send path: `buffer.go` still set
`Content-Length: 0` before writing the first segment. That turned out to be **dead code**:
`bufferingStream` calls `w.WriteHeader(200)` first, so the header map is already snapshotted and a later
`Set` is ignored. Verified by probing both orderings against Go's server (CL set after `WriteHeader`:
940/940 bytes delivered; set before: `wrote=0`, empty body). The two leftovers are now gone and the
invariant is documented in a comment.

The real gap was per-stream directives: the M3U parser deleted every `#` line, and the M3U this instance
serves emitted only its own `#EXTINF`. Now:

- The parser collects `#`-prefixed lines per stream into `_directives` (newline separated, provider
  order preserved); the channel's own `#EXTINF` was already split off. They are not added to `_values`,
  so filters are unaffected.
- `M3UChannelStructXEPG` / `XEPGChannelStruct` carry it as `x-directives`, refreshed from the provider
  file on every rebuild like the URL — no database migration, existing `xepg.json` entries just gain the
  field.
- `buildM3U` emits the directives between the channel's `#EXTINF` and its stream URL.

The parser test asserts order and that directives never leak into `_values` (which drives filters), and
the M3U test asserts the exact line placement plus that a channel without directives is unchanged.

That is what gets a provider-mandated `http-user-agent` (`#EXTVLCOPT`) or `#EXTHTTP` headers to
Kodi/TiviMate/VLC, and what carries `#KODIPROP` licence metadata for DRM. Plex, Emby and Jellyfin parse
none of it, and buffered re-streaming drops DRM regardless — stated plainly because "kodiprop support"
sounds like DRM in Plex and is not.

**Verified:** new parser test (`directives_test.go`) pins capture, order and non-leakage into `_values`;
new `m3u_test.go` pins placement between `#EXTINF` and the URL plus the untouched no-directive channel;
full suite, gofmt, vet and build clean; embedded bundle regenerated. **Not verified:** against a real
Kodi/TiviMate client.

### Source selection v2: Xtream account limits + cached probes

The 3.0.3 load model only knew *this* instance's viewer count, blind to other apps sharing an account.
For Xtream Codes providers (`user_info`), `max_connections`/`active_cons` are now read in the background
(single-flight, 3s timeout, 2 minute TTL, 30s minimum gap, capped host map) and used by selection:

- a source whose provider account is **full** is no longer treated as idle — both the primary fast path
  and the idle-backup early return check it,
- between equally loaded sources, more free connections wins,
- providers with no known limit are never assumed full and keep the old behaviour.

Discovery is by playlist URL: a source carrying `username`/`password` query parameters is Xtream, and the
`player_api.php` endpoint is derived from it. The request path never waits for a provider — it reads the
cache and, when stale, starts one background refresh. Chosen sources now log their remaining provider
connections when known.

Reachability probes are cached for 15 seconds (`isStreamURLReachableCached`), so a channel with backups
stops re-probing up to four URLs per play request. The cache is process-wide, so tests reset it
(`resetStreamProbeCache` in `setupTunerTest` and `setActiveConnections`): a closed test server's port can
be handed straight back out.

**Verified:** new `provider_capacity_test.go` (Xtream URL detection, quoted and numeric `user_info`
parsing, unknown providers, capacity-aware selection with a saturated account, avoiding a full provider)
and the 7 existing failover tests still green. **Not verified:** against a real Xtream account. The
freshness gap was closed before release: the maintenance loop (60s tick) now calls
`providerCapacityMaybeStale()`, so the account status is warm before the first play of a channel
rather than only after one.

### Channel thresholds are settings; dashboard shows failover coverage and source health

The 480-channel thresholds were constants. They are now `plex.channel.limit` and
`unfiltered.channel.limit` in `settings.json`, editable in Settings next to the source-check interval,
default 480 (historical), capped at 100000. `saveSettings` is the single place deriving
`System.PlexChannelLimit`/`System.UnfilteredChannelLimit`, so a change applies on save and an older
`settings.json` behaves exactly as before. Advisory only — warnings 2000/2001 and the "activate
everything when no filter exists" gate — and the setting descriptions say so.

The dashboard gained `Backups on: N of M` (active channels with at least one backup, read from both
stored shapes with no JSON round-trip) and `Sources: 3 ok` / `1 failing (name)`, from a new per-source
status recorded on every provider fetch and source check.

**Verified:** build, full suite, gofmt clean; bundle regenerated; a live instance was started and
served `/web/js/settings_ts.js` with both new labels rendered (31.6 KB, no unresolved placeholders),
and the new template test covers every UI file. **Not verified:** the dashboard itself could not be
rendered end-to-end without completing the first-run wizard, so the two new stat fields are covered
by the code path and the id-binding only.

### Fixed: auto-fill backups skipped every channel after a rebuild

`Data.XEPG.Channels` holds `XEPGChannelStruct` values after a rebuild and maps after a loaded
`xepg.json`; `autoFillBackups` only accepted maps and skipped anything else, so on a normally rebuilt
database it found no channels at all and reported "No two providers share a channel name". It now
converts and keeps the entry as a map when needed. Auto-fill also matches names tolerantly
(`normaliseChannelName`: bracketed markers, separators and format/quality tokens such as
`HD`/`FHD`/`4K`/`HEVC` dropped; digits and ordinary words kept, so `BBC One +1` stays distinct) and
gained a `dryrun` option that reports the plan — up to ten examples in the log — without writing or
rebuilding. The dashboard has a **Preview backups** action for it.

**Verified:** new tests for the struct-entry regression, the tolerant matcher (table-driven),
non-matching neighbours, and dry run with and without `overwrite` (asserting nothing was written to
memory or disk).

---

## 3.0.3 — released

### Load-aware backup selection (idea credited to c0y0t3d3n/iptv)

A user of the launch post pointed at their own tuner ([c0y0t3d3n/iptv](https://github.com/c0y0t3d3n/iptv)),
whose best idea is provider selection by *most free connections* rather than first response. Backup
channels now do the same, within what a plain-M3U proxy can know:

- A healthy **and idle** primary still wins after a single probe — that fast path costs exactly what the
  old first-responder behavior cost, so nothing got slower.
- If the primary is down **or already serving streams**, the first reachable source with no active viewers
  wins. With several providers offering the same channel, this stops piling viewers onto one account until
  the provider cuts it off for too many connections.
- If every reachable source is busy, the one with the fewest active viewers wins (deterministic order).
- Nothing reachable: the primary is returned unchanged, exactly as before.

Counts come from the buffer's `BufferClients` registry (per playlist + URL hash), which is what
`killClientConnection` decrements on disconnect — the only signal that tracks *live* load; this instance
only, not the provider's account-wide count (that would need Xtream Codes support). `activeClientConnections`
sums `ClientConnection.Connection` values across playlists sharing a URL hash. A pre-existing fast path
was also preserved deliberately: the least-loaded sort only runs when no idle source exists, and the
warning reworded (4007) since the primary is no longer necessarily unreachable when a switch happens —
the UI's backup-channel description updated accordingly (bundle regenerated, byte-identical rule holds).

**Verified:** 7 failover tests pass (3 pre-existing, 3 new for idle-preference, dead-primary and
least-loaded paths, plus the reachability checks); gofmt/vet/build clean; full suite green. `go test
-race` still CI-only (no local cgo). **Not verified:** against real multi-account providers; duplicate
backup URLs equal to the primary are skipped, but same-channel-different-URL dedup across playlists is
left to the operator.

### UDPxy rewrite now covers backups too

With an UDPxy relay configured, only the channel's primary URL was rewritten from `udp://@...` to HTTP
through the relay — a backup selected on failover could bypass UDPxy entirely, and udp:// URLs cannot be
probed for reachability anyway. All candidate URLs (primary + backups) are now rewritten before source
selection, so whichever source wins is both probeable and directly playable by the client.

**Verified:** new end-to-end test drives `Stream` with a fake UDPxy relay whose primary address 404s and
backup serves: the tuner must fail over *through the relay* for the test to pass.

### Docker CI asserts the container reaches `healthy`

The Docker workflow built and started the image but never checked Docker's own verdict. The smoke test
now polls `docker inspect .State.Health.Status` until it reports `healthy` (with a generous budget sized
after the HEALTHCHECK's interval/start-period/retries) and fails the job otherwise.

### Project website on GitHub Pages

A single static page at `docs/index.html` — no framework, no build step, self-contained (the logo is
embedded as a data URI) — with a hero, feature cards, a three-step quick start, and credits. Rendered in
the brand palette sampled from `branding/reborn-logo-source.png` (#00d5fe cyan on near-black navy), light
and dark schemes follow the OS. The README links it and the repo homepage points at it.

**Verified:** rendered in the built-in browser at mobile and desktop widths in both color schemes (logo
loads, cards grid, quick start, no broken images). **Not verified in CI:** Pages publishing itself is a
repo setting, not a workflow.

---

## 3.0.3 — tag, assets and CI

Tagged `v3.0.3` on `97fbbdc` and published by the release workflow with all six assets (checksums
verified, zip roots correct, binaries carry `3.0.3.0303`). The Jellyfin workflow's first phase-2 run
failed on one real finding: `/LiveTv/Channels` returns `{Items: [...]}`, not a bare array — fixed in
that same commit, now green. The multi-arch GHCR build for the tag completed (about six minutes, arm64
under QEMU).

### Auto-fill backup channels across providers (bulk action)

The other half of the c0y0t3d3n/iptv idea, adapted to this app's model: the dashboard's XEPG Channels
card now has **"Fill backups from other providers"** and **"Rebuild backups"** actions. The backend
(`autoFillBackups`, `src/autobackup.go`) groups active channels by normalised name (case/whitespace
-insensitive), and for every name carried by **two or more providers** fills each channel's empty backup
slots with the other providers' URLs: at most one backup per provider, never the channel's own URL, never
duplicating a configured backup, deterministic order. "Rebuild" (with confirm) rebuilds all three slots of
multi-provider channels from scratch, replacing manually-entered ones. The result is saved exactly like a
mapping save and one XEPG rebuild runs through the same single-flight scan guard (`triggerXEPGRebuild`,
extracted from `saveXEpgMapping` - identical behavior, now shared). When nothing can be filled, the toast
says why (single-provider names, no shared names, or already-full slots).

**Verified:** 6 unit tests (both directions, existing backups preserved, same-provider never used,
overwrite, inactive/unnamed skipped, save+swap under a running rebuild); full suite green. **Not
verified:** against real multi-provider playlists - names that differ between providers ("BBC One" vs
"BBC1") deliberately do NOT match; matching is exact after case/trim only.

### Jellyfin E2E now covers a populated lineup and the stream chain

Phase 2 of `tools/jellyfin-smoke/run.sh` (local run validated end to end minus Jellyfin itself, which
needs Docker): a fake M3U provider (python3 http.server, zero dependencies) serves one channel whose
stream is real MPEG-TS bytes; the provider is seeded into the app's generated `settings.json` (the
schema the app itself writes - no guessed format), the app restarts, downloads and builds the database,
and the assertions follow: lineup populated with the right GuideName/GuideNumber/stream-URL shape,
`/stream/<id>` redirecting to the provider URL, and those bytes actually served (MPEG-TS sync bytes
verified). Jellyfin is then asked to refresh and must import the channel. The seeding step uses python3
(not jq) for the settings edit and runs the provider server itself, so CI needs nothing new. **Not
covered (deliberately):** Jellyfin's own playback/transcode of the bytes - that tests Jellyfin's ffmpeg,
not this app.

**Verified locally:** app started with empty config (phase 1 assertions), provider seeded, second start
showed `All streams: 1 / Active: 1`, `/lineup.json` carried Smoke Channel with a `/stream/` URL, the
redirect hit the fake provider and returned 0x47-filled TS packets.

### Also in this release

- Load-aware backup selection and the UDPxy backup fix (see the previous entry) ship in 3.0.3.
- The project website went live (see above), and Docker CI asserts the HEALTHCHECK reaches `healthy`.
- Xtream Codes account status is scoped in issue #1 - not in this release.

---

## 3.0.2 — published, then corrected; and the Jellyfin workflow's first real run

### Release and push
This is where the 3.0.2 work was first committed — it had sat uncommitted through the whole
prep pass, and that mattered. A release had already been published from the GUI against a
`v3.0.2` tag pointing at `bfc8f4e`, a commit whose `xteve.go` still said
`Version = "3.0.1.0301"`. The attached binaries were built from the working tree and were
correct; the tag's source archive, and the GHCR container built from that tag, were not.

- Committed the work as `c0dff80` (31 files, +1634/−4155) and force-moved `v3.0.2` onto it.
- `release.yml` and `jellyfin.yml` were **untracked**, so GitHub had neither — the release
  workflow could not have run for any tag. Both are live now.
- Re-tagged once more after the `/lineup.json` fix (`4d97768`) so the shipped binaries carry
  it. Once CI could publish, it replaced the manually-uploaded assets with builds from the
  tagged commit (`-trimpath -ldflags "-s -w ..."`, ~5.9 MB against the build script's ~10.5 MB
  unstripped).
- **Follow-up, resolved:** `tools/release/build-release.ps1` passed neither `-s -w` nor
  `-trimpath`, so it no longer produced artifacts comparable to CI's. Retired it (deleted) —
  `release.yml` is now the only way a release gets built, so there's no manual path left to
  drift out of sync with it.

### Bugs the first real CI runs found
1. **`/lineup.json` served `null` with no channels.** `getLineup` used `var lineup Lineup`,
   and a nil slice marshals to `null` — the HDHomeRun protocol defines the endpoint as a JSON
   array. Easiest to hit on a fresh install with no provider source, which is exactly what the
   Jellyfin container does. Fixed by initialising to `Lineup{}`, with
   `TestJellyfinEmptyLineupIsArray`; verified by temporarily reverting it, which fails with
   "= null, want []".
2. **`release.yml` could never have published anything.** Its zip step wrote into `dist/`
   without creating it, so all five build jobs exited 15 ("zip I/O error: No such file or
   directory"). Added `mkdir -p`.
3. **The publish step was not idempotent.** A re-pushed tag would have failed on "release
   already exists"; it now edits the notes and uploads with `--clobber`.
4. **`run.sh` was committed `100644`**, so CI could not invoke it at all (exit 126).

### First real run of the Jellyfin workflow
It had never been executed. It took four failures to go green, each a different cause.

The notable one: **`GET /LiveTv/TunerHosts` does not exist in Jellyfin 10.9 and answers
405**, which `curl -f` turns into a silent failure that looks exactly like "the tuner was not
persisted". The tuner had in fact been created — the POST returned our URL and an id. Two of
the four cycles were spent guessing at this before a diagnostic dump showed the 405. The
check now reads `/System/Configuration/livetv` and walks the document for any object whose
`Url` is ours.

Also fixed en route:
- **Retry the startup wizard.** A cold Jellyfin answers `/System/Info/Public` long before it
  is ready, so the first `/Startup/Configuration` POST 500s.
- **Call `GET /Startup/User` before `POST /Startup/User`.** The POST updates the *first* user,
  which does not exist yet on a new server; the GET is what runs `userManager.InitializeAsync()`
  and creates it. Jellyfin's own source marks that endpoint "TODO: Remove this method when
  startup wizard no longer requires an existing user."
- Dump `docker logs` and the offending response body on failure. Every one of the four
diagnoses came from that, not from reasoning about the API.

**Verified green:** `Jellyfin`, `CI` and `Docker` all pass on `97e1722`.

### Release artifacts re-verified once CI took over
`sha256sum -c` passes against the published checksums for all five zips; each contains exactly
one entry at the zip root (`xteve-reborn`, `xteve-reborn.exe` on Windows); and the CI
binaries carry both `3.0.2.0302` and `ReleaseTag=v3.0.2`. The release body is
`tools/release/notes-v3.0.2.md`, kept in sync by the workflow's `edit` path on re-runs.

**Still not verified:** the `HEALTHCHECK` reporting `healthy` has never been observed
directly. The Docker workflow builds the image and starts it to smoke-test the entrypoint,
which is stronger than nothing, but not the same as reading the health status.

---

## 3.0.2 — release checklist

State of the release as prepared for a `3.0.2` tag. Ticked = actually verified in this
working tree; unticked = needs a human action outside it.

**Code, docs and checks**
- [x] `Version` bumped to `3.0.2.0302` (build number moved with it)
- [x] README: new `#### 3.0.2` section, heading bumped to v3.0.2, Downloads names 3.0.2,
      Docker section documents the health check, Jellyfin note states what is/isn't tested
- [x] Reddit draft rewritten for accuracy against 3.0.1/3.0.2
- [x] `CLAUDE.md` added (build/test + the two generated-artifact rules); `README-DEV.md`
      stub replaced with pointers to it and to this file
- [x] `gofmt -l .` clean · `go vet ./...` · `go build ./...` · `go test ./...` all pass
- [x] `src/webUI.go` regenerated and byte-identical on re-run (CI's sync check will pass)
- [x] All 4 workflow YAMLs parse; `tools/jellyfin-smoke/run.sh` passes `bash -n`
- [x] No temp/scratch files left in the tree
- [x] `go test -race ./...` — verified in the post-release audit below (MinGW gcc); CI also runs it

**Verified by actually running it**
- [x] App boots and reports `3.0.2.0302` (`-info`, and `/discover.json` FirmwareVersion)
- [x] `/web/` serves the UI; every referenced script, stylesheet and image returns 200
- [x] Dark **and** light themes rendered and inspected in a real browser
- [x] Component probe in both themes: select chevron, three button styles, checkbox, toasts
- [x] Keyboard focus ring visible; `.cancel` no longer paints as a primary button
- [x] `showToast()` reuses the static `aria-live` container (no duplicate created)
- [x] Release artifact layout consumed correctly by the real updater code
- [x] Jellyfin contract tests pass

**Still open before tagging (not done here)**
- [x] Run `.github/workflows/jellyfin.yml` once for real — green on `97e1722` after four
      failures, one of which was a real bug in the app (see above). Adding a `pull_request`
      trigger is now the remaining step, once it's stayed green over a Jellyfin release or two
- [ ] `docker build .` and confirm the new `HEALTHCHECK` reports `healthy`
- [x] Commit — `c0dff80`, `907dca1`, `4d97768`, `88a9fb0`, `9ad9669`, `cadd469`, `97e1722`
- [x] Tag `v3.0.2` and push; the release workflow built and published the assets
- [ ] Optionally comment on the live subreddit threads: the posted text predates the
      light theme and accessibility work

**Known side effect outside the repo**
- Running the binary with `-info` resolved the config folder to the user's home
  (`~/.xteve-reborn`) rather than the `-config` path passed to it, and created a default
  config there. Nothing inside the repository was affected.

---

## 3.0.2 — web UI modernization

Scope: theming, accessibility, and control affordances in the web UI. Confined to
`html/css/*.css` and `html/*.html` (both hand-written) — no `ts/*.ts` changes, because
`tsc` isn't installed here and hand-editing the compiled `html/js/*_ts.js` would
desync it from the TypeScript sources.

### 6. Light theme (automatic, from the OS preference)

**What:** All colours in `html/css/base.css` were already custom properties, but the
palette was dark-only and several values were hardcoded. Tokenised the stragglers
(`--on-accent`, `--scrollbar-thumb`, `--code-text`, `--debug`, `--overlay`,
`--overlay-strong`, `--input-disabled-text`) and added a
`@media (prefers-color-scheme: light)` block that redefines the whole set, plus
`color-scheme` on `:root` so native chrome (scrollbars, form controls, autofill
background) follows the theme instead of staying dark.

**Why:** A self-hosted admin UI that's dark-only regardless of the OS setting feels
stuck in the past, and the design was already token-based, so this was mostly
plumbing rather than a redesign. The light accent is deliberately darkened from
`#22d3ee` to `#0e7490` — the dark theme's cyan fails contrast as text/button colour
on a light surface.

**Files:** `html/css/base.css`, `html/css/screen.css`, all five `html/*.html`.

**Verified:** Ran the app and loaded it in a browser at both `prefers-color-scheme:
dark` and `light`; screenshotted the setup wizard in each and confirmed the palette,
contrast and card/surface hierarchy hold. Confirmed the computed tokens switch
(`--bg` `#0a0d14` → `#f4f6fa`, `--accent` `#22d3ee` → `#0e7490`, `color-scheme`
`dark` → `light`) rather than assuming the media query matched.

**Not done:** there is no in-app light/dark toggle — that needs JS, and JS here means
recompiling TypeScript. The theme follows the OS only.

### 7. Accessibility pass

**What:**
- `lang="en"` on every page (none had it).
- `:focus-visible` rings — `base.css` set `outline: none` on buttons with **no**
  replacement, so keyboard users had no visible focus anywhere; plus a matching
  treatment for the sidebar nav items, which had none either.
- `<meta name="color-scheme" content="dark light">` and dark/light `theme-color`
  pairs, so the mobile browser chrome matches the theme.
- Dialog semantics: `#popup-custom` is now `role="dialog" aria-modal="true"`.
- A static `<div id="toast-container" aria-live="polite">` in `index.html` and
  `configuration.html`. `showToast()` appends to it, so toasts are announced;
  previously the container was created by script with no live-region semantics
  at all. The script already reused an existing container by id, so no JS change
  was needed.
- `role="status"` on the loading overlay (it has no text), `role="img"` +
  `aria-label` on the CSS-background logo elements (invisible to screen readers).
- `aria-label` on the login/create-account inputs — the `h5` above each is a visual
  heading, not an associated label — plus `autocomplete="username"` /
  `current-password` / `new-password` so password managers can fill them, and
  `autofocus` on the username field.

**Why:** The UI had zero ARIA and no visible keyboard focus, and the auth forms
were unfillable by password managers.

**Files:** all five `html/*.html`, `html/css/base.css`, `html/css/screen.css`.

**Verified:** Fetched the rendered pages from the running app and confirmed the
attributes are present in the server's output, not just the source (templates
run server-side). Confirmed the real `showToast()` reuses the static container
(no duplicate is created) and leaves `aria-live="polite"` intact. Visually
confirmed the focus ring on a focused button in both themes.

**Not verified:** screen-reader behaviour (no AT available here). The clickable
`<span class="stat-action">` elements in the dashboard stat bar are still mouse-only
— they need to become real `<button>`s, which is a markup + TS change.

### 8. Modern control affordances, and a pre-existing Cancel-button bug

**What:**
- **Selects had no dropdown arrow.** The global `* { -webkit-appearance: none }`
  removed the native indicator and nothing replaced it, so a `<select>` looked
  exactly like a readonly text field. Added a drawn chevron via a tokenised
  `--select-arrow` data-URI (a different stroke colour per theme) with matching
  padding.
- **Fixed `.cancel` buttons.** `.cancel` set `background-color: transparent`, but
  the base rule sets the accent gradient through the `background` shorthand — so
  the gradient's background-image survived and a Cancel button rendered as a
  second primary button with red text on it. Changed to the `background`
  shorthand, which resets background-image too.
- `prefers-reduced-motion` support: the spinner, toast slide-in and hover fades
  are decorative, so they're disabled when the OS asks for reduced motion.
- The logo is an opaque dark plate (the artwork isn't available light-mode-safe —
  `logo_w_600x200.png` is the same art with a light plate but *white* text, so it's
  unusable), which read as a stray dark rectangle on a light page. Rounded it into
  a deliberate brand chip (`border-radius` on the containers that the artwork fills
  exactly).

**Why:** These are the small things that make a UI feel dated, and two of them
(the missing select arrow and the broken Cancel button) were functional defects,
not taste.

**Files:** `html/css/base.css`, `html/css/screen.css`.

**Verified:** Injected a component probe into the running app's own page and read
back computed styles: `padding-right: 34px`, the chevron data-URI applied at
`right 12px / 12px 8px`, and `.cancel` resolving to `background-image: none` with
the danger border/text. Screenshotted the probe in both themes — select chevron,
primary/secondary/cancel buttons, checkbox and all three toast severities.

  This is worth calling out because the first attempt was wrong: the chevron was
  added in a separate `select` rule, and the existing `select { padding: 9px 10px }`
  shorthand (same specificity, later in the file) silently reset `padding-right`,
  putting the arrow on top of the text. Only the computed-style probe caught it.

**Not verified:** a full click-through of every screen in both themes. The wizard,
login and component surfaces were checked; the dashboard, mapping editor and
settings screens were not (they need a populated config/config wizard run).

### 9. Added `CLAUDE.md` (agent instructions)

**What:** New root `CLAUDE.md` covering the build/test commands, the two
generated-artifact rules (regenerate `src/webUI.go` after any `html/` change;
`html/js/*_ts.js` comes from `ts/`), the concurrency/untrusted-input conventions,
the release-asset naming contract, and a pointer to this file as the running log.

**Why:** There was no agent/contributor instruction file, so the non-obvious traps
(the bundle regeneration requirement, the TS→JS direction, the fact that this
changelog is the record) had to be rediscovered each time.

**Files:** `CLAUDE.md`.

### 10. Release prep for 3.0.2

**What:** Bumped `Version` in `xteve.go` from `3.0.1.0301` to `3.0.2.0302` (the last
segment is the build number parsed in `main`, so it needs to move together with the
version). Rewrote the README's release-facing parts: the "What's different from
upstream xTeVe" heading now says v3.0.2, a new `#### 3.0.2` section covers this batch,
the Downloads section names 3.0.2 and points at the CI release workflow, the Docker
section documents the health check and `XTEVE_REBORN_PORT`, and the Jellyfin
requirements note now states what is actually tested versus what hasn't been run.
Replaced the `README-DEV.md` stub with pointers to `CLAUDE.md` and this file.

**Why:** The README is the main user-facing document and the front page of a repo that
has just been posted to Reddit, so it shouldn't describe a release that no longer
matches the code.

**Files:** `xteve.go`, `README.md`, `README-DEV.md`, and the two test blocks in
`src/jellyfin_test.go` (decoupled from the version constant — they used to hardcode
`3.0.1.0301`, which would have quietly drifted).

**Verified:** `gofmt`/`vet`/`build`/`test` clean; ran the binary and confirmed
`/discover.json` reports `FirmwareVersion: 3.0.2` and the dashboard version string
follows from it. No `html/` change in this step, so no bundle regeneration was needed.

**Not verified:** the 3.0.2 tag/release itself — nothing is tagged or pushed from here.

---

## 3.0.2 — post-3.0.1 maintenance pass

Scope: four maintenance items plus one bug the new tests exposed.

### 1. Removed ~4,000 lines of dead legacy JavaScript (front-end cleanup)

**What:** Deleted ten files under `html/js/` that no page loads any more:
`authentication.js`, `base.js`, `classes_ts.js`, `configuaration.js`, `data.js`,
`files.js`, `log.js`, `mapping-editor.js`, `menu.js`, `users.js`. Regenerated
`src/webUI.go` to drop them from the embedded bundle.

**Why:** The UI was migrated to TypeScript (`ts/*.ts` → `html/js/*_ts.js`), and
every page now loads only the seven compiled `*_ts.js` files. The old
hand-written files were left behind. Because `src/html-build.go` walks the whole
`html/` folder and base64-embeds everything into `src/webUI.go`, those dead files
were being compiled into every binary — roughly 4,000 lines / ~120 KB of
unreachable JavaScript, plus a genuinely confusing "which of these two files is
live?" hazard for anyone touching the UI. `classes_ts.js` was a particularly easy
trap: it still defined `MainMenu`/`MainMenuItem`, which now live in
`menu_ts.ts`/`settings_ts.ts`.

**Files:** `html/js/*` (10 deletions), `src/webUI.go` (regenerated).

**Verified:**
- Every file confirmed unreferenced first (no `<script src>` in any page, and no
  references from `ts/`). The released UI works with only the `*_ts.js` set, so
  the loaded set is self-sufficient by construction.
- `go build ./...`, `go vet ./...`, `go test ./...` all pass; `gofmt -l .` clean.
- Bundle regeneration is idempotent — running `go run ./tools/verify-embedded-assets`
  twice produces a byte-identical `src/webUI.go`, so the CI sync check passes.
  Entry count drops 51 → 41.
- **Ran the actual app** and fetched it over HTTP: `/web/` returns 200, all seven
  referenced scripts return 200, a deleted file (`js/mapping-editor.js`) returns
  404 as it should, and CSS/logo/nav-icon assets still return 200.
- Not verified: a browser click-through of every UI screen (no browser tooling
  used here). The pages, scripts and assets all serve, and no behaviour changed,
  but the interactive flows weren't exercised.

### 2. Docker health check

**What:** Added a `HEALTHCHECK` to the `Dockerfile` probing the app's own
`/discover.json` tuner endpoint, plus a matching `healthcheck` in the
`docker-compose.yml` example. Added an `XTEVE_REBORN_PORT` env var (default
`34400`) that only the health check reads, so a changed app port can be
accommodated without editing the image.

**Why:** There was no health check, so Docker/Portainer/Unraid (and compose
`depends_on: condition: service_healthy`) could only tell "process started" from
"process dead" — not "running but wedged" (e.g. stuck behind a failed provider
refresh). The app already serves `/discover.json` on every interface, so the probe
needed no new endpoint. Uses busybox `wget` because Alpine's `curl` isn't
installed in the image.

**Files:** `Dockerfile`, `docker-compose.yml`.

**Verified:** `docker-compose.yml` parses as valid YAML; the `$$`-escaped
`${XTEVE_REBORN_PORT:-34400}` is left for the container's shell to expand rather
than interpolated by Compose. Confirmed the server binds `:port` on all
interfaces (`src/webserver.go`), so the loopback probe works under both host and
bridge networking.

**Not verified:** no `docker build`/`docker run` was possible in this environment,
so the health check has not actually reported `healthy` yet — worth a one-off
`docker build . && docker run` before the next release.

### 3. Release builds moved into CI

**What:** Added `.github/workflows/release.yml`. On a `v*` tag it builds all five
platform binaries (windows/amd64, linux/amd64, linux/arm64, darwin/amd64,
darwin/arm64), zips each with the binary at the zip root, generates the
`xteve-reborn_<version>_checksums.txt` file, and creates the GitHub release
(auto-generated notes; `-` in the version ⇒ prerelease so it can't take the
`latest` pointer).

**Why:** Cutting a release meant running `tools/release/build-release.ps1` by hand
on Windows, so official binaries could only be produced from one machine and one
OS, and the release had to be assembled manually afterwards.

**Files:** `.github/workflows/release.yml` (new).

**Verified:** YAML parses. The load-bearing part — the artifact layout the in-app
updater requires — was reproduced locally and checked with the *real* updater code:
built `xteve-reborn_3.0.1_linux_amd64.zip` with the workflow's exact flags, then
confirmed `parseChecksum` accepts the generated checksums file, that the zip hashes
to the listed value, and that `extractFile` extracts the `xteve-reborn` entry from
it (13,279,392 bytes). That check caught a real bug in the workflow as first
written: `sha256sum ./*.zip` writes `./`-prefixed names, and `parseChecksum`
compares against `filepath.Base(url)`, so **every release would have refused to
self-update**. Fixed to a bare `*.zip` glob.

**Not verified:** the workflow has not run on GitHub Actions yet (no tag pushed).

### 4. Jellyfin coverage

**What:** Two things, split by what each can actually prove:

- `src/jellyfin_test.go` — deterministic contract tests, no Docker: the fields
  Jellyfin reads from `/discover.json` (including that `LineupURL` points back at
  the host the client reached us on), the `device.xml` UPnP discovery fields
  Jellyfin matches on, `/lineup_status.json` (and that `ScanPossible` stays 0 so
  clients don't hang waiting on a scan), the `{GuideNumber, GuideName, URL}` shape
  of lineup entries, and the generated XMLTV guide — root element, channel
  `id`/`display-name`, and that programmes are attached to the *lineup* channel id
  with start/stop/title carried through.
- `tools/jellyfin-smoke/run.sh` + `.github/workflows/jellyfin.yml` — a real
  Jellyfin container, its startup wizard completed over its own HTTP API, asked to
  add the app as an `hdhomerun` tuner host and then confirmed to have kept it.

**Why:** The README says Jellyfin "should just work, not yet verified end-to-end",
because it's served by the same HDHomeRun emulation as Plex/Emby. That's exactly
the kind of claim that rots silently — a field Jellyfin needs disappears, and you
find out from a user's issue report. The guide is the sharpest edge: a programme
attached to the wrong channel id isn't an error, it just shows as "no guide data".

**Files:** `src/jellyfin_test.go` (new), `tools/jellyfin-smoke/run.sh` (new),
`.github/workflows/jellyfin.yml` (new).

**Verified:** The three Go tests pass (`go test ./src/ -run 'TestJellyfin|TestXMLTVGuide'`),
and run in the existing CI. `run.sh` passes `bash -n`; the workflow parses as YAML.

**Update — the workflow has now actually run, and passes.** See
"First real run of the Jellyfin workflow" below: it failed four times before going
green, three of those for reasons in the workflow itself and one of them a real bug
in the app. What follows is what was still unknown when it was written.

**Known limits — read before trusting the workflow:**
- It has one green run on `main` (`97e1722`). It's still deliberately *not* wired to
  `pull_request`, and should be proven green across a Jellyfin release or two before
  it gates merges.
- `JF_IMAGE` is pinned to `jellyfin/jellyfin:10.9.11`. **Verified to exist** on Docker Hub
  via its tags API (multi-arch: amd64, arm/v7, arm64; still being pulled), so the pin
  itself is sound and `docker pull` won't fail on a missing tag. It is, however, a
  September 2024 release, so moving to a current Jellyfin is a deliberate follow-up —
  and doing so would also re-check the API shapes below.
- The exact Jellyfin API paths/shapes used (`/Startup/*`,
  `/Users/AuthenticateByName`, `POST /LiveTv/TunerHosts`) are best-effort from the
  published API. `GET /LiveTv/TunerHosts` does **not** exist in 10.9 (405); the check
  reads `/System/Configuration/livetv` instead.
- The workflow covers discovery + tuner registration, **not** a populated lineup or
  a stream fetch. Doing that needs a seeded provider source (an M3U entry in
  `settings.json` plus an active mapped channel), so the lineup and guide shapes are
  covered by the Go tests instead.
  Extending the workflow to assert channels/streams once it's green is the obvious
  follow-up.

### 5. Fixed a file-descriptor leak in `compressGZIP` (found by the new tests)

**What:** `src/compression.go`'s `compressGZIP` created the output `.gz` file and
never closed it — and because it used `f, err := os.Create(...)` inside the
function, it also shadowed the named return error, so a failure to create the file
was silently swallowed. It now closes the gzip writer and the file, reports the
first error, and returns early when the path is empty (compression off).

**Why:** This leaked a file descriptor on **every** guide rebuild, and on Windows
left the `.gz` file locked so it couldn't be replaced or deleted. It was rare when
the guide was only rebuilt at the daily scheduled refresh, but 3.0.1 rebuilds the
guide whenever a source changes (checked every 60 minutes), so a long-running
instance accumulated handles steadily.

**Files:** `src/compression.go`.

**Verified:** `TestXMLTVGuideContract` calls the real `createXMLTVFile` path. Before
the fix, the test's `t.TempDir()` cleanup failed on Windows with "The process
cannot access the file because it is being used by another process"; after the fix
it passes cleanly and the guide content assertions hold. `go test ./...`,
`go vet`, `gofmt` clean.

**Verified after the fact:** `go test -race ./...` passes on this working tree (run with
MinGW gcc on `PATH`/`CC` for cgo) — see the post-release audit entry below.

---

## Verification summary for this pass

| Check | Result |
| --- | --- |
| `gofmt -l .` | clean |
| `go vet ./...` | pass |
| `go build ./...` | pass |
| `go test ./...` | pass (incl. 3 new Jellyfin tests) |
| `go test -race ./...` | not run here (no gcc); runs in CI — verified locally in a later pass (below) |
| embedded bundle idempotent + in sync | yes (51 → 41 entries) |
| app serves `/web/` + all referenced assets | yes, verified over HTTP |
| release artifact consumable by updater | yes, verified against real updater code |
| `docker build` / healthcheck actually reported healthy | not run here |
| Jellyfin container workflow executed | not run here |

---

## Post-release audit (main @ `af0165e`)

Went through everything committed since 3.0.1 — the 3.0.2 work, the release-workflow and
`/lineup.json` fixes, and the five Jellyfin-workflow debugging commits — to confirm the repo
is actually in the state the release notes and changelog claim before opening it up to real
users.

- `git log`, `gh run list`: `CI`, `Docker` and `Jellyfin` all green on the tip of `main`.
  `Jellyfin` last ran (and passed) on `97e1722`; the two commits after it are docs-only, so it
  correctly didn't re-trigger (path-filtered).
- `gh release view v3.0.2`: all 5 zips + `xteve-reborn_3.0.2_checksums.txt` present, tag now
  correctly points at `4d97768` (post-fix), matching the earlier note that a stale build had
  briefly been published against `bfc8f4e`.
- `gofmt -l .`: clean. `go vet ./...`: clean.
- `CGO_ENABLED=1 go test -race ./...` (MinGW gcc on `PATH` + `CC`): **passes**, all packages —
  closes the one item CI-only had left unverified locally.
- Retired `tools/release/build-release.ps1` (see the follow-up note above): superseded by
  `release.yml`, and its continued presence was the exact kind of "two build paths that can
  drift apart" risk that caused the `bfc8f4e` mismatch in the first place.
- **Still not independently verified:** the Docker `HEALTHCHECK` reporting `healthy` (no local
  Docker daemon available in this environment), and GHCR's `v3.0.2` tag content (no
  `read:packages` scope on the available `gh` token). Both are lower-risk than they sound:
  the `Docker` workflow does start the built image and probe HTTP endpoints every push, and
  the image is built by the same CI job that produces the (verified) zip assets from the same
  commit.

## Follow-ups this left open

**Infrastructure**
- Run `.github/workflows/jellyfin.yml` once for real; fix the pinned tag and any
  API-shape drift, then add a `pull_request` trigger.
- Extend the Jellyfin workflow to seed a provider source and assert a populated
  lineup and a stream fetch.
- `docker build` once to confirm the health check reports `healthy`.

**Web UI**
- Give the mapping/search tables a virtualised or fragment-based renderer — they
  currently `appendChild` one row at a time, so a 10k-channel playlist builds the
  whole DOM on every menu open.
- Replace the per-action WebSocket with one persistent multiplexed connection. It
  would retire the shared-lock class of bug entirely and let the server push state
  instead of the client polling `updateLog` on a timer.
- Turn the clickable `<span class="stat-action">` elements into real `<button>`s so
  they're keyboard-operable.
- Convert the three remaining `confirm()` dialogs to the in-app popup.
- Add an in-app theme toggle (needs a TS change, so it needs `tsc`).
- A proper light-mode logo asset, so the dark brand plate isn't being worked around
  with CSS rounding.
- Deep-linkable menu state, so refresh/Back doesn't lose your place.
