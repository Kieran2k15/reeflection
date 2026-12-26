package dive

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// Details in range are kept, their text cleaned (empty text dropped); anything out of range or not a choice is refused
func TestCheckDetails(t *testing.T) {
	text := func(s string) *string { return &s }
	number := func(value float64) *float64 { return &value }
	yes := true

	details := DiveDetails{
		Computer: text("  Zoop   Nova "), Boat: text(""), DiveCenter: text("Spectre"), Entry: text("boat"), Weather: text("partly_cloudy"),
		BodyOfWater: text("ocean"), AirTempC: number(22.8), SurfaceTempC: number(20), Visibility: text("high"), VisibilityM: number(24.4),
		Waves: text("small"), Current: text("none"), Surge: text("light"), Suit: text("dry_suit"), Hood: &yes, Gloves: &yes,
		WeightKg: number(17.2), Weighting: text("too_heavy"), CylinderMaterial: text("aluminium"), CylinderSize: number(80),
		CylinderSizeUnit: text("cuft"), Gas: text("nitrox"), OxygenPercent: number(32), StartPressureBar: number(227.5), EndPressureBar: number(69),
		DiveTypes: []string{"search_recovery", "night", "wreck", "night"},
	}
	if err := checkDetails(&details); err != nil {
		t.Fatal(err)
	}
	if strings.Join(details.DiveTypes, ",") != "wreck,night,search_recovery" {
		t.Errorf("dive types: got %v, want wreck, night then search_recovery, once each", details.DiveTypes)
	}
	if derefString(details.Computer) != "Zoop Nova" || details.Boat != nil {
		t.Errorf("got computer %q, boat %v; want the computer cleaned and the empty boat dropped", derefString(details.Computer), details.Boat)
	}

	for name, bad := range map[string]DiveDetails{
		"entry not a choice":   {Entry: text("liveaboard")},
		"weather not a choice": {Weather: text("snowing")},
		"suit not a choice":    {Suit: text("6mm")},
		"visibility in feet":   {VisibilityM: number(150)},
		"air too hot":          {AirTempC: number(70)},
		"weight in pounds":     {WeightKg: number(80)},
		"pressure in psi":      {StartPressureBar: number(3000)},
		"more at the end":      {StartPressureBar: number(50), EndPressureBar: number(200)},
		"size with no unit":    {CylinderSize: number(12)},
		"unit with no size":    {CylinderSizeUnit: text("l")},
		"80 litres":            {CylinderSize: number(80), CylinderSizeUnit: text("l")},
		"too much oxygen":      {OxygenPercent: number(120)},
		"o2 and he over 100":   {OxygenPercent: number(60), HeliumPercent: number(50)},
		"boat name too long":   {Boat: text(strings.Repeat("a", maxDiveNameLength+1))},
		"unknown dive type":    {DiveTypes: []string{"wreck", "rocks"}},
	} {
		if err := checkDetails(&bad); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// A choice read from a page that isn't one of its values is cleared; good ones stay
func TestDropBadChoices(t *testing.T) {
	text := func(s string) *string { return &s }
	details := DiveDetails{Entry: text("liveaboard"), Suit: text("dry_suit"), DiveTypes: []string{"rocks", "drift", "reef"}}
	dropBadChoices(&details)
	if details.Entry != nil || derefString(details.Suit) != "dry_suit" || strings.Join(details.DiveTypes, ",") != "reef,drift" {
		t.Errorf("got entry %v, suit %v, dive types %v", details.Entry, details.Suit, details.DiveTypes)
	}
}

// A dive typed in with its details keeps them; a detail out of range is refused
func TestCreateDiveWithDetails(t *testing.T) {
	store, r := testServer(true)

	w := testCreateDive(r, `{"dive_date":"2019-10-27","dive_time":"10:00:00","duration_seconds":1340,"max_depth_m":9.3,
		"computer":"Zoop Nova","boat":"Spectre","entry":"boat","visibility_m":24.4,"weight_kg":17.2,"suit":"dry_suit","hood":true,
		"gas":"air","oxygen_percent":21,"cylinder_size":80,"cylinder_size_unit":"cuft","start_pressure_bar":227.5,"end_pressure_bar":69}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("got %d, want 201: %s", w.Code, w.Body.String())
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}

	dive, err := store.GetDive(t.Context(), testUser.RktubeID, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if derefString(dive.Boat) != "Spectre" || derefString(dive.Suit) != "dry_suit" || dive.Hood == nil || !*dive.Hood ||
		dive.CylinderSize == nil || *dive.CylinderSize != 80 || dive.EndPressureBar == nil || *dive.EndPressureBar != 69 {
		t.Errorf("got %+v", dive.DiveDetails)
	}

	if w := testCreateDive(r, `{"dive_date":"2019-10-27","dive_time":"10:00:00","duration_seconds":1340,"max_depth_m":9.3,"weight_kg":80}`); w.Code != http.StatusBadRequest {
		t.Errorf("weight out of range: got %d, want 400", w.Code)
	}
}

// The scan's JSON schema stays within the API's limits on strict schemas: at most 16 nullable ("type": [x, "null"])
// fields and 24 optional ones. Past them, every scan fails with a 400
// https://platform.claude.com/docs/en/build-with-claude/structured-outputs
func TestScanSchemaLimits(t *testing.T) {
	var schema struct {
		Properties struct {
			Dives struct {
				Items struct {
					Properties map[string]struct {
						Type any `json:"type"`
					} `json:"properties"`
					Required []string `json:"required"`
				} `json:"items"`
			} `json:"dives"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(scanSchema, &schema); err != nil {
		t.Fatal(err)
	}

	item := schema.Properties.Dives.Items
	unions := 0
	for _, property := range item.Properties {
		if _, many := property.Type.([]any); many {
			unions++
		}
	}
	optional := len(item.Properties) - len(item.Required)

	if unions > 16 {
		t.Errorf("got %d nullable fields, the limit is 16", unions)
	}

	// Optional fields each roughly double the compiled grammar: 22 in each dive made it "too complex" for Claude,
	// well under its limit of 24
	if optional > 0 {
		t.Errorf("got %d optional fields: make them required, with a value for not written", optional)
	}
}

// Every field the scan asks for is a detail or a ScannedDive field, so nothing Claude reads is lost
func TestScanSchemaFieldsAreRead(t *testing.T) {
	var schema struct {
		Properties struct {
			Dives struct {
				Items struct {
					Properties map[string]any `json:"properties"`
				} `json:"items"`
			} `json:"dives"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(scanSchema, &schema); err != nil {
		t.Fatal(err)
	}

	// The JSON names ScannedDive has, from marshalling one
	all, err := json.Marshal(ScannedDive{})
	if err != nil {
		t.Fatal(err)
	}
	var known map[string]any
	if err := json.Unmarshal(all, &known); err != nil {
		t.Fatal(err)
	}

	for name := range schema.Properties.Dives.Items.Properties {
		if _, ok := known[name]; !ok {
			t.Errorf("the scan asks for %q, which ScannedDive doesn't have", name)
		}
	}
}

// PATCH with details replaces them all: checked and cleaned like a new dive's, one left out is cleared.
// Not for several dives at once, which would wipe theirs
func TestUpdateDiveDetails(t *testing.T) {
	_, r := testServer(true)
	testUpload(r, map[string][]byte{"two.uddf": twoDiveUDDF})

	var list []Dive
	testGet(t, r, "/dive/dives", &list)
	path := "/dive/dives/" + list[0].ID

	if code := testPatch(r, path, `{"details": {"boat": " Spectre ", "suit": "dry_suit", "hood": true, "weight_kg": 17.2}}`); code != http.StatusNoContent {
		t.Fatalf("set details: got %d, want 204", code)
	}

	var d Dive
	testGet(t, r, path, &d)
	if derefString(d.Boat) != "Spectre" || derefString(d.Suit) != "dry_suit" || d.Hood == nil || !*d.Hood || d.WeightKg == nil || *d.WeightKg != 17.2 {
		t.Errorf("after setting: got %+v", d.DiveDetails)
	}

	// Another change leaves the details alone
	if code := testPatch(r, path, `{"site_name": "Pedro Point"}`); code != http.StatusNoContent {
		t.Fatalf("site name: got %d, want 204", code)
	}
	testGet(t, r, path, &d)
	if derefString(d.Boat) != "Spectre" {
		t.Errorf("after another change: got boat %v, want Spectre", d.Boat)
	}

	// Sent again without the boat: it's cleared
	if code := testPatch(r, path, `{"details": {"suit": "5mm"}}`); code != http.StatusNoContent {
		t.Fatalf("replace details: got %d, want 204", code)
	}
	testGet(t, r, path, &d)
	if d.Boat != nil || derefString(d.Suit) != "5mm" || d.Hood != nil {
		t.Errorf("after replacing: got %+v", d.DiveDetails)
	}

	for name, body := range map[string]string{
		"not a choice":  `{"details": {"suit": "wetsuit"}}`,
		"out of range":  `{"details": {"weight_kg": 500}}`,
		"unknown field": `{"details": {"buddy": "Sam"}}`,
	} {
		if code := testPatch(r, path, body); code != http.StatusBadRequest {
			t.Errorf("%s: got %d, want 400", name, code)
		}
	}

	ids := `"ids":["` + list[0].ID + `","` + list[1].ID + `"]`
	if code, _ := testBatchUpdate(t, r, `{`+ids+`,"changes":{"details":{"boat":"Spectre"}}}`); code != http.StatusBadRequest {
		t.Errorf("batch: got %d, want 400", code)
	}
}
