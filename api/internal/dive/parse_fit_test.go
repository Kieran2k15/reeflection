package dive

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/muktihari/fit/profile/typedef"
)

func TestParseFITNDLAndPPO2(t *testing.T) {

	data, err := os.ReadFile(filepath.Join("testdata", "24583342849_ACTIVITY.fit"))
	if err != nil {
		t.Skip("testdata/24583342849_ACTIVITY.fit not present")
	}

	dives, err := ParseFile(FormatFIT, data)
	if err != nil {
		t.Fatal(err)
	}

	var withNDL int
	var maxPPO2 float64
	for _, s := range dives[0].Samples {
		if s.NDLSeconds != nil {
			withNDL++
		}
		if s.PPO2Bar != nil {
			maxPPO2 = max(maxPPO2, *s.PPO2Bar)
		}
	}

	if withNDL == 0 {
		t.Error("no samples with NDL")
	}
	if maxPPO2 != 0.42 {
		t.Errorf("max PPO2 %v bar, want 0.42", maxPPO2)
	}

	// From the dive_settings and dive_summary messages
	if dives[0].WaterType == nil || *dives[0].WaterType != "salt" {
		t.Errorf("water type %v, want salt", derefString(dives[0].WaterType))
	}
	if dives[0].WaterDensity == nil || *dives[0].WaterDensity != 1025 {
		t.Errorf("water density %v, want 1025", dives[0].WaterDensity)
	}
	if dives[0].SurfaceIntervalSeconds == nil || *dives[0].SurfaceIntervalSeconds != 3183 {
		t.Errorf("surface interval %v s, want 3183", dives[0].SurfaceIntervalSeconds)
	}
}

// The watch's safety stop alerts become events: broken reads as paused, started again as resumed
func TestFitEvents(t *testing.T) {

	tests := []struct {
		name   string
		alerts []fitAlert
		want   []DiveEvent
	}{
		{"complete",
			[]fitAlert{{870, typedef.DiveAlertSafetyStopStarted}, {1050, typedef.DiveAlertSafetyStopComplete}},
			[]DiveEvent{{EventSafetyStopStarted, 870}, {EventSafetyStopComplete, 1050}}},
		{"paused and resumed",
			[]fitAlert{{870, typedef.DiveAlertSafetyStopStarted}, {900, typedef.DiveAlertSafetyStopBroken},
				{920, typedef.DiveAlertSafetyStopStarted}, {1050, typedef.DiveAlertSafetyStopComplete}},
			[]DiveEvent{{EventSafetyStopStarted, 870}, {EventSafetyStopPaused, 900}, {EventSafetyStopResumed, 920}, {EventSafetyStopComplete, 1050}}},
		// Started twice without a pause between (ex. went back below stop depth): a new start, not a resume
		{"started twice",
			[]fitAlert{{870, typedef.DiveAlertSafetyStopStarted}, {980, typedef.DiveAlertSafetyStopStarted}},
			[]DiveEvent{{EventSafetyStopStarted, 870}, {EventSafetyStopStarted, 980}}},
		// Going into deco during a broken stop doesn't change what the restart is: a resume
		{"deco during a paused stop",
			[]fitAlert{{870, typedef.DiveAlertSafetyStopStarted}, {900, typedef.DiveAlertSafetyStopBroken},
				{910, typedef.DiveAlertNdlReached}, {920, typedef.DiveAlertSafetyStopStarted}},
			[]DiveEvent{{EventSafetyStopStarted, 870}, {EventSafetyStopPaused, 900}, {EventNDLReached, 910}, {EventSafetyStopResumed, 920}}},
		{"deco and oxygen alerts",
			[]fitAlert{{1236, typedef.DiveAlertNdlReached}, {1300, typedef.DiveAlertPo2Warn}, {1490, typedef.DiveAlertDecoComplete}},
			[]DiveEvent{{EventNDLReached, 1236}, {EventPO2Warning, 1300}, {EventDecoComplete, 1490}}},
		// Alerts that aren't kept: near the surface, dismissed, battery, freediving
		{"other alerts", []fitAlert{{1100, typedef.DiveAlertNearSurface}, {1105, typedef.DiveAlertAlertDismissedByTimeout},
			{1110, typedef.DiveAlertBatteryLow}, {1115, typedef.DiveAlertApneaSurface}}, nil},
		{"no alerts", nil, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fitEvents(tt.alerts)
			if len(got) != len(tt.want) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("event %d: got %+v, want %+v", i, got[i], tt.want[i])
				}
			}
		})
	}
}

// A real dive: the watch's 3 minute stop comes back as events, while the safety stop
// highlight is REEFlection's own zone (longer than the watch's countdown)
func TestParseFITEvents(t *testing.T) {

	data, err := os.ReadFile(filepath.Join("testdata", "25118835450_ACTIVITY.fit"))
	if err != nil {
		t.Skip("testdata/25118835450_ACTIVITY.fit not present")
	}

	dives, err := ParseFile(FormatFIT, data)
	if err != nil {
		t.Fatal(err)
	}
	d := dives[0]

	want := []DiveEvent{{EventSafetyStopStarted, 2538}, {EventSafetyStopComplete, 2718}}
	if len(d.Events) != len(want) || d.Events[0] != want[0] || d.Events[1] != want[1] {
		t.Errorf("events: got %+v, want %+v", d.Events, want)
	}

	stops := ofKind(d.Highlights, HighlightSafetyStop)
	if len(stops) != 1 || stops[0].Level != LevelOK || stops[0].StartSeconds > 2538 || stops[0].EndSeconds < 2718 {
		t.Errorf("safety stop highlight: got %+v, want an ok zone around the watch's stop", stops)
	}
}
