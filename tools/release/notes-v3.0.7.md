## xteve-reborn 3.0.7

Xtream Codes login, backups that work without XMLTV, and two long-requested guide and numbering options.
A drop-in upgrade from 3.0.x: same config folder, same endpoints, no migration.

### Xtream Codes login as a playlist source

Some providers block playlist downloads and only allow access through the Xtream Codes API. You can now
use the Xtream login as the playlist source. In **Playlist → New → M3U File**, enter:

```
http://server:port/player_api.php?username=USER&password=PASS
```

xteve-reborn logs in through the Xtream API, reads the live categories and channels, and builds the
playlist from them. Filters, mapping, backups and the hourly change check work as they do for any other
playlist. Each channel keeps its Xtream ID, so channels keep their numbers and mappings across refreshes.
Streams are MPEG-TS; add `&output=m3u8` to the address for HLS.

For the guide, add an XMLTV source with the same login:

```
http://server:port/xmltv.php?username=USER&password=PASS
```

Error messages never show your password.

### Backups without XMLTV, and SD/HD/FHD versions as backups

- **Without XMLTV** (guide source "PMS"), channels with the same name now back each other up
  automatically. "CNN", "CNN HD" and "CNN [FHD]" count as the same channel; "CNN 2" does not. Up to three
  backups per channel, other providers first.
- **With XMLTV**, **Fill backups** on the dashboard now also uses the same provider's SD/HD/FHD versions
  of a channel, after other providers' streams. Channels that are not mapped to the guide can now be used
  as backups too.
- A backup on the same provider account is used only when the main stream is down. While the main stream
  works, viewers share it instead of opening a second connection on your account.

### Fixed: configured backups were often not used

In most setups the backups set on a channel never reached the stream: the stream address was stored
before its backups were attached, and later changes to backups were ignored. Backups now apply, and
changes to them take effect at the next guide build.

### Guide time offset

Each XMLTV source has a new **Time offset** setting (−12 to +12 hours, in half hours) for guides whose
times are wrong by a fixed amount. Changing it rebuilds the guide.

### Starting channel number per filter

Each filter has a new **Starting channel number**. New channels that come in through that filter are
numbered from there, so you can keep, for example, sports from 500 and news from 1000. Channels that
already have a number keep it.

### Verification

New tests cover each feature, and the full test suite passes with the race detector. Each feature was
also run end to end in a local test setup, including the Xtream login against a simulated provider
whose playlist download is blocked. The Xtream login has not yet been tested against a real provider.
If it fails with yours, please report the error from the log in
[issue #4](https://github.com/theantipopau/xteve-reborn/issues/4).
