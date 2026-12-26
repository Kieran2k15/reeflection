package dive

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A fake Messages API for scans: checks the photo and the schema were sent, and answers with the given status and body
func testScanServer(t *testing.T, status int, answer string) *ClaudeClient {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		if r.Header.Get("x-api-key") != "test-key" || r.Header.Get("anthropic-version") != claudeVersion {
			t.Errorf("headers: %v", r.Header)
		}

		body, _ := io.ReadAll(r.Body)
		var request scanRequest
		// t.Error, not t.Fatal: this runs on the server's goroutine, not the test's
		if err := json.Unmarshal(body, &request); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		// One user message: the photo, then the instructions. The answer's schema in output_config
		if request.Model != claudeModel || len(request.Messages) != 1 || len(request.Messages[0].Content) != 2 {
			t.Errorf("request: %+v", request)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		photo, instructions := request.Messages[0].Content[0], request.Messages[0].Content[1]
		if photo.Type != "image" || photo.Source == nil || photo.Source.MediaType != "image/jpeg" ||
			photo.Source.Data != base64.StdEncoding.EncodeToString([]byte("jpeg bytes")) {
			t.Errorf("photo: %+v", photo)
		}
		if instructions.Type != "text" || instructions.Text != scanInstructions {
			t.Errorf("instructions: %+v", instructions)
		}
		if request.OutputConfig.Format.Type != "json_schema" || !strings.Contains(string(request.OutputConfig.Format.Schema), `"dive_time_minutes"`) {
			t.Errorf("output_config: %+v", request.OutputConfig)
		}

		w.WriteHeader(status)
		io.WriteString(w, answer)
	}))
	t.Cleanup(server.Close)

	scanner := NewClaudeClient("test-key")
	scanner.url = server.URL
	return scanner
}

// Claude's answer, as the text of a reply
func testScanAnswer(stopReason, text string) string {
	reply, _ := json.Marshal(map[string]any{
		"model": "claude-sonnet-5-5", "stop_reason": stopReason,
		"content": []map[string]string{{"type": "text", "text": text}},
	})
	return string(reply)
}

// The dives on the page come back as they were read. A water type other than salt or fresh is left out
func TestClaudeScanLogbook(t *testing.T) {
	scanner := testScanServer(t, http.StatusOK, testScanAnswer("end_turn", `{"dives": [
		{"date": "2026-12-11", "time_in": "11:49", "max_depth_m": 24.7, "dive_time_minutes": 56, "min_temp_c": 28,
		 "water_type": "salt", "site_name": "Koh Bon", "notes": "Two mantas", "latitude": 8.6533, "longitude": 97.6452,
		 "boat": "Spectre", "entry": "boat", "visibility_m": 24.4, "suit": "dry_suit", "hood": true, "vest": true, "weighting": "too_heavy", "dive_types": ["kelp", "rocks"],
		 "gas": "trimix", "oxygen_percent": 18, "helium_percent": 45, "computer": "", "air_temp_c": 0, "gloves": false, "boots": false, "waves": ""},
		{"date": null, "time_in": null, "max_depth_m": 18, "dive_time_minutes": null, "min_temp_c": null,
		 "water_type": "brackish", "site_name": null, "notes": null, "latitude": 120, "longitude": 97.6, "entry": "liveaboard",
		 "weighting": "", "helium_percent": 0}
	]}`))

	dives, err := scanner.ScanLogbook(context.Background(), []byte("jpeg bytes"), "image/jpeg")
	if err != nil {
		t.Fatal(err)
	}
	if len(dives) != 2 {
		t.Fatalf("got %d dives, want 2", len(dives))
	}

	first := dives[0]
	if derefString(first.Date) != "2026-12-11" || derefString(first.TimeIn) != "11:49" || *first.MaxDepthM != 24.7 ||
		*first.DiveTimeMinutes != 56 || *first.MinTempC != 28 || derefString(first.WaterType) != "salt" ||
		derefString(first.SiteName) != "Koh Bon" || derefString(first.Notes) != "Two mantas" ||
		first.Latitude == nil || *first.Latitude != 8.6533 || first.Longitude == nil || *first.Longitude != 97.6452 ||
		derefString(first.Boat) != "Spectre" || derefString(first.Entry) != "boat" || first.VisibilityM == nil || *first.VisibilityM != 24.4 ||
		derefString(first.Suit) != "dry_suit" || first.Hood == nil || !*first.Hood || first.Vest == nil || !*first.Vest || derefString(first.Weighting) != "too_heavy" ||
		first.OxygenPercent == nil || *first.OxygenPercent != 18 || first.HeliumPercent == nil || *first.HeliumPercent != 45 ||
		first.Computer != nil || first.AirTempC != nil || first.Gloves != nil || first.Waves != nil || strings.Join(first.DiveTypes, ",") != "kelp" {
		t.Errorf("first dive: %+v", first)
	}

	second := dives[1]
	if second.Date != nil || *second.MaxDepthM != 18 || second.WaterType != nil || second.Latitude != nil || second.Longitude != nil ||
		second.Entry != nil || second.Boat != nil || second.Weighting != nil || second.HeliumPercent != nil {
		t.Errorf("second dive: %+v, want unread values, and the unknown water type and entry and the position off the map left out", second)
	}
}

