package src

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"time"
)

// Entwicklerinfos anzeigen
func showDevInfo() {

	if System.Dev == true {

		fmt.Print("\033[31m")
		fmt.Println("* * * * * D E V   M O D E * * * * *")
		fmt.Println("Version: ", System.Version)
		fmt.Println("Build:   ", System.Build)
		fmt.Println("* * * * * * * * * * * * * * * * * *")
		fmt.Print("\033[0m")
		fmt.Println()

	}

	return
}

// Alle Systemordner erstellen
func createSystemFolders() (err error) {

	e := reflect.ValueOf(&System.Folder).Elem()

	for i := 0; i < e.NumField(); i++ {

		var folder = e.Field(i).Interface().(string)

		err = checkFolder(folder)

		if err != nil {
			return
		}

	}

	return
}

// Alle Systemdateien erstellen
func createSystemFiles() (err error) {

	var debug string
	for _, file := range SystemFiles {

		var filename = getPlatformFile(System.Folder.Config + file)

		err = checkFile(filename)
		if err != nil {
			// Datei existiert nicht, wird jetzt erstellt
			err = saveMapToJSONFile(filename, make(map[string]interface{}))
			if err != nil {
				return
			}

			debug = fmt.Sprintf("Create File:%s", filename)
			showDebug(debug, 1)

		}

		switch file {

		case "authentication.json":
			System.File.Authentication = filename
		case "pms.json":
			System.File.PMS = filename
		case "settings.json":
			System.File.Settings = filename
		case "xepg.json":
			System.File.XEPG = filename
		case "urls.json":
			System.File.URLS = filename

		}

	}

	return
}

// Einstellungen laden und default Werte setzen (xTeVe)
func loadSettings() (settings SettingsStruct, err error) {

	settingsMap, err := loadJSONFileToMap(System.File.Settings)
	if err != nil {
		return
	}

	// Deafult Werte setzten
	var defaults = make(map[string]interface{})
	var dataMap = make(map[string]interface{})

	dataMap["xmltv"] = make(map[string]interface{})
	dataMap["m3u"] = make(map[string]interface{})
	dataMap["hdhr"] = make(map[string]interface{})

	defaults["api"] = false
	defaults["authentication.api"] = false
	defaults["authentication.m3u"] = false
	defaults["authentication.pms"] = false
	defaults["authentication.web"] = false
	defaults["authentication.xml"] = false
	defaults["backup.keep"] = 10
	defaults["backup.path"] = System.Folder.Backup
	defaults["buffer"] = "-"
	defaults["buffer.size.kb"] = 1024
	defaults["buffer.timeout"] = 500
	defaults["cache.images"] = false
	defaults["epgSource"] = "PMS"
	defaults["ffmpeg.options"] = System.FFmpeg.DefaultOptions
	defaults["vlc.options"] = System.VLC.DefaultOptions
	defaults["files"] = dataMap
	defaults["files.update"] = true
	// Minutes between checks of each M3U/XMLTV source for changes (0 = off).
	// A check that finds nothing new is one conditional request per source.
	defaults["source.check.interval"] = 60
	defaults["filter"] = make(map[string]interface{})
	defaults["git.branch"] = System.Branch
	defaults["language"] = "en"
	defaults["log.entries.ram"] = 500
	defaults["mapping.first.channel"] = 1000
	// Advisory channel thresholds. They decide when every unfiltered stream is
	// activated at once and when the Plex / unfiltered warnings fire, so they
	// are settings rather than constants: Plex really does choke somewhere
	// around 480, while Jellyfin and Emby handle far bigger lineups. 0 keeps
	// the historical 480.
	defaults["plex.channel.limit"] = 480
	defaults["unfiltered.channel.limit"] = 480
	defaults["xepg.replace.missing.images"] = true
	defaults["m3u8.adaptive.bandwidth.mbps"] = 10
	defaults["port"] = "34400"
	defaults["ssdp"] = true
	defaults["tuner"] = 1
	defaults["update"] = []string{"0000"}
	defaults["user.agent"] = System.Name
	defaults["uuid"] = createUUID()
	defaults["udpxy"] = ""
	defaults["version"] = System.DBVersion
	// Off by default: checking for updates is safe and happens regardless,
	// but installing one replaces the running binary and restarts the
	// process, which shouldn't happen silently unless the admin opts in.
	defaults["xteveAutoUpdate"] = false
	defaults["temp.path"] = System.Folder.Temp

	// Default Werte setzen
	for key, value := range defaults {
		if _, ok := settingsMap[key]; !ok {
			settingsMap[key] = value
		}
	}

	err = json.Unmarshal([]byte(mapToJSON(settingsMap)), &settings)
	if err != nil {
		return
	}

	// Einstellungen von den Flags übernehmen
	if len(System.Flag.Port) > 0 {
		settings.Port = System.Flag.Port
	}

	if len(System.Flag.Branch) > 0 {
		settings.Branch = System.Flag.Branch
		showInfo(fmt.Sprintf("Git Branch:Switching Git Branch to -> %s", settings.Branch))
	}

	if len(settings.FFmpegPath) == 0 {
		settings.FFmpegPath = searchFileInOS("ffmpeg")
	}

	if len(settings.VLCPath) == 0 {
		settings.VLCPath = searchFileInOS("cvlc")
	}

	settings.Version = System.DBVersion

	err = saveSettings(settings)

	// Warung wenn FFmpeg nicht gefunden wurde
	if len(Settings.FFmpegPath) == 0 && Settings.Buffer == "ffmpeg" {
		showWarning(2020)
	}

	if len(Settings.VLCPath) == 0 && Settings.Buffer == "vlc" {
		showWarning(2021)
	}

	return
}

