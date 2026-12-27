package dive

// Helper to for site and location names

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// User input length limitations
const maxDiveNameLength = 100
const maxDiveNotesLength = 10000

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

// Like cleanName, but keeps line breaks
func cleanNotes(s string) string {

	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.Map(func(r rune) rune {

		if r == '\n' {
			return r
		}

		if unicode.IsControl(r) {
			return ' '
		}

		return r
	}, s)

	return strings.TrimSpace(s)
}

func cleanDiveNotes(notes *string) bool {

	if notes == nil {
		return true
	}

	*notes = cleanNotes(*notes)
	return utf8.RuneCountInString(*notes) <= maxDiveNotesLength
}

func cleanSentName(name *string) bool {

	if name == nil {
		return true
	}

	*name = cleanName(*name)
	return utf8.RuneCountInString(*name) <= maxDiveNameLength
}

// Trip name cleaning
func cleanTripName(name *string) bool {
	return cleanSentName(name) && name != nil && *name != ""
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
