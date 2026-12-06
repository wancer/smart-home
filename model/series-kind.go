package model

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Kinds of sensor series: the physical quantity a series measures. A kind gives the unit and the
// display precision (mirrored in the clients, which add colour, chart group, ...). A series is one
// device × sensor (source) × field; its kind comes from SeriesKind.
const (
	KindPower           = "power"
	KindApparentPower   = "apparent_power"
	KindReactivePower   = "reactive_power"
	KindPowerFactor     = "power_factor"
	KindVoltage         = "voltage"
	KindCurrent         = "current"
	KindDcVoltage       = "dc_voltage"
	KindDcCurrent       = "dc_current"
	KindDcPower         = "dc_power"
	KindDcBusVoltage    = "dc_bus_voltage"   // INA219/INA226 bus voltage (supply side)
	KindDcShuntVoltage  = "dc_shunt_voltage" // INA219/INA226 voltage across the shunt (mV)
	KindTemperature     = "temperature"
	KindChipTemperature = "chip_temperature"
	KindHumidity        = "humidity"
	KindDewPoint        = "dew_point"
	KindCo2             = "co2"
	KindPressure        = "pressure"
	KindIlluminance     = "illuminance"
	KindColorTemp       = "color_temp"
	KindColorRed        = "color_red" // colour sensor channels (TCS34725): % of full scale
	KindColorGreen      = "color_green"
	KindColorBlue       = "color_blue"
	KindColorClear      = "color_clear" // the unfiltered channel
	KindGasRatio        = "gas_ratio"
	KindLeak            = "leak"    // water leak sensor: 1 = leak, 0 = dry
	KindContact         = "contact" // contact sensor: 1 = closed, 0 = open
	KindBattery         = "battery"
	KindBatteryVoltage  = "battery_voltage"
	KindRaw             = "raw"

	// Device health (diagnostics) from tele/STATE (source SourceState); see DiagnosticRetention.
	KindHeap          = "heap"            // free heap, kB
	KindBerryHeap     = "berry_heap"      // heap used by the Berry VM (ESP32), kB
	KindLoadAvg       = "load_avg"        // main loop load, %
	KindWifiSignal    = "wifi_signal"     // Wi-Fi signal, dBm
	KindWifiLinkCount = "wifi_link_count" // Wi-Fi (re)connections since boot
	KindMqttCount     = "mqtt_count"      // MQTT (re)connections since boot
)

// Series sources with a meaning of their own (Tasmota sensor object names, plus the computed ones).
const (
	SourceEnergy = "ENERGY" // AC energy meter: its Voltage/Current/Power are AC, any other source's are DC
	SourceChip   = "ESP32"  // ESP32 internal temperature (SetOption146 1)
	SourceMq     = "MQ"     // MQ-xxx gas sensor, computed by the backend (Ratio, Rs)
	SourceLegacy = "legacy" // migrated data whose sensor can't be told
	// SourceDevice holds the top-level fields of a payload: a bridged (Matter) end device sends
	// its values flat, not in a sensor object ({"Leak":false,"Battery":98,...}).
	SourceDevice = "Device"
	// SourceState holds the device health values of tele/STATE (and STATUS11): Heap, LoadAvg,
	// WifiSignal, ... (see stateKinds); not a sensor object.
	SourceState = "STATE"
)

type KindInfo struct {
	Kind      string
	Unit      string // "" = unitless
	Precision int    // decimals shown; for an adaptive kind the most shown (see Format)
}

// adaptiveKinds have decimals that depend on the value's size, so both a 0.5 W and a 2000 W load
// read well: Precision below 10, at most 1 below 100, none from 100 on; trailing zeros are trimmed
// (a plug reporting whole watts shows "3 W"). Mirrored in the clients (API `adaptive`).
var adaptiveKinds = map[string]bool{KindPower: true, KindApparentPower: true, KindReactivePower: true}

// Adaptive tells whether the kind's decimals depend on the value (see adaptiveKinds).
func (k KindInfo) Adaptive() bool { return adaptiveKinds[k.Kind] }

// Format renders v with the kind's decimals ("21.5", "0.53", "45.4", "400").
func (k KindInfo) Format(v float64) string {
	if !k.Adaptive() {
		return strconv.FormatFloat(v, 'f', k.Precision, 64)
	}
	decimals := k.Precision
	switch a := math.Abs(v); {
	case a >= 100:
		decimals = 0
	case a >= 10:
		decimals = min(decimals, 1)
	}
	text := strconv.FormatFloat(v, 'f', decimals, 64)
	if strings.Contains(text, ".") {
		text = strings.TrimRight(strings.TrimRight(text, "0"), ".")
	}
	if text == "-0" {
		text = "0"
	}
	return text
}

