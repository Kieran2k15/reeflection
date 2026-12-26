package dive

// Dates and times of day as the dive computer or diver logged them, with no time zone

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// A day, ex. "2026-12-11". Midnight UTC inside
type LocalDate struct{ time.Time }

const localDateLayout = "2006-01-02"

func (d LocalDate) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.Format(localDateLayout))
}

func (d *LocalDate) UnmarshalJSON(b []byte) error {

	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}

	parsed, err := time.Parse(localDateLayout, s)
	d.Time = parsed
	return err
}

// A time of day, ex. "11:49:00", kept as the time since midnight
type ClockTime time.Duration

const clockTimeLayout = "15:04:05"

func (c ClockTime) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Time{}.Add(time.Duration(c)).Format(clockTimeLayout))
}

func (c *ClockTime) UnmarshalJSON(b []byte) error {

	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}

	parsed, err := time.Parse(clockTimeLayout, s)
	if err != nil {
		return err
	}

	*c = ClockTime(parsed.Sub(time.Date(0, 1, 1, 0, 0, 0, 0, time.UTC)))
	return nil
}

// Reads a Postgres time
func (c *ClockTime) ScanTime(v pgtype.Time) error {

	if !v.Valid {
		return errors.New("NULL time")
	}

	*c = ClockTime(time.Duration(v.Microseconds) * time.Microsecond)
	return nil
}

// Writes a Postgres time
func (c ClockTime) TimeValue() (pgtype.Time, error) {
	return pgtype.Time{Microseconds: time.Duration(c).Microseconds(), Valid: true}, nil
}

// Splits a local start into its date and time of day
func splitLocal(t time.Time) (LocalDate, *ClockTime) {

	clock := ClockTime(time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute + time.Duration(t.Second())*time.Second)
	return LocalDate{time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)}, &clock
}

// The local start: the date, plus the time of day if known
func joinLocal(date LocalDate, clock *ClockTime) time.Time {

	if clock == nil {
		return date.Time
	}

	return date.Add(time.Duration(*clock))
}
