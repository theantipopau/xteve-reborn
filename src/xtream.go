package src

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

// Xtream Codes login as a playlist source. Some providers block the M3U
// playlist download (get.php) and only answer the Xtream API. A playlist
// source whose address is the provider's player_api.php, with the account's
// username and password, is read through that API and turned into the same
// M3U text a playlist download would give, so filters, mapping, backups and
// the account-limit tracking (provider_capacity.go) all work unchanged.
//
//	http://provider:8080/player_api.php?username=USER&password=PASS
//
// Live channels only. Add "&output=m3u8" to get HLS stream URLs instead of
// MPEG-TS. The guide is a separate XMLTV source: the provider's
// xmltv.php?username=USER&password=PASS.

// xtreamSource is a playlist source that names an Xtream account.
type xtreamSource struct {
	base     string // scheme://host[:port]
	username string
	password string
	output   string // stream extension: "ts" or "m3u8"
}

// parseXtreamSource reports whether a playlist source is an Xtream login
// (a player_api.php address with username and password).
func parseXtreamSource(source string) (xs xtreamSource, ok bool) {

	if !strings.HasPrefix(source, "http://") && !strings.HasPrefix(source, "https://") {
		return
	}

	var parsed, err = url.Parse(source)
	if err != nil || len(parsed.Host) == 0 {
		return
	}

	if !strings.EqualFold(strings.TrimSuffix(parsed.Path, "/"), "/player_api.php") {
		return
	}

	var query = parsed.Query()
	xs = xtreamSource{
		base:     parsed.Scheme + "://" + parsed.Host,
		username: query.Get("username"),
		password: query.Get("password"),
		output:   "ts",
	}

	if len(xs.username) == 0 || len(xs.password) == 0 {
		return xtreamSource{}, false
	}

	if strings.EqualFold(query.Get("output"), "m3u8") || strings.EqualFold(query.Get("output"), "hls") {
		xs.output = "m3u8"
	}

	return xs, true
}

// api returns the player_api.php address for one action ("" for the login
// check, which answers user_info).
func (xs xtreamSource) api(action string) string {

	var query = url.Values{}
	query.Set("username", xs.username)
	query.Set("password", xs.password)
	if len(action) > 0 {
		query.Set("action", action)
	}

	return xs.base + "/player_api.php?" + query.Encode()
}

// streamURL is the address of one live channel.
func (xs xtreamSource) streamURL(streamID string) string {
	return fmt.Sprintf("%s/live/%s/%s/%s.%s", xs.base,
		url.PathEscape(xs.username), url.PathEscape(xs.password), url.PathEscape(streamID), xs.output)
}

// xtreamGet requests one API action and decodes the JSON answer. Numbers are
// kept as json.Number: panels send ids as numbers or as strings.
func xtreamGet(address string, into interface{}) (err error) {

	req, err := http.NewRequest("GET", address, nil)
	if err != nil {
		return
	}
	req.Header.Set("User-Agent", Settings.UserAgent)

	resp, err := fileDownloadHTTPClient.Do(req)
	if err != nil {
		// The error text would contain the address, password included.
		return errors.New("Xtream API: no response from the provider")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Xtream API: HTTP %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return errors.New("Xtream API: reading the response failed")
	}

	var decoder = json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	if err = decoder.Decode(into); err != nil {
		return errors.New("Xtream API: the provider's answer is not Xtream JSON")
	}

	return nil
}

// jsonText returns a JSON value (string, number or bool) as text.
func jsonText(value interface{}) string {

	switch v := value.(type) {
	case string:
		return v
	case json.Number:
		return v.String()
	case nil:
		return ""
	default:
		return fmt.Sprint(v)
	}
}

// m3uAttribute makes provider text safe inside a quoted M3U attribute or
// after the EXTINF comma: no quotes, no line breaks.
func m3uAttribute(value string) string {
	return strings.NewReplacer(`"`, "'", "\r", " ", "\n", " ").Replace(strings.TrimSpace(value))
}

// buildXtreamM3U logs in to an Xtream account and returns its live channels
// as M3U text. The output is sorted, so an unchanged lineup gives the same
// bytes and the source-change check sees no change.
func buildXtreamM3U(xs xtreamSource) (body []byte, err error) {

	var login struct {
		UserInfo map[string]interface{} `json:"user_info"`
	}
	if err = xtreamGet(xs.api(""), &login); err != nil {
		return
	}
	if login.UserInfo == nil || jsonText(login.UserInfo["auth"]) != "1" {
		return nil, errors.New("Xtream API: login failed, check the username and password")
	}
	if status := jsonText(login.UserInfo["status"]); len(status) > 0 && !strings.EqualFold(status, "Active") {
		return nil, fmt.Errorf("Xtream API: account status is %q", status)
	}

	var categories []map[string]interface{}
	if err = xtreamGet(xs.api("get_live_categories"), &categories); err != nil {
		return
	}

	var categoryNames = make(map[string]string, len(categories))
	for _, c := range categories {
		categoryNames[jsonText(c["category_id"])] = jsonText(c["category_name"])
	}

	var streams []map[string]interface{}
	if err = xtreamGet(xs.api("get_live_streams"), &streams); err != nil {
		return
	}

	if len(streams) == 0 {
		return nil, errors.New("Xtream API: the account has no live channels")
	}

	type channel struct {
		num                        float64 // the provider's channel order
		id, name, epg, logo, group string
	}

	var channels = make([]channel, 0, len(streams))
	for _, s := range streams {

		var id = jsonText(s["stream_id"])
		if len(id) == 0 {
			continue
		}

		var num, _ = strconv.ParseFloat(jsonText(s["num"]), 64)

		channels = append(channels, channel{
			num:   num,
			id:    id,
			name:  m3uAttribute(jsonText(s["name"])),
			epg:   m3uAttribute(jsonText(s["epg_channel_id"])),
			logo:  m3uAttribute(jsonText(s["stream_icon"])),
			group: m3uAttribute(categoryNames[jsonText(s["category_id"])]),
		})
	}

	sort.SliceStable(channels, func(i, j int) bool {
		if channels[i].group != channels[j].group {
			return channels[i].group < channels[j].group
		}
		if channels[i].num != channels[j].num {
			return channels[i].num < channels[j].num
		}
		return channels[i].id < channels[j].id
	})

	var b strings.Builder
	b.WriteString("#EXTM3U\n")
	for _, c := range channels {
		// channel-id is the stable id the M3U parser keys channels on, so a
		// renamed channel keeps its mapping.
		fmt.Fprintf(&b, "#EXTINF:-1 channel-id=\"%s\" tvg-id=\"%s\" tvg-name=\"%s\" tvg-logo=\"%s\" group-title=\"%s\",%s\n%s\n",
			m3uAttribute(c.id), c.epg, c.name, c.logo, c.group, c.name, xs.streamURL(c.id))
	}

	return []byte(b.String()), nil
}