// A page with nothing on it is an empty list, not nil (so the API sends [] rather than null)
func TestClaudeScanLogbookEmptyPage(t *testing.T) {
	scanner := testScanServer(t, http.StatusOK, testScanAnswer("end_turn", `{"dives": []}`))

	dives, err := scanner.ScanLogbook(context.Background(), []byte("jpeg bytes"), "image/jpeg")
	if err != nil || dives == nil || len(dives) != 0 {
		t.Errorf("got %v, %v; want an empty list", dives, err)
	}
}

// An API error, a cut-off answer or an answer that isn't the JSON asked for: all errors, never half a reading
func TestClaudeScanLogbookErrors(t *testing.T) {
	cases := map[string]struct {
		status int
		answer string
		want   string
	}{
		"API error": {http.StatusBadRequest, `{"type":"error","error":{"type":"invalid_request_error","message":"Your credit balance is too low"}}`, "credit balance"},
		"cut off":   {http.StatusOK, testScanAnswer("max_tokens", `{"dives": [{"date": "2026-`), "cut off"},
		"not JSON":  {http.StatusOK, testScanAnswer("end_turn", "I can't read this page"), "expected JSON"},
	}
	for name, c := range cases {
		scanner := testScanServer(t, c.status, c.answer)
		if _, err := scanner.ScanLogbook(context.Background(), []byte("jpeg bytes"), "image/jpeg"); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error with %q", name, err, c.want)
		}
	}
}

// Dates and times in other formats are turned into the form's; ones that could be misread are left out ("none")
func TestScannedDateAndTime(t *testing.T) {
	text := func(s string) *string { return &s }

	for in, want := range map[string]string{
		"2019-10-27": "2019-10-27", "2019/10/27": "2019-10-27", "OCT 27/2019": "2019-10-27", "Oct 27, 2019": "2019-10-27",
		"October 27, 2019": "2019-10-27", "27 Oct 2019": "2019-10-27", "03/04/2019": "none", "yesterday": "none",
	} {
		if got := derefString(scannedDate(text(in))); got != want {
			t.Errorf("date %q: got %q, want %q", in, got, want)
		}
	}

	for in, want := range map[string]string{"11:49": "11:49", "9:05": "09:05", "1:05 PM": "13:05", "1:05pm": "13:05", "noon": "none"} {
		if got := derefString(scannedTime(text(in))); got != want {
			t.Errorf("time %q: got %q, want %q", in, got, want)
		}
	}

	if scannedDate(nil) != nil || scannedTime(nil) != nil {
		t.Error("nil should stay nil")
	}
}

// A position needs both halves, on the map, and not 0, 0
func TestScannedPosition(t *testing.T) {
	number := func(value float64) *float64 { return &value }

	cases := map[string]struct {
		latitude, longitude *float64
		kept                bool
	}{
		"on the map":        {number(9.364), number(98.0237), true},
		"no longitude":      {number(9.364), nil, false},
		"no latitude":       {nil, number(98.0237), false},
		"latitude too big":  {number(91), number(98), false},
		"longitude too big": {number(9), number(181), false},
		"0, 0":              {number(0), number(0), false},
	}
	for name, c := range cases {
		latitude, longitude := scannedPosition(c.latitude, c.longitude)
		if (latitude != nil && longitude != nil) != c.kept || (latitude == nil) != (longitude == nil) {
			t.Errorf("%s: got %v, %v; want kept %v", name, latitude, longitude, c.kept)
		}
	}
}
