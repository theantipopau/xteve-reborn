package src

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// autoBackupTestChannel builds one XEPG channel database entry the way the
// rest of the app stores it: a nested map keyed by the channel's database ID.
func autoBackupTestChannel(id, source, name, url, backup1 string) (string, map[string]interface{}) {

	var channel, _ = json.Marshal(map[string]interface{}{
		"_file.m3u.id":       source,
		"_file.m3u.name":     source,
		"x-name":             name,
		"x-channelID":        id,
		"url":                url,
		"x-active":           true,
		"x-backup-channel-1": backup1,
	})

	var raw map[string]interface{}
	json.Unmarshal(channel, &raw)

	return id, raw

}

func setupAutoBackupTest(t *testing.T, channels map[string]interface{}) {

	t.Helper()

	xepgLock.Lock()
	Data.XEPG.Channels = channels
	xepgLock.Unlock()

	System.File.XEPG = t.TempDir() + "/xepg.json"

	t.Cleanup(func() {
		xepgLock.Lock()
		Data.XEPG.Channels = make(map[string]interface{})
		xepgLock.Unlock()
	})

}

// The core case: the same channel carried by two providers fills the empty
// backup slot on both with the other provider's URL - and touches nothing
// else. Both channels must end up with each other as their backup.
func TestAutoFillBackupsFillsBothDirections(t *testing.T) {

	idA, chA := autoBackupTestChannel("1000", "M1", "Sky News", "http://p1/sky-news", "")
	idB, chB := autoBackupTestChannel("2000", "M2", "sky news ", "http://p2/skynews", "")

	setupAutoBackupTest(t, map[string]interface{}{idA: chA, idB: chB})

	message, err := autoFillBackups(RequestStruct{Cmd: "autoFillBackups"})
	if err != nil {
		t.Fatal(err)
	}
	t.Log(message)

	if chA["x-backup-channel-1"] != "http://p2/skynews" {
		t.Errorf("provider-1 channel backup = %v, want http://p2/skynews", chA["x-backup-channel-1"])
	}

	if chB["x-backup-channel-1"] != "http://p1/sky-news" {
		t.Errorf("provider-2 channel backup = %v, want [http://p1/sky-news]", chB["x-backup-channel-1"])
	}

}

// An existing backup must never be clobbered, and a slot the operator set is
// kept out of the duplicates when filling remaining empty slots.
func TestAutoFillBackupsPreservesExistingBackups(t *testing.T) {

	idA, chA := autoBackupTestChannel("1000", "M1", "CNN", "http://p1/cnn", "http://custom/backup")
	idB, chB := autoBackupTestChannel("2000", "M2", "CNN", "http://p2/cnn", "")

	setupAutoBackupTest(t, map[string]interface{}{idA: chA, idB: chB})

	if _, err := autoFillBackups(RequestStruct{Cmd: "autoFillBackups"}); err != nil {
		t.Fatal(err)
	}

	if chA["x-backup-channel-1"] != "http://custom/backup" {
		t.Errorf("existing backup clobbered: %v", chA["x-backup-channel-1"])
	}
	if chB["x-backup-channel-1"] != "http://p1/cnn" {
		t.Errorf("provider-2 backup = %v, want the provider-1 URL", chB["x-backup-channel-1"])
	}

}

// One provider's SD/HD variants back each other up (issue #5): a provider
// often lists the same channel several times. Failover uses such a backup only
// when the primary is down (TestResolveReachableStreamURLKeepsSameAccountVariantForFailover).
func TestAutoFillBackupsUsesSameProviderVariants(t *testing.T) {

	idA, chA := autoBackupTestChannel("1000", "M1", "Discovery", "http://p1/discovery", "")
	idB, chB := autoBackupTestChannel("2000", "M1", "Discovery HD", "http://p1/discovery-hd", "")

	setupAutoBackupTest(t, map[string]interface{}{idA: chA, idB: chB})

	if _, err := autoFillBackups(RequestStruct{Cmd: "autoFillBackups"}); err != nil {
		t.Fatal(err)
	}

	if chA["x-backup-channel-1"] != "http://p1/discovery-hd" || chB["x-backup-channel-1"] != "http://p1/discovery" {
		t.Errorf("variants not used as each other's backup: %v / %v", chA["x-backup-channel-1"], chB["x-backup-channel-1"])
	}

}

