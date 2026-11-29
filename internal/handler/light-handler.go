package handler

import (
	"reflect"
	"smart-home/event"
	"smart-home/internal"
	"smart-home/model"
	"time"
)

// HandleTemplate stores the GPIO template in the device profile; an IR GPIO may set the type.
// A WS2812 in it is then asked for its Pixels count (board indicator LED or strip).
func (h *EventHandler) HandleTemplate(state *internal.DeviceState, e *event.Template) {
	d := state.Device
	if internal.DetectLedHardware(e.Gpio).Ws2812 {
		defer h.p.GetPixels(d)
	}
	tpl := &model.DeviceTemplate{Name: e.Name, Gpio: e.Gpio, Flag: e.Flag, Base: e.Base}
	changed := d.Template == nil || !reflect.DeepEqual(*d.Template, *tpl)
	d.Template = tpl
	if state.ApplyDetection(nil, false) {
		changed = true
	}
	if changed {
		h.profiles.Save(d)
	}
}

// HandlePixels stores the WS2812 Pixels count: one pixel is the board's indicator LED, not a
// strip, so the device can't be toggled and isn't a light (the type may go down from "light").
func (h *EventHandler) HandlePixels(state *internal.DeviceState, e *event.Pixels) {
	d := state.Device
	n := int(*e)
	if d.LightPixels != nil && *d.LightPixels == n {
		return
	}
	d.LightPixels = &n
	state.ApplyDetection(nil, false)
	if state.Online && state.PowerIsIndicator() {
		state.On = new(true) // "on" mirrors availability, as for other devices without a toggle
	}
	h.profiles.Save(d)
}

func (h *EventHandler) HandleLight(state *internal.DeviceState, e *event.Light) {
	if e.Power != nil && e.PowerIndex == state.LightPowerIndex() {
		state.Config.LightPower = new(*e.Power)
	}
	// POWER1 in a light reply is the device's on/off, as in HandlePower
	// (web_socket.go pushes it as a `state` event); not when it's the board indicator LED.
	if e.Power != nil && e.PowerIndex == 1 && !state.PowerIsIndicator() {
		now := time.Now()
		state.On = new(*e.Power)
		state.SetRelay(1, *e.Power)
		state.LastUpdate = &now
	}
	if e.Dimmer != nil {
		state.Config.Dimmer = new(*e.Dimmer)
	}
	if e.Hue != nil && e.Saturation != nil {
		state.Config.Hue = new(*e.Hue)
		state.Config.Saturation = new(*e.Saturation)
	}
}
