package handler

import (
	"smart-home/event"
	"smart-home/internal"
	"time"
)

// HandleTeleState keeps uptime, load average and the device health values (free heap, Wi-Fi
// signal, reconnection counters). The health values are stored as model.SourceState series (kept
// 24 h, see model.DiagnosticRetention) and are live values for the clients and notification
// rules while online. tele/STATE comes every TelePeriod, so it also keeps an online device alive,
// but never brings one online: that is left to sensor telemetry (or LWT for IR remotes).
//
// A Matter device gets its bridge's STATE (fanned out by the consumer): uptime only, the health
// values are the bridge's, not the sensor's.
func (h *EventHandler) HandleTeleState(state *internal.DeviceState, e *event.TeleState) {
	now := time.Now()
	if e.UptimeSec != nil {
		state.Uptime = &internal.DeviceUptime{Seconds: *e.UptimeSec, At: now}
		h.dispatcher.Dispatch(&event.DeviceRestartInfo{DeviceId: state.Device.ID})
	}
	if e.LoadAvg != nil {
		state.LoadAvg = new(*e.LoadAvg)
	}

	var health map[uint]float64
	if !state.Device.IsBridged() {
		// stored even while marked offline: it is what the device reported
		health = h.storage.Store(state.Device.ID, now, e.HealthReadings())
	}

	if !state.Online {
		return
	}
	state.LastUpdate = &now
	if state.LastTelemetry != nil {
		state.LastTelemetry = &now
	}
	if state.Device.IsBridged() {
		return
	}
	state.Health = e
	state.HealthValues = health
	if len(health) > 0 {
		h.dispatcher.Dispatch(&event.SensorsUpdated{DeviceId: state.Device.ID})
	}
}

// HandleMemory keeps the STATUS4 reply (program, flash and memory sizes) for GET /hardware.
func (h *EventHandler) HandleMemory(state *internal.DeviceState, e *event.Status4) {
	if e.StatusMEM != nil {
		state.Memory = e.StatusMEM
	}
}
