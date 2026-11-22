package dive

// Events: moments the dive computer logged

// Must match the CHECK constraint on dive_events (in schema.sql)
const (
	EventSafetyStopStarted  = "safety_stop_started"
	EventSafetyStopPaused   = "safety_stop_paused"
	EventSafetyStopResumed  = "safety_stop_resumed"
	EventSafetyStopComplete = "safety_stop_complete"
)

type DiveEvent struct {
	Kind    string `json:"kind"`
	Seconds int    `json:"t"` // seconds into the dive, like samples
}