// Another provider's stream fills before the same provider's variant, and a
// channel in the lineup before one that is not.
func TestAutoFillBackupsPrefersOtherProviders(t *testing.T) {

	idA, chA := autoBackupTestChannel("1000", "M1", "CNN", "http://p1/cnn", "")
	idV, chV := autoBackupTestChannel("1001", "M1", "CNN FHD", "http://p1/cnn-fhd", "")
	idI, chI := autoBackupTestChannel("1002", "M3", "CNN", "http://p3/cnn", "")
	chI["x-active"] = false
	idO, chO := autoBackupTestChannel("2000", "M2", "CNN (Backup)", "http://p2/cnn", "")

	setupAutoBackupTest(t, map[string]interface{}{idA: chA, idV: chV, idI: chI, idO: chO})

	if _, err := autoFillBackups(RequestStruct{Cmd: "autoFillBackups"}); err != nil {
		t.Fatal(err)
	}

	var got = []interface{}{chA["x-backup-channel-1"], chA["x-backup-channel-2"], chA["x-backup-channel-3"]}
	var want = []interface{}{"http://p2/cnn", "http://p3/cnn", "http://p1/cnn-fhd"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("backup order = %v, want %v", got, want)
		}
	}

}

// Overwrite rebuilds all slots from scratch instead of keeping existing ones.
func TestAutoFillBackupsOverwriteReplacesExisting(t *testing.T) {

	idA, chA := autoBackupTestChannel("1000", "M1", "BBC One", "http://p1/bbcone", "http://custom/stale")
	idB, chB := autoBackupTestChannel("2000", "M2", "BBC One", "http://p2/bbcone", "")

	setupAutoBackupTest(t, map[string]interface{}{idA: chA, idB: chB})

	if _, err := autoFillBackups(RequestStruct{Cmd: "autoFillBackups", Options: []string{"overwrite"}}); err != nil {
		t.Fatal(err)
	}

	if chA["x-backup-channel-1"] != "http://p2/bbcone" {
		t.Errorf("overwrite kept the stale custom backup: %v", chA["x-backup-channel-1"])
	}

}

// A channel not in the lineup (not mapped to a guide) can be another
// channel's backup but never gets backups itself (issue #5). Channels with no
// URL or no name are ignored.
func TestAutoFillBackupsInactiveChannelsServeAsBackupsOnly(t *testing.T) {

	idA, chA := autoBackupTestChannel("1000", "M1", "HBO", "http://p1/hbo", "")
	idB, chB := autoBackupTestChannel("2000", "M2", "HBO", "http://p2/hbo", "")
	chB["x-active"] = false

	_, chNoURL := autoBackupTestChannel("3000", "M2", "HBO", "", "")
	chNoURL["x-active"] = true

	idC, chC := autoBackupTestChannel("4000", "M1", "   ", "http://p1/blank-name", "")

	setupAutoBackupTest(t, map[string]interface{}{idA: chA, idB: chB, "3000": chNoURL, idC: chC})

	if _, err := autoFillBackups(RequestStruct{Cmd: "autoFillBackups"}); err != nil {
		t.Fatal(err)
	}

	if chA["x-backup-channel-1"] != "http://p2/hbo" {
		t.Errorf("the inactive channel's stream was not used as a backup: %v", chA["x-backup-channel-1"])
	}
	if chB["x-backup-channel-1"] != "" {
		t.Errorf("an inactive channel got a backup: %v", chB["x-backup-channel-1"])
	}
	if chA["x-backup-channel-2"] != "" {
		t.Errorf("a channel without a URL or name was used: %v", chA["x-backup-channel-2"])
	}

}

// Persisted result: with a XEPG rebuild already in flight, the save still
// happens (to the file, parseable) and the in-memory database the app serves
// from carries the filled backups - the queued rebuild then applies on top.
// Content correctness of the write-back is covered by the assertions in the
// tests above; this one pins the save-and-swap behavior under concurrency.
func TestAutoFillBackupsPersistsWhileRebuildRunning(t *testing.T) {

	idA, chA := autoBackupTestChannel("1000", "M1", "Comedy Central", "http://p1/cc", "")
	idB, chB := autoBackupTestChannel("2000", "M2", "Comedy Central", "http://p2/cc", "")

	setupAutoBackupTest(t, map[string]interface{}{idA: chA, idB: chB})

	// Simulate a rebuild in progress so the save-and-swap path runs instead
	// of the immediate rebuild (which would legitimately drop these fake
	// channels - they have no real provider behind them).
	if tryStartScan() == false {
		t.Fatal("could not start the fake scan")
	}

	message, err := autoFillBackups(RequestStruct{Cmd: "autoFillBackups"})
	if err != nil {
		t.Fatal(err)
	}
	t.Log(message)

	xepgLock.Lock()
	var storedRaw, _ = Data.XEPG.Channels[idA].(map[string]interface{})
	xepgLock.Unlock()

	if storedRaw == nil {
		t.Fatalf("in-memory channel %q missing after auto-fill", idA)
	}

	if stored, _ := storedRaw["x-backup-channel-1"].(string); stored != "http://p2/cc" {
		t.Errorf("in-memory channel backup = %v, want http://p2/cc", storedRaw["x-backup-channel-1"])
	}

	var saved, err2 = loadJSONFileToMap(System.File.XEPG)
	if err2 != nil {
		t.Fatalf("XEPG file did not parse after auto-fill: %v", err2)
	}

	var savedRaw, _ = saved[idA].(map[string]interface{})
	if savedRaw == nil || savedRaw["x-backup-channel-1"] != "http://p2/cc" {
		t.Errorf("saved channel backup = %v, want http://p2/cc", savedRaw)
	}

}

