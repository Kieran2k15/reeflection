package dive

// Reading Garmin FIT files

import (
	"bytes"
	"errors"
	"fmt"
	"math"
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
	d.DiveDate, d.DiveTime = splitLocal(localFromUTC(start, d.UTCOffsetS))

	d.StartLatitude, d.StartLongitude = fitStartPosition(activity)
	d.EndLatitude, d.EndLongitude = fitEndPosition(activity)

	d.WaterType, d.WaterDensity = fitWaterSettings(activity)
	d.SurfaceIntervalSeconds = fitSurfaceInterval(activity)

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

// The computer water setting, and its density in kg/m³
// Could be fresh, salt, en13319 or custom
// Comes from UnrelatedMessages
func fitWaterSettings(activity *filedef.Activity) (*string, *float64) {

	for i := range activity.UnrelatedMessages {

		msg := &activity.UnrelatedMessages[i]
		if msg.Num != typedef.MesgNumDiveSettings {
			continue
		}

		settings := mesgdef.NewDiveSettings(msg)

		var water *string
		if settings.WaterType != typedef.WaterTypeInvalid {
			name := settings.WaterType.String()
			water = &name
		}

		var density *float64
		if math.Float32bits(settings.WaterDensity) != basetype.Float32Invalid {
			density = ptr(float64(settings.WaterDensity))
		}

		return water, density
	}

	return nil, nil
}

// Seconds since the end of the previous dive on the watch
// Comes from dive_summary in UnrelatedMessages
func fitSurfaceInterval(activity *filedef.Activity) *int {

	for i := range activity.UnrelatedMessages {

		msg := &activity.UnrelatedMessages[i]
		if msg.Num != typedef.MesgNumDiveSummary {
			continue
		}

		summary := mesgdef.NewDiveSummary(msg)
		if summary.ReferenceMesg != typedef.MesgNumSession || summary.SurfaceInterval == basetype.Uint32Invalid {
			continue
		}

		seconds := int(summary.SurfaceInterval)
		return &seconds
	}

	return nil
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

// Garmin dive alerts saved as events
var fitAlertEvents = map[typedef.DiveAlert]string{
	typedef.DiveAlertApproachingNdl:            EventApproachingNDL,
	typedef.DiveAlertNdlReached:                EventNDLReached,
	typedef.DiveAlertApproachingFirstDecoStop:  EventApproachingFirstDecoStop,
	typedef.DiveAlertDecoCeilingBroken:         EventDecoCeilingBroken,
	typedef.DiveAlertDecoStopCleared:           EventDecoStopCleared,
	typedef.DiveAlertDecoComplete:              EventDecoComplete,
	typedef.DiveAlertAscentCritical:            EventAscentCritical,
	typedef.DiveAlertPo2Warn:                   EventPO2Warning,
	typedef.DiveAlertPo2CritHigh:               EventPO2CriticalHigh,
	typedef.DiveAlertPo2CritLow:                EventPO2CriticalLow,
	typedef.DiveAlertCnsWarning:                EventCNSWarning,
	typedef.DiveAlertCnsCritical:               EventCNSCritical,
	typedef.DiveAlertOtuWarning:                EventOTUWarning,
	typedef.DiveAlertOtuCritical:               EventOTUCritical,
	typedef.DiveAlertGasSwitchPrompted:         EventGasSwitchPrompted,
	typedef.DiveAlertTimeAlert:                 EventTimeAlarm,
	typedef.DiveAlertDepthAlert:                EventDepthAlarm,
	typedef.DiveAlertSetpointSwitchAutoLow:     EventSetpointAutoLow,
	typedef.DiveAlertSetpointSwitchAutoHigh:    EventSetpointAutoHigh,
	typedef.DiveAlertSetpointSwitchManualLow:   EventSetpointManualLow,
	typedef.DiveAlertSetpointSwitchManualHigh:  EventSetpointManualHigh,
	typedef.DiveAlertAutoSetpointSwitchIgnored: EventSetpointAutoSwitchIgnored,
	typedef.DiveAlertSwitchedToOpenCircuit:     EventSwitchedToOpenCircuit,
	typedef.DiveAlertSwitchedToClosedCircuit:   EventSwitchedToClosedCircuit,
	typedef.DiveAlertPo2CcrDilLow:              EventDiluentPO2Low,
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
			var ok bool
			if kind, ok = fitAlertEvents[a.alert]; !ok {
				continue
			}
		}

		events = append(events, DiveEvent{Kind: kind, Seconds: a.seconds})
	}

	return events
}