// Einstellungen speichern (xTeVe)
func saveSettings(settings SettingsStruct) (err error) {

	if settings.BackupKeep == 0 {
		settings.BackupKeep = 10
	}

	if len(settings.BackupPath) == 0 {
		settings.BackupPath = System.Folder.Backup
	}

	if settings.BufferTimeout < 0 {
		settings.BufferTimeout = 0
	}

	System.Folder.Temp = settings.TempPath + settings.UUID + string(os.PathSeparator)

	err = saveMapToJSONFile(System.File.Settings, settings)
	if err != nil {
		return
	}

	Settings = settings

	// One place derives the thresholds the stream/lineup code reads, so a
	// changed setting takes effect immediately and a settings.json from an
	// older version (no keys at all) keeps the historical 480.
	System.PlexChannelLimit = channelLimitOrDefault(settings.PlexChannelLimit, 480)
	System.UnfilteredChannelLimit = channelLimitOrDefault(settings.UnfilteredChannelLimit, 480)

	if System.Dev == true {
		Settings.UUID = "2019-01-DEV-xTeVe!"
	}

	setDeviceID()

	return
}

// channelLimitOrDefault turns a configured channel threshold into the value
// the lineup and stream code uses: unset (0 or less) keeps the historical
// default, and an absurd value is capped rather than trusted.
func channelLimitOrDefault(value, def int) int {

	switch {
	case value <= 0:
		return def
	case value > 100000:
		return 100000
	default:
		return value
	}

}

// Zugriff über die Domain ermöglichen
func setGlobalDomain(domain string) {

	var dvr, m3u, xml string

	switch Settings.AuthenticationPMS {
	case true:
		dvr = "username:password@" + domain
	case false:
		dvr = domain
	}

	switch Settings.AuthenticationM3U {
	case true:
		m3u = System.ServerProtocol.M3U + "://" + domain + "/m3u/" + System.AppName + ".m3u?username=xxx&password=yyy<br>(Specific groups: [http://...&group-title=foo,bar])"
	case false:
		m3u = System.ServerProtocol.M3U + "://" + domain + "/m3u/" + System.AppName + ".m3u     (Specific groups: [http://...?group-title=foo,bar])"
	}

	switch Settings.AuthenticationXML {
	case true:
		xml = System.ServerProtocol.XML + "://" + domain + "/xmltv/" + System.AppName + ".xml?username=xxx&password=yyy"
	case false:
		xml = System.ServerProtocol.XML + "://" + domain + "/xmltv/" + System.AppName + ".xml"
	}

	if Settings.EpgSource != "XEPG" {
		m3u = getErrMsg(2106)
		xml = getErrMsg(2106)
	}

	domainLock.Lock()
	System.Domain = domain
	System.Addresses.DVR, System.Addresses.M3U, System.Addresses.XML = dvr, m3u, xml
	domainLock.Unlock()
}

