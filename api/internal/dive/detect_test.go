package dive

import (
	"os"
	"path/filepath"
	"testing"
)

// A minimal FIT header (".FIT" at bytes 8-11) and a minimal UDDF document
var (
	fitData  = []byte{14, 0x20, 0, 0, 0, 0, 0, 0, '.', 'F', 'I', 'T', 0, 0, 1, 2, 3}
	uddfData = []byte(`<?xml version="1.0"?><uddf version="3.2.0"></uddf>`)
)

func TestDetectFormat(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want Format
	}{
		{"fit", fitData, FormatFIT},
		{"uddf", uddfData, FormatUDDF},
		{"other xml", []byte(`<?xml version="1.0"?><gpx></gpx>`), FormatUnknown},
		{"text", []byte("hello"), FormatUnknown},
		{"empty", nil, FormatUnknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DetectFormat(tt.data); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// Real dive files in testdata. Each case is skipped if its file isn't there.
func TestDetectFormatRealFiles(t *testing.T) {

	tests := []struct {
		file string
		want Format
	}{
		// Garmin
		{"24583342849_ACTIVITY.fit", FormatFIT},

		// Shearwater Cloud UDDF export
		{"Peregrine TX[9FF9BEC7]#132 2026-6-22 10-28-23.uddf", FormatUDDF},

		// Shearwater's own XML export, not supported yet so it should be rejected
		{"Peregrine TX[9FF9BEC7]#141 2026-6-26 9-38-50.xml", FormatUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {

			data, err := os.ReadFile(filepath.Join("testdata", tt.file))
			if err != nil {
				t.Skipf("testdata/%s not present", tt.file)
			}

			if got := DetectFormat(data); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
