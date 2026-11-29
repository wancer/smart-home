package event

import "smart-home/model"

// TeleState is Tasmota's tele/<topic>/STATE payload (also returned by STATUS11 as StatusSTS).
// Only the fields in use are parsed: uptime, load and the device health values (free heap,
// Wi-Fi, MQTT/Wi-Fi reconnections), which tell what went wrong with a device that hangs,
// reboots or drops off.
type TeleState struct {
	UptimeSec *uint64 `json:"UptimeSec"`
	LoadAvg   *uint   `json:"LoadAvg"`
	Heap      *uint   `json:"Heap"`      // free heap, kB
	MqttCount *uint   `json:"MqttCount"` // MQTT (re)connections since boot
	Berry     *struct {
		HeapUsed *uint `json:"HeapUsed"` // kB
		Objects  *uint `json:"Objects"`
	} `json:"Berry"` // ESP32 with Berry scripting
	Wifi *TeleWifi `json:"Wifi"`
}

type TeleWifi struct {
	AP        *uint   `json:"AP"` // 1 or 2: which of the configured networks
	SSId      *string `json:"SSId"`
	BSSId     *string `json:"BSSId"`
	Channel   *uint   `json:"Channel"`
	Mode      *string `json:"Mode"`      // 11n, ...
	RSSI      *int    `json:"RSSI"`      // signal quality, %
	Signal    *int    `json:"Signal"`    // dBm
	LinkCount *uint   `json:"LinkCount"` // Wi-Fi (re)connections since boot
	Downtime  *string `json:"Downtime"`  // total time without Wi-Fi since boot, "0T00:00:03"
}

// HealthReadings returns the values stored as series of model.SourceState: free heap, load,
// Wi-Fi signal and reconnection counters, Berry heap.
func (e *TeleState) HealthReadings() []Reading {
	var out []Reading
	add := func(field string, v *uint) {
		if v != nil {
			out = append(out, Reading{Source: model.SourceState, Field: field, Value: float64(*v)})
		}
	}
	add("Heap", e.Heap)
	add("LoadAvg", e.LoadAvg)
	add("MqttCount", e.MqttCount)
	if e.Berry != nil {
		add("BerryHeap", e.Berry.HeapUsed)
	}
	if w := e.Wifi; w != nil {
		// Tasmota reports 0 dBm when it can't tell (e.g. on a wired ESP32): not a reading
		if w.Signal != nil && *w.Signal < 0 {
			out = append(out, Reading{Source: model.SourceState, Field: "WifiSignal", Value: float64(*w.Signal)})
		}
		add("WifiLinkCount", w.LinkCount)
	}
	return out
}

type Status11 struct {
	StatusSTS *TeleState `json:"StatusSTS"`
}