// getDomain returns System.Domain under domainLock.
func getDomain() string {
	domainLock.Lock()
	defer domainLock.Unlock()
	return System.Domain
}

// getAddresses returns System.Addresses (DVR, M3U, XML) under domainLock.
func getAddresses() (dvr, m3u, xml string) {
	domainLock.Lock()
	defer domainLock.Unlock()
	return System.Addresses.DVR, System.Addresses.M3U, System.Addresses.XML
}

// UUID generieren
func createUUID() (uuid string) {
	uuid = time.Now().Format("2006-01") + "-" + randomString(4) + "-" + randomString(6)
	return
}

// Eindeutige Geräte ID für Plex generieren
func setDeviceID() {

	var id = Settings.UUID

	switch Settings.Tuner {
	case 1:
		System.DeviceID = id

	default:
		System.DeviceID = fmt.Sprintf("%s:%d", id, Settings.Tuner)
	}

	return
}

// Provider Streaming-URL zu xTeVe Streaming-URL konvertieren
func createStreamingURL(streamingType, playlistID, channelNumber, channelName, url string, backupURLs ...string) (streamingURL string, err error) {

	var streamInfo StreamInfo
	var serverProtocol string

	streamingURLsLock.Lock()

	if len(Data.Cache.StreamingURLS) == 0 {
		Data.Cache.StreamingURLS = make(map[string]StreamInfo)
	}

	var urlID = getMD5(fmt.Sprintf("%s-%s", playlistID, url))

	// The id depends only on the playlist and the primary URL, so a client's
	// stream address stays the same. Everything else is refreshed on every
	// call: the entry used to be kept as first created, so backups added or
	// changed later - including the lineup's, whenever buildM3U had registered
	// the channel first, which every guide build does - were never used.
	streamInfo.URL = url
	streamInfo.Name = channelName
	streamInfo.PlaylistID = playlistID
	streamInfo.ChannelNumber = channelNumber
	streamInfo.URLid = urlID

	if len(backupURLs) > 0 {
		streamInfo.BackupURL1 = backupURLs[0]
	}
	if len(backupURLs) > 1 {
		streamInfo.BackupURL2 = backupURLs[1]
	}
	if len(backupURLs) > 2 {
		streamInfo.BackupURL3 = backupURLs[2]
	}

	Data.Cache.StreamingURLS[urlID] = streamInfo

	streamingURLsLock.Unlock()

	switch streamingType {

	case "DVR":
		serverProtocol = System.ServerProtocol.DVR

	case "M3U":
		serverProtocol = System.ServerProtocol.M3U

	}

	streamingURL = fmt.Sprintf("%s://%s/stream/%s", serverProtocol, getDomain(), streamInfo.URLid)

	return
}

func getStreamInfo(urlID string) (streamInfo StreamInfo, err error) {

	streamingURLsLock.Lock()
	defer streamingURLsLock.Unlock()

	if len(Data.Cache.StreamingURLS) == 0 {

		tmp, err := loadJSONFileToMap(System.File.URLS)
		if err != nil {
			return streamInfo, err
		}

		err = json.Unmarshal([]byte(mapToJSON(tmp)), &Data.Cache.StreamingURLS)
		if err != nil {
			return streamInfo, err
		}

	}

	if s, ok := Data.Cache.StreamingURLS[urlID]; ok {
		streamInfo = s
		streamInfo.URL = strings.Trim(streamInfo.URL, "\r\n")
	} else {
		err = errors.New("Streaming error")
	}

	return
}
