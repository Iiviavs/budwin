package optimizer

type SilentModeStatus struct {
	IsSilentModeActive bool     `json:"isSilentModeActive"`
	EstimatedFanDb     *string  `json:"estimatedFanDb"`
	CpuTempReductionC  *float64 `json:"cpuTempReductionC"`
	ProfileName        string   `json:"profileName"`
	Error              string   `json:"error"`
}

// No fan or CPU-temperature sensor backs the previous claims. Disable this
// permanent power-plan mutation until a reversible, measurable profile exists.
func ToggleScreenShareSilentMode(enable bool) SilentModeStatus {
	status := GetSilentModeStatus()
	status.Error = "Quiet mode is unavailable. No fan or temperature improvement has been measured; no settings were changed."
	return status
}
func GetSilentModeStatus() SilentModeStatus {
	return SilentModeStatus{ProfileName: "Unavailable"}
}
