package src

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	m3u "xteve-reborn/src/internal/m3u-parser"
)

func TestParseXtreamSource(t *testing.T) {

	var cases = []struct {
		source string
		ok     bool
		output string
	}{
		{"http://p.example:8080/player_api.php?username=u&password=p", true, "ts"},
		{"https://p.example/player_api.php/?username=u&password=p&output=m3u8", true, "m3u8"},
		{"http://p.example/get.php?username=u&password=p&type=m3u_plus", false, ""},
		{"http://p.example/player_api.php?username=u", false, ""},
		{"/local/player_api.php?username=u&password=p", false, ""},
	}

	for _, c := range cases {
		xs, ok := parseXtreamSource(c.source)
		if ok != c.ok || (ok && xs.output != c.output) {
			t.Errorf("parseXtreamSource(%q) = %+v, %v; want ok %v output %q", c.source, xs, ok, c.ok, c.output)
		}
	}
}

// fakeXtreamPanel answers the three player_api.php calls buildXtreamM3U makes.
// Ids come as numbers and as strings, as real panels mix them.
func fakeXtreamPanel(t *testing.T, auth string) *httptest.Server {

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		if r.URL.Path != "/player_api.php" || r.URL.Query().Get("username") != "us er" || r.URL.Query().Get("password") != "p&ss" {
			http.NotFound(w, r)
			return
		}

		switch r.URL.Query().Get("action") {
		case "":
			w.Write([]byte(`{"user_info":{"auth":` + auth + `,"status":"Active","max_connections":"2"},"server_info":{}}`))
		case "get_live_categories":
			w.Write([]byte(`[{"category_id":"1","category_name":"News"},{"category_id":2,"category_name":"Sport \"Live\""}]`))
		case "get_live_streams":
			w.Write([]byte(`[
				{"num":2,"name":"Sky Sport","stream_id":"202","stream_icon":"http://img/s.png","epg_channel_id":"sky.sport","category_id":2},
				{"num":1,"name":"CNN\nHD","stream_id":101,"stream_icon":"","epg_channel_id":"cnn.us","category_id":"1"},
				{"num":3,"name":"No id","category_id":"1"}
			]`))
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestBuildXtreamM3U(t *testing.T) {

	var panel = fakeXtreamPanel(t, "1")
	defer panel.Close()

	xs, ok := parseXtreamSource(panel.URL + "/player_api.php?username=us+er&password=p%26ss")
	if !ok {
		t.Fatal("source not recognised")
	}

	body, err := buildXtreamM3U(xs)
	if err != nil {
		t.Fatal(err)
	}

	// Sorted by group, then the provider's order, so the bytes are stable.
	again, _ := buildXtreamM3U(xs)
	if string(again) != string(body) {
		t.Error("two builds of the same lineup differ")
	}

	channels, err := m3u.MakeInterfaceFromM3U(body)
	if err != nil {
		t.Fatalf("output is not a valid M3U: %v\n%s", err, body)
	}
	if len(channels) != 2 {
		t.Fatalf("got %d channels, want 2 (the one without a stream_id is skipped)\n%s", len(channels), body)
	}

	var first = channels[0].(map[string]string)
	var want = map[string]string{
		"name":        "CNN HD",
		"tvg-id":      "cnn.us",
		"group-title": "News",
		"url":         panel.URL + "/live/us%20er/p&ss/101.ts",
		"_uuid.key":   "channel-id",
		"_uuid.value": "101",
	}
	for key, value := range want {
		if first[key] != value {
			t.Errorf("first channel %s = %q, want %q", key, first[key], value)
		}
	}

	var second = channels[1].(map[string]string)
	if second["group-title"] != "Sport 'Live'" || second["tvg-logo"] != "http://img/s.png" {
		t.Errorf("second channel = %v", second)
	}

	if strings.Contains(string(body), "\"Live\"") {
		t.Error("a quote from the provider was not removed from an attribute")
	}
}

func TestBuildXtreamM3ULoginFailed(t *testing.T) {

	var panel = fakeXtreamPanel(t, "0")
	defer panel.Close()

	xs, _ := parseXtreamSource(panel.URL + "/player_api.php?username=us+er&password=p%26ss")
	_, err := buildXtreamM3U(xs)
	if err == nil || !strings.Contains(err.Error(), "login failed") {
		t.Fatalf("err = %v, want a login failure", err)
	}
	if strings.Contains(err.Error(), "p&ss") {
		t.Error("the error message contains the password")
	}
}
