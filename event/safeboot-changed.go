package event

// SafebootChanged is dispatched when a Tasmota device is found running its safeboot partition
// (INFO1 version "…(…safeboot)"), or back on its main firmware.
type SafebootChanged struct {
	DeviceId uint
	Safeboot bool
}
