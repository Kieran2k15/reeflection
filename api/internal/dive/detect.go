package dive

import "bytes"

// Format is a dive log file type we know how to handle.
type Format string

const (
	FormatFIT        Format = "fit"     // Garmin
	FormatUDDF       Format = "uddf"    // Shearwater
	FormatSubsurface Format = "ssrf"    // Subsurface
	FormatManual     Format = "manual"  // Entered by hand
	FormatLogbook    Format = "logbook" // Scanned logbook page
	FormatUnknown    Format = "unknown"
)

// DetectFormat looks at a file's first bytes, not its name.
func DetectFormat(data []byte) Format {

	// FIT files have the marker ".FIT" at bytes 8-11 of their header
	if len(data) >= 12 && string(data[8:12]) == ".FIT" {
		return FormatFIT
	}

	// UDDF is XML whose root element is <uddf ...>
	head := data

	if len(head) > 1024 {
		head = head[:1024]
	}

	if bytes.Contains(head, []byte("<uddf")) {
		return FormatUDDF
	}

	return FormatUnknown
}

// ContentType is the MIME type to store the file with.
func (f Format) ContentType() string {
	switch f {
	case FormatUDDF:
		return "application/xml"
	default:
		return "application/octet-stream"
	}
}
