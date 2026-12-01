package handler

import (
	"log/slog"
	"smart-home/event"
	"smart-home/internal"
	"smart-home/model"
)

// HandleInfo takes the firmware version (INFO1) and restart reason (INFO3) that ESPHome devices
// publish on connect, in place of the STATUS2 / STATUS1 replies Tasmota devices are polled for.
//
// Tasmota devices publish INFO1 once per boot too, which shows right away that a device booted its
// safeboot partition (STATUS2 is only polled on online transitions, and a sensor in safeboot sends
// no telemetry to come online with). For them it only switches the stored version into or out of
// safeboot; otherwise STATUS2 stays the source of the version.
func (h *EventHandler) HandleInfo(state *internal.DeviceState, e *event.Info) {
	if e.Info1 != nil && e.Info1.Version != "" {
		defer state.FirmwareReported()
	}
	if e.Info1 != nil && e.Info1.Version != "" && e.Info1.Version != state.Device.FirmwareVersion {
		d := state.Device
		wasSafeboot := d.InSafeboot()
		if !d.IsTasmota() || model.IsSafebootVersion(e.Info1.Version) != wasSafeboot {
			d.FirmwareVersion = e.Info1.Version
			h.profiles.Save(d)
			h.safebootChanged(d, wasSafeboot)
		}
	}
	if e.Info3 != nil && e.Info3.RestartReason != "" {
		state.RestartReason = new(e.Info3.RestartReason)
		h.dispatcher.Dispatch(&event.DeviceRestartInfo{DeviceId: state.Device.ID})
	}
}

// safebootChanged dispatches SafebootChanged if the device's firmware version moved into or out
// of safeboot (wasSafeboot: before the change).
func (h *EventHandler) safebootChanged(d *model.Device, wasSafeboot bool) {
	if d.InSafeboot() == wasSafeboot {
		return
	}
	if d.InSafeboot() {
		slog.Warn("Device is running Tasmota safeboot", "deviceId", d.ID, "version", d.FirmwareVersion)
	} else {
		slog.Info("Device is back on its main firmware", "deviceId", d.ID, "version", d.FirmwareVersion)
	}
	h.dispatcher.Dispatch(&event.SafebootChanged{DeviceId: d.ID, Safeboot: d.InSafeboot()})
}
