package dive

// Helper to for site and location names

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Longest site name or location, in characters
const maxDiveNameLength = 100

// Sanitation for string input for names
// Want to avoid newlines, tabs, NUL and other control characters
func cleanName(s string) string {

	s = strings.Map(func(r rune) rune {

		if unicode.IsControl(r) {
			return ' '
		}

		return r
	}, s)

	// Regroup the string
	return strings.Join(strings.Fields(s), " ")
}

func cleanSentName(name *string) bool {

	if name == nil {
		return true
	}

	*name = cleanName(*name)
	return utf8.RuneCountInString(*name) <= maxDiveNameLength
}

func nameFromFile(s string) *string {

	s = cleanName(s)

	if runes := []rune(s); len(runes) > maxDiveNameLength {
		s = strings.TrimSpace(string(runes[:maxDiveNameLength]))
	}

	if s == "" {
		return nil
	}

	return &s
}
