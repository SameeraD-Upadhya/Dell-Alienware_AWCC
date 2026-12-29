package safety

// PowerEvent represents a host power state transition.
type PowerEvent int

const (
	PowerSuspend PowerEvent = iota + 1
	PowerResume
)

// HandlePowerEvent dispatches ev to onSuspend or onResume if non-nil.
func HandlePowerEvent(ev PowerEvent, onSuspend, onResume func()) {
	switch ev {
	case PowerSuspend:
		if onSuspend != nil {
			onSuspend()
		}
	case PowerResume:
		if onResume != nil {
			onResume()
		}
	}
}