// Kinds is every kind with its unit and display precision.
var Kinds = map[string]KindInfo{
	KindPower:           {KindPower, "W", 2},
	KindApparentPower:   {KindApparentPower, "VA", 2},
	KindReactivePower:   {KindReactivePower, "var", 2},
	KindPowerFactor:     {KindPowerFactor, "", 2},
	KindVoltage:         {KindVoltage, "V", 0},
	KindCurrent:         {KindCurrent, "A", 3},
	KindDcVoltage:       {KindDcVoltage, "V", 2},
	KindDcCurrent:       {KindDcCurrent, "A", 3},
	KindDcPower:         {KindDcPower, "W", 2},
	KindDcBusVoltage:    {KindDcBusVoltage, "V", 2},
	KindDcShuntVoltage:  {KindDcShuntVoltage, "mV", 2},
	KindTemperature:     {KindTemperature, "°C", 1},
	KindChipTemperature: {KindChipTemperature, "°C", 1},
	KindHumidity:        {KindHumidity, "%", 1},
	KindDewPoint:        {KindDewPoint, "°C", 1},
	KindCo2:             {KindCo2, "ppm", 0},
	KindPressure:        {KindPressure, "hPa", 1},
	KindIlluminance:     {KindIlluminance, "lx", 0},
	KindColorTemp:       {KindColorTemp, "K", 0},
	KindColorRed:        {KindColorRed, "%", 1},
	KindColorGreen:      {KindColorGreen, "%", 1},
	KindColorBlue:       {KindColorBlue, "%", 1},
	KindColorClear:      {KindColorClear, "%", 1},
	KindGasRatio:        {KindGasRatio, "", 2},
	KindLeak:            {KindLeak, "", 0},
	KindContact:         {KindContact, "", 0},
	KindBattery:         {KindBattery, "%", 0},
	KindBatteryVoltage:  {KindBatteryVoltage, "V", 2},
	KindRaw:             {KindRaw, "", 2},
	KindHeap:            {KindHeap, "kB", 0},
	KindBerryHeap:       {KindBerryHeap, "kB", 0},
	KindLoadAvg:         {KindLoadAvg, "%", 0},
	KindWifiSignal:      {KindWifiSignal, "dBm", 0},
	KindWifiLinkCount:   {KindWifiLinkCount, "", 0},
	KindMqttCount:       {KindMqttCount, "", 0},
}

// DiagnosticRetention is how long device health series (DiagnosticKinds) are kept, whatever the
// device's storage tiers (Storage.PruneValues).
const DiagnosticRetention = 24 * time.Hour

// diagnosticKinds are the device health kinds: the chip temperature (tele/SENSOR) and the
// tele/STATE values.
var diagnosticKinds = []string{
	KindChipTemperature, KindHeap, KindBerryHeap, KindLoadAvg, KindWifiSignal, KindWifiLinkCount, KindMqttCount,
}

// IsDiagnostic reports whether the kind is a device health value (chip temperature, heap, Wi-Fi,
// ...), not a measurement of the device's sensors.
func IsDiagnostic(kind string) bool {
	return slices.Contains(diagnosticKinds, kind)
}

// DiagnosticKinds lists the device health kinds, for queries.
func DiagnosticKinds() []string {
	return slices.Clone(diagnosticKinds)
}

// stateKinds are the fields of SourceState (event.TeleState.HealthReadings).
var stateKinds = map[string]string{
	"Heap":          KindHeap,
	"BerryHeap":     KindBerryHeap,
	"LoadAvg":       KindLoadAvg,
	"WifiSignal":    KindWifiSignal,
	"WifiLinkCount": KindWifiLinkCount,
	"MqttCount":     KindMqttCount,
}

// liveOnlyKinds are shown as live values only (tiles, dashboard, notifications): their series
// exist, but no history is stored (derived or rarely useful values: VA, var, cos φ, dew point,
// INA bus/shunt voltage, colour channels), and Storage.PruneValues deletes any stored before.
var liveOnlyKinds = map[string]bool{
	KindApparentPower:  true,
	KindReactivePower:  true,
	KindPowerFactor:    true,
	KindDewPoint:       true,
	KindDcBusVoltage:   true,
	KindDcShuntVoltage: true,
	KindColorRed:       true,
	KindColorGreen:     true,
	KindColorBlue:      true,
	KindColorClear:     true,
}

// IsLiveOnly reports whether series of the kind keep no history (see liveOnlyKinds).
func IsLiveOnly(kind string) bool {
	return liveOnlyKinds[kind]
}

// LiveOnlyKinds lists the live-only kinds, for queries.
func LiveOnlyKinds() []string {
	kinds := make([]string, 0, len(liveOnlyKinds))
	for k := range liveOnlyKinds {
		kinds = append(kinds, k)
	}
	return kinds
}