// normaliseChannelName is what pairs channels across providers: it must ignore
// formatting, but never merge channels that differ by a number or a word.
func TestNormaliseChannelName(t *testing.T) {

	var cases = []struct {
		in   string
		want string
	}{
		{"Sky News", "skynews"},
		{"  sky   news  ", "skynews"},
		{"Sky-News", "skynews"},
		{"sky_news", "skynews"},
		{"Sky News HD", "skynews"},
		{"Sky News FHD", "skynews"},
		{"Sky News (Backup)", "skynews"},
		{"Sky News [4K]", "skynews"},
		{"Sky News HEVC", "skynews"},
		{"BBC One", "bbcone"},
		{"BBC Two", "bbctwo"},
		{"BBC One +1", "bbcone1"},
		{"HD", "hd"},
		{"4K", "4k"},
		{"(Backup)", ""},
		{"   ", ""},
		{"", ""},
	}

	for _, c := range cases {
		if got := normaliseChannelName(c.in); got != c.want {
			t.Errorf("normaliseChannelName(%q) = %q, want %q", c.in, got, c.want)
		}
	}

}

// Provider spelling differences must not stop a match: same channel, one
// provider writes an HD suffix, the other a bracketed copy marker.
func TestAutoFillBackupsMatchesNamesAcrossFormatting(t *testing.T) {

	idA, chA := autoBackupTestChannel("1000", "M1", "Sky News HD", "http://p1/sky-news", "")
	idB, chB := autoBackupTestChannel("2000", "M2", "sky-news (Backup)", "http://p2/skynews", "")

	setupAutoBackupTest(t, map[string]interface{}{idA: chA, idB: chB})

	message, err := autoFillBackups(RequestStruct{Cmd: "autoFillBackups"})
	if err != nil {
		t.Fatal(err)
	}
	t.Log(message)

	if chA["x-backup-channel-1"] != "http://p2/skynews" {
		t.Errorf("provider-1 backup = %v, want http://p2/skynews", chA["x-backup-channel-1"])
	}

	if chB["x-backup-channel-1"] != "http://p1/sky-news" {
		t.Errorf("provider-2 backup = %v, want http://p1/sky-news", chB["x-backup-channel-1"])
	}

}

// A time-shifted or differently numbered channel is a different channel and
// must never be picked as a backup for its neighbour.
func TestAutoFillBackupsKeepsDifferentChannelsApart(t *testing.T) {

	idA, chA := autoBackupTestChannel("1000", "M1", "BBC One", "http://p1/bbcone", "")
	idB, chB := autoBackupTestChannel("2000", "M2", "BBC Two", "http://p2/bbctwo", "")
	idC, chC := autoBackupTestChannel("3000", "M2", "BBC One +1", "http://p2/bbcone-plus1", "")

	setupAutoBackupTest(t, map[string]interface{}{idA: chA, idB: chB, idC: chC})

	if _, err := autoFillBackups(RequestStruct{Cmd: "autoFillBackups"}); err != nil {
		t.Fatal(err)
	}

	if chA["x-backup-channel-1"] != "" {
		t.Errorf("BBC One was backed up by a different channel: %v", chA["x-backup-channel-1"])
	}

}

