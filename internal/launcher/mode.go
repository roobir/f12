package launcher

// ModeVar selects what this container does; every image sets it.
const ModeVar = "F12_MODE"

// The modes.
const (
	ModeAIO     = "aio"           // everything in one container
	ModeControl = "control-plane" // settings and administration, no traffic
	ModeData    = "data-plane"    // traffic only, with settings from a control host
)
