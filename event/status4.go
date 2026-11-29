package event

// Status4 is the STATUS4 reply: program, flash and memory sizes (kB). Only the fields in use
// are parsed; ESP32-only fields (StackLowMark, PSRAM) are nil on an ESP8266.
type Status4 struct {
	StatusMEM *MemoryInfo `json:"StatusMEM"`
}

type MemoryInfo struct {
	ProgramSize      *float64 `json:"ProgramSize"`      // firmware image size
	Free             *float64 `json:"Free"`             // free program space (room for an OTA image)
	Heap             *float64 `json:"Heap"`             // free heap
	StackLowMark     *float64 `json:"StackLowMark"`     // ESP32: the lowest free stack seen since boot
	PsrMax           *float64 `json:"PsrMax"`           // ESP32: PSRAM size
	PsrFree          *float64 `json:"PsrFree"`          // ESP32: free PSRAM
	ProgramFlashSize *float64 `json:"ProgramFlashSize"` // flash size the firmware was built for
	FlashSize        *float64 `json:"FlashSize"`        // real flash size
	FlashChipId      *string  `json:"FlashChipId"`
	FlashFrequency   *float64 `json:"FlashFrequency"` // MHz
}
