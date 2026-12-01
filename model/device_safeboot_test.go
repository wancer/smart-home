package model

import "testing"

func TestInSafeboot(t *testing.T) {
	cases := []struct {
		platform, version string
		want              bool
	}{
		{PlatformTasmota, "14.3.0(release-safeboot)", true},
		{PlatformTasmota, "14.3.0(safeboot)", true},
		{"", "15.0.1(85cff52-safeboot)", true},
		{PlatformTasmota, "14.3.0(release-tasmota32)", false},
		{PlatformTasmota, "", false},
		{PlatformEsphome, "2026.11.0(safeboot)", false},
	}
	for _, c := range cases {
		d := &Device{Platform: c.platform, FirmwareVersion: c.version}
		if got := d.InSafeboot(); got != c.want {
			t.Errorf("InSafeboot(%q, %q) = %v, want %v", c.platform, c.version, got, c.want)
		}
	}
}
