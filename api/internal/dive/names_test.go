package dive

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestCleanName(t *testing.T) {

	tests := []struct {
		name, in, want string
	}{
		{"plain", "Palancar Reef", "Palancar Reef"},
		{"spaces around and between", "  Palancar   Reef ", "Palancar Reef"},
		{"newline and tab", "Palancar\nReef\tNorth", "Palancar Reef North"},
		{"NUL", "Palancar\x00Reef", "Palancar Reef"},
		{"other control characters", "Palancar\x1b[31mReef\x7f", "Palancar [31mReef"},
		{"only whitespace", " \n\t ", ""},
		{"accents and emoji are kept", "Cenote Dos Ojos 🐢", "Cenote Dos Ojos 🐢"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cleanName(tt.in); got != tt.want {
				t.Errorf("cleanName(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// Notes keep their line breaks, everything else is cleaned like a name
func TestCleanNotes(t *testing.T) {

	tests := []struct {
		name, in, want string
	}{
		{"plain", "Turtle at the wall", "Turtle at the wall"},
		{"line breaks kept", "Turtle\n\nMask fogged", "Turtle\n\nMask fogged"},
		{"Windows line breaks", "Turtle\r\nMask fogged", "Turtle\nMask fogged"},
		{"tab and NUL", "Turtle\tat\x00the wall", "Turtle at the wall"},
		{"ends trimmed", "  \nTurtle\n  ", "Turtle"},
		{"only whitespace", " \n\t ", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cleanNotes(tt.in); got != tt.want {
				t.Errorf("cleanNotes(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// Names from files are cut to the limit instead of being refused, and blank ones become nil
func TestNameFromFile(t *testing.T) {

	if got := nameFromFile(" \n "); got != nil {
		t.Errorf("blank: got %q, want nil", *got)
	}

	if got := nameFromFile("SS\x00Thistlegorm"); got == nil || *got != "SS Thistlegorm" {
		t.Errorf("NUL: got %v, want SS Thistlegorm", derefString(got))
	}

	// Counted in characters, not bytes: 150 turtles are cut to 100
	long := nameFromFile(strings.Repeat("🐢", 150))
	if long == nil || utf8.RuneCountInString(*long) != maxDiveNameLength {
		t.Errorf("long name: got %v characters, want %d", utf8.RuneCountInString(derefString(long).(string)), maxDiveNameLength)
	}
}
