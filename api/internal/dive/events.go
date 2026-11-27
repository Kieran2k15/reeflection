package dive

// Events: moments the dive computer logged

// Must match the CHECK constraint on dive_events (in schema.sql)
const (
	EventSafetyStopStarted  = "safety_stop_started"
	EventSafetyStopPaused   = "safety_stop_paused"
	EventSafetyStopResumed  = "safety_stop_resumed"
	EventSafetyStopComplete = "safety_stop_complete"

	// No-deco limit and deco
	EventApproachingNDL           = "approaching_ndl"
	EventNDLReached               = "ndl_reached"
	EventApproachingFirstDecoStop = "approaching_first_deco_stop"
	EventDecoCeilingBroken        = "deco_ceiling_broken"
	EventDecoStopCleared          = "deco_stop_cleared"
	EventDecoComplete             = "deco_complete"

	// Ascent
	EventAscentCritical = "ascent_critical"

	// Oxygen: partial pressure, and exposure (CNS and OTU)
	EventPO2Warning      = "po2_warning"
	EventPO2CriticalHigh = "po2_critical_high"
	EventPO2CriticalLow  = "po2_critical_low"
	EventCNSWarning      = "cns_warning"
	EventCNSCritical     = "cns_critical"
	EventOTUWarning      = "otu_warning"
	EventOTUCritical     = "otu_critical"

	// Gas switch, and alarms the diver set
	EventGasSwitchPrompted = "gas_switch_prompted"
	EventTimeAlarm         = "time_alarm"
	EventDepthAlarm        = "depth_alarm"

	// Rebreather (CCR): setpoint switches, and changing between closed and open circuit
	EventSetpointAutoLow           = "setpoint_auto_low"
	EventSetpointAutoHigh          = "setpoint_auto_high"
	EventSetpointManualLow         = "setpoint_manual_low"
	EventSetpointManualHigh        = "setpoint_manual_high"
	EventSetpointAutoSwitchIgnored = "setpoint_auto_switch_ignored"
	EventSwitchedToOpenCircuit     = "switched_to_open_circuit"
	EventSwitchedToClosedCircuit   = "switched_to_closed_circuit"
	EventDiluentPO2Low             = "diluent_po2_low"
)

type DiveEvent struct {
	Kind    string `json:"kind"`
	Seconds int    `json:"t"` // seconds into the dive, like samples
}

// Deco start and end from the computer's NDL, for logs without the computer's own alerts (ex. Shearwater UDDF).
// Same rule as the deco highlight: NDL at 0 deeper than decoMinDepthM. Surfacing still in deco has no "complete"
func ndlEvents(samples []Sample) []DiveEvent {

	var events []DiveEvent
	inDeco := false

	for _, s := range samples {

		// No NDL logged, or at the surface (Shearwater logs 0 there)
		if s.NDLSeconds == nil || s.DepthM <= decoMinDepthM {
			continue
		}

		if *s.NDLSeconds == 0 && !inDeco {
			events = append(events, DiveEvent{Kind: EventNDLReached, Seconds: s.Seconds})
			inDeco = true
		} else if *s.NDLSeconds > 0 && inDeco {
			events = append(events, DiveEvent{Kind: EventDecoComplete, Seconds: s.Seconds})
			inDeco = false
		}
	}

	return events
}
