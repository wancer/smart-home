package event

import (
	"encoding/json"
	"smart-home/model"
	"testing"
)

func TestTeleStateHealthReadings(t *testing.T) {
	payload := `{"Time":"2026-11-29T10:00:00","Uptime":"0T01:00:00","UptimeSec":3600,"Heap":142,
		"SleepMode":"Dynamic","Sleep":50,"LoadAvg":19,"MqttCount":3,"Berry":{"HeapUsed":4,"Objects":50},
		"POWER":"OFF","Wifi":{"AP":1,"SSId":"home","BSSId":"AA:BB:CC:DD:EE:FF","Channel":6,"Mode":"11n",
		"RSSI":70,"Signal":-65,"LinkCount":2,"Downtime":"0T00:00:07"}}`
	var e TeleState
	if err := json.Unmarshal([]byte(payload), &e); err != nil {
		t.Fatal(err)
	}
	got := map[string]float64{}
	for _, r := range e.HealthReadings() {
		if r.Source != model.SourceState {
			t.Errorf("source %q", r.Source)
		}
		if model.SeriesKind(r.Source, r.Field) == model.KindRaw {
			t.Errorf("%s has no kind", r.Field)
		}
		got[r.Field] = r.Value
	}
	want := map[string]float64{"Heap": 142, "LoadAvg": 19, "MqttCount": 3, "BerryHeap": 4, "WifiSignal": -65, "WifiLinkCount": 2}
	if len(got) != len(want) {
		t.Errorf("got %v, want %v", got, want)
	}
	for f, v := range want {
		if got[f] != v {
			t.Errorf("%s = %v, want %v", f, got[f], v)
		}
	}
	if e.Wifi.Downtime == nil || *e.Wifi.Downtime != "0T00:00:07" || *e.Wifi.SSId != "home" {
		t.Errorf("wifi %+v", e.Wifi)
	}
}

func TestTeleStateHealthReadingsPartial(t *testing.T) {
	// ESPHome-style STATE (uptime only), and a Wi-Fi signal Tasmota couldn't tell (0 dBm)
	var e TeleState
	if err := json.Unmarshal([]byte(`{"UptimeSec":12,"Wifi":{"Signal":0}}`), &e); err != nil {
		t.Fatal(err)
	}
	if r := e.HealthReadings(); len(r) != 0 {
		t.Errorf("want no readings, got %v", r)
	}
}

func TestStatus4(t *testing.T) {
	payload := `{"StatusMEM":{"ProgramSize":1520,"Free":1360,"Heap":148,"StackLowMark":3,"PsrMax":0,"PsrFree":0,
		"ProgramFlashSize":4096,"FlashSize":4096,"FlashChipId":"16405E","FlashFrequency":40,"FlashMode":"DIO",
		"Features":["0809"],"Drivers":"1,2","Sensors":"1,2"}}`
	var e Status4
	if err := json.Unmarshal([]byte(payload), &e); err != nil {
		t.Fatal(err)
	}
	m := e.StatusMEM
	if m == nil || *m.Free != 1360 || *m.FlashSize != 4096 || *m.StackLowMark != 3 || *m.FlashChipId != "16405E" {
		t.Errorf("parsed %+v", m)
	}
	// ESP8266, older firmware: a numeric FlashMode and no ESP32 fields must still parse
	var old Status4
	if err := json.Unmarshal([]byte(`{"StatusMEM":{"ProgramSize":600,"Free":400,"Heap":25,"FlashMode":3}}`), &old); err != nil || old.StatusMEM.StackLowMark != nil {
		t.Errorf("esp8266: %v %+v", err, old.StatusMEM)
	}
}