// energyKinds are the ENERGY (AC meter) fields with a kind of their own.
var energyKinds = map[string]string{
	"Power":         KindPower,
	"ApparentPower": KindApparentPower,
	"ReactivePower": KindReactivePower,
	"Factor":        KindPowerFactor,
	"Voltage":       KindVoltage,
	"Current":       KindCurrent,
}

// dcKinds are the Voltage/Current/Power fields of any non-ENERGY sensor (INA219, INA226, ...).
var dcKinds = map[string]string{
	"Voltage": KindDcVoltage,
	"Current": KindDcCurrent,
	"Power":   KindDcPower,
}

// fieldKinds match by field name, any source (Temperature of ESP32 is chip_temperature instead).
var fieldKinds = map[string]string{
	"Temperature":      KindTemperature,
	"Humidity":         KindHumidity,
	"DewPoint":         KindDewPoint,
	"CarbonDioxide":    KindCo2,
	"Pressure":         KindPressure,
	"Illuminance":      KindIlluminance,
	"ColorTemperature": KindColorTemp,
	"BusVoltage":       KindDcBusVoltage,
	"ShuntVoltage":     KindDcShuntVoltage,
	"Red":              KindColorRed,
	"Green":            KindColorGreen,
	"Blue":             KindColorBlue,
	"Clear":            KindColorClear,
	"Leak":             KindLeak,
	"Contact":          KindContact,
	"Battery":          KindBattery,
	"BatteryVoltage":   KindBatteryVoltage,
}

// energySkip are the ENERGY fields that aren't samples: counters (kWh totals, Wh since the previous
// message; Today/Yesterday stay in DeviceState / sensor_history) and import/export totals of
// bidirectional meters. TotalStartTime is a string, never in Raw anyway; listed for completeness.
var energySkip = map[string]bool{
	"Total":          true,
	"Today":          true,
	"Yesterday":      true,
	"Period":         true,
	"TotalStartTime": true,
	"ImportActive":   true, // kWh counters of bidirectional meters (SDM, DDS238, ...)
	"ExportActive":   true,
	"ImportReactive": true,
	"ExportReactive": true,
	"TotalReactive":  true,
}

// anySkip are fields skipped for any source.
var anySkip = map[string]bool{
	"Id": true, // I2C address / sensor id (INA219 "Id":40, ...), not a measurement
}

// baseField splits a trailing number off a field name: arrays in a payload become Field1, Field2,
// ... (multi-phase ENERGY "Voltage":[230,231] -> Voltage1, Voltage2; ANALOG Temperature1, ...).
// It returns the field unchanged when there is no such suffix (or the name is all digits).
func baseField(field string) string {
	base := strings.TrimRight(field, "0123456789")
	if base == "" {
		return field
	}
	return base
}

// SeriesKind returns the kind of a series from its source (sensor object name) and field; unknown
// fields are KindRaw.
//
// Numbered fields (Voltage1, Temperature2, ...) are matched by their base name when the base is a
// known field: for ENERGY any of its fields (multi-phase meters, every phase its own series of the
// same kind), elsewhere only the unambiguous quantities of fieldKinds (ANALOG Temperature1,
// Illuminance1, ...). Numbered Voltage/Current/Power of a non-ENERGY sensor stay raw: such arrays
// come from AC inputs (ANALOG CT, PZEM, ...), not from a DC monitor.
func SeriesKind(source, field string) string {
	if source == SourceMq && field == "Ratio" {
		return KindGasRatio
	}
	if source == SourceState {
		if kind, ok := stateKinds[field]; ok {
			return kind
		}
		return KindRaw
	}
	if source == SourceEnergy {
		if kind, ok := energyKinds[field]; ok {
			return kind
		}
		if kind, ok := energyKinds[baseField(field)]; ok {
			return kind
		}
	} else if kind, ok := dcKinds[field]; ok {
		return kind
	}

	kind, ok := fieldKinds[field]
	if !ok {
		kind, ok = fieldKinds[baseField(field)]
	}
	if !ok {
		return KindRaw
	}
	if kind == KindTemperature && source == SourceChip {
		return KindChipTemperature
	}
	return kind
}

// SkipSeriesField reports whether a field isn't a measurement and gets no series. This is the
// one skip list: ENERGY counters (Total, Today, Yesterday, Period, TotalStartTime, import/export
// totals; numbered per phase too, Today1, ...) and the Id of any sensor.
func SkipSeriesField(source, field string) bool {
	if anySkip[field] {
		return true
	}
	if source == SourceEnergy {
		return energySkip[field] || energySkip[baseField(field)]
	}
	return false
}
