package dive

// Reading Garmin FIT files

import (
	"bytes"
	"errors"
	"fmt"
	"time"

	"github.com/muktihari/fit/decoder"
	"github.com/muktihari/fit/kit/semicircles"
	"github.com/muktihari/fit/profile/basetype"
	"github.com/muktihari/fit/profile/filedef"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/profile/typedef"
)

func parseFIT(data []byte) ([]Dive, error) {

	// This is using muktihari/fit to decode the file
	fit, err := decoder.New(bytes.NewReader(data)).Decode()
	if err != nil {
		return nil, fmt.Errorf("decode FIT: %w", err)
	}

	// Groups the raw messages into an activity (sessions, laps, records...)
	activity := filedef.NewActivity(fit.Messages...)

	var d Dive
	var start time.Time
	for _, rec := range activity.Records {

		// Records without a depth aren't dive samples
		if rec.Timestamp.IsZero() || rec.Depth == basetype.Uint32Invalid {
			continue
		}

		// The first sample's time is the start of the dive
		if start.IsZero() {
			start = rec.Timestamp
		}

		s := Sample{
			Seconds: int(rec.Timestamp.Sub(start).Seconds()),
			DepthM:  float64(rec.Depth) / 1000, // stored in millimeters
		}

		if rec.Temperature != basetype.Sint8Invalid {
			s.TempC = ptr(float64(rec.Temperature))
		}

		if rec.NdlTime != basetype.Uint32Invalid {
			s.NDLSeconds = ptr(float64(rec.NdlTime))
		}

		if rec.Po2 != basetype.Uint8Invalid {
			s.PPO2Bar = ptr(float64(rec.Po2) / 100) // stored in hundredths of a bar
		}

		d.Samples = append(d.Samples, s)
	}

	if len(d.Samples) == 0 {
		return nil, errors.New("no depth samples in FIT file")
	}

	d.DurationSeconds = d.Samples[len(d.Samples)-1].Seconds
	summarize(&d)

	d.StartTimeUTC = &start
	d.UTCOffsetS = fitUTCOffset(activity)
	d.StartTimeLocal = localFromUTC(start, d.UTCOffsetS)

	d.StartLatitude, d.StartLongitude = fitStartPosition(activity)
	d.EndLatitude, d.EndLongitude = fitEndPosition(activity)

	// Parse events from FIT file
	d.Events = fitEvents(fitAlerts(activity.Events, start))

	return []Dive{d}, nil
}

// Start position for the dive (GPS fix before descending)
func fitStartPosition(activity *filedef.Activity) (*float64, *float64) {

	if len(activity.Sessions) == 0 {
		return nil, nil
	}

	session := activity.Sessions[0]
	return fitPosition(session.StartPositionLat, session.StartPositionLong)
}

// End position for the dive (GPS fix after surfacing)
func fitEndPosition(activity *filedef.Activity) (*float64, *float64) {

	if len(activity.Sessions) == 0 {
		return nil, nil
	}

	session := activity.Sessions[0]
	return fitPosition(session.EndPositionLat, session.EndPositionLong)
}

// FIT stores positions as an int where 2^31 represents 180 degrees (semicircles).
// Converts to degrees, or nil when the watch had no GPS fix
func fitPosition(lat, long int32) (*float64, *float64) {

	if lat == basetype.Sint32Invalid || long == basetype.Sint32Invalid {
		return nil, nil
	}

	latitude := semicircles.ToDegrees(lat)
	longitude := semicircles.ToDegrees(long)

	return &latitude, &longitude
}

func fitUTCOffset(activity *filedef.Activity) *int {

	a := activity.Activity
	if a == nil || a.Timestamp.IsZero() || a.LocalTimestamp.IsZero() {
		return nil
	}

	offset := int(a.LocalTimestamp.Sub(a.Timestamp).Seconds())
	return &offset
}

type fitAlert struct {
	seconds int
	alert   typedef.DiveAlert
}

func fitAlerts(events []*mesgdef.Event, start time.Time) []fitAlert {

	var alerts []fitAlert
	for _, event := range events {

		if event.Event != typedef.EventDiveAlert || event.Timestamp.IsZero() {
			continue
		}

		alerts = append(alerts, fitAlert{
			seconds: int(event.Timestamp.Sub(start).Seconds()),
			alert:   typedef.DiveAlert(event.Data),
		})
	}

	return alerts
}

func fitEvents(alerts []fitAlert) []DiveEvent {

	var events []DiveEvent
	paused := false

	for _, a := range alerts {

		var kind string

		switch a.alert {

		case typedef.DiveAlertSafetyStopStarted:

			kind = EventSafetyStopStarted
			if paused {
				kind = EventSafetyStopResumed
			}
			paused = false

		case typedef.DiveAlertSafetyStopBroken:

			kind = EventSafetyStopPaused
			paused = true

		case typedef.DiveAlertSafetyStopComplete:

			kind = EventSafetyStopComplete
			paused = false

		default:
			continue
		}

		events = append(events, DiveEvent{Kind: kind, Seconds: a.seconds})
	}

	return events
}