// A dry run reports what would be filled and touches nothing: no write-back
// into the database, no save.
func TestAutoFillBackupsDryRunChangesNothing(t *testing.T) {

	idA, chA := autoBackupTestChannel("1000", "M1", "Nat Geo HD", "http://p1/natgeo", "")
	idB, chB := autoBackupTestChannel("2000", "M2", "Nat Geo", "http://p2/natgeo", "")

	setupAutoBackupTest(t, map[string]interface{}{idA: chA, idB: chB})

	message, err := autoFillBackups(RequestStruct{Cmd: "autoFillBackups", Options: []string{"dryrun"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Log(message)

	if chA["x-backup-channel-1"] != "" || chB["x-backup-channel-1"] != "" {
		t.Errorf("dry run wrote backups: %v / %v", chA["x-backup-channel-1"], chB["x-backup-channel-1"])
	}

	if message == "" || strings.Contains(message, "Dry run") == false {
		t.Errorf("dry run message = %q, want a preview summary", message)
	}

	if _, statErr := os.Stat(System.File.XEPG); statErr == nil {
		t.Error("dry run saved the XEPG database, it must not write anything")
	}

}

// A guide rebuild stores channels as structs, a loaded xepg.json as maps -
// auto-fill has to cope with both. Regression: with struct entries the
// write-back found no map, skipped every channel, and reported that nothing
// was there to fill.
func TestAutoFillBackupsWorksWithStructChannelEntries(t *testing.T) {

	var idA, idB = "x-ID.0", "x-ID.1"

	var channelA = XEPGChannelStruct{FileM3UID: "M1", Name: "Arte", XName: "Arte", URL: "http://p1/arte", XActive: true, XEPG: idA, XChannelID: "1000"}
	var channelB = XEPGChannelStruct{FileM3UID: "M2", Name: "Arte HD", XName: "Arte HD", URL: "http://p2/arte", XActive: true, XEPG: idB, XChannelID: "2000"}

	setupAutoBackupTest(t, map[string]interface{}{idA: channelA, idB: channelB})

	message, err := autoFillBackups(RequestStruct{Cmd: "autoFillBackups"})
	if err != nil {
		t.Fatal(err)
	}
	t.Log(message)

	// Whatever the rebuild that follows does to the in-memory database, the
	// filled backups must be in the saved xepg.json.
	var saved, err2 = loadJSONFileToMap(System.File.XEPG)
	if err2 != nil {
		t.Fatalf("XEPG file did not parse after auto-fill: %v", err2)
	}

	var stored, _ = saved[idA].(map[string]interface{})

	if stored == nil {
		t.Fatalf("struct channel entry was not filled and saved: %v", saved[idA])
	}

	if stored["x-backup-channel-1"] != "http://p2/arte" {
		t.Errorf("backup = %v, want http://p2/arte (the other provider's URL)", stored["x-backup-channel-1"])
	}

	if message == "" || strings.Contains(message, "filled on") == false {
		t.Errorf("message = %q, want a filled summary", message)
	}

}

// The dry run follows the same overwrite semantics, still without saving.
func TestAutoFillBackupsDryRunWithOverwriteChangesNothing(t *testing.T) {

	idA, chA := autoBackupTestChannel("1000", "M1", "Discovery", "http://p1/discovery", "http://custom/keep")
	idB, chB := autoBackupTestChannel("2000", "M2", "Discovery", "http://p2/discovery", "")

	setupAutoBackupTest(t, map[string]interface{}{idA: chA, idB: chB})

	if _, err := autoFillBackups(RequestStruct{Cmd: "autoFillBackups", Options: []string{"overwrite", "dryrun"}}); err != nil {
		t.Fatal(err)
	}

	if chA["x-backup-channel-1"] != "http://custom/keep" {
		t.Errorf("dry run overwrote a custom backup: %v", chA["x-backup-channel-1"])
	}

	if chB["x-backup-channel-1"] != "" {
		t.Errorf("dry run wrote a backup: %v", chB["x-backup-channel-1"])
	}

}

// In PMS mode there is no channel database: channels with the same name are
// each other's backups, other providers first, at most three.
func TestNameMatchedBackups(t *testing.T) {

	var channels = []M3UChannelStructXEPG{
		{FileM3UID: "M1", Name: "ESPN", URL: "http://p1/espn"},
		{FileM3UID: "M1", Name: "ESPN FHD", URL: "http://p1/espn-fhd"},
		{FileM3UID: "M2", Name: "ESPN [HD]", URL: "http://p2/espn"},
		{FileM3UID: "M2", Name: "ESPN 2", URL: "http://p2/espn2"},
		{FileM3UID: "M3", Name: "ESPN", URL: "http://p3/espn"},
		{FileM3UID: "M4", Name: "ESPN", URL: "http://p4/espn"},
	}

	var backups = nameMatchedBackups(channels)

	var want = []string{"http://p2/espn", "http://p3/espn", "http://p4/espn"}
	if strings.Join(backups[0], " ") != strings.Join(want, " ") {
		t.Errorf("ESPN backups = %v, want %v (other providers first, three at most)", backups[0], want)
	}
	if len(backups[3]) != 0 {
		t.Errorf("ESPN 2 is a different channel, got backups %v", backups[3])
	}
}
