package optimizer

import (
	"fmt"
	"golang.org/x/sys/windows/registry"
)

type AudioLatencyStatus struct {
	IsOptimized      bool     `json:"isOptimized"`
	BufferLatencyMs  *float64 `json:"bufferLatencyMs"`
	MmcssPriority    string   `json:"mmcssPriority"`
	ExclusiveMode    *bool    `json:"exclusiveMode"`
	SystemResponsive *int     `json:"systemResponsive"`
	Error            string   `json:"error"`
}

const audioTaskPath = `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Multimedia\SystemProfile\Tasks\Audio`

// This changes a scheduling preference only. It neither measures a WASAPI
// buffer nor opens an exclusive audio stream.
func OptimizeAudioLatency() AudioLatencyStatus {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, audioTaskPath, registry.SET_VALUE)
	if err == nil {
		err = k.SetStringValue("Scheduling Category", "High")
		k.Close()
	}
	status := GetAudioLatencyStatus()
	if err != nil {
		status.Error = fmt.Sprintf("Audio scheduling was not applied: %v", err)
	}
	return status
}
func GetAudioLatencyStatus() AudioLatencyStatus {
	status := AudioLatencyStatus{MmcssPriority: "Unavailable"}
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, audioTaskPath, registry.QUERY_VALUE)
	if err != nil {
		status.Error = err.Error()
		return status
	}
	defer k.Close()
	category, _, err := k.GetStringValue("Scheduling Category")
	if err != nil {
		status.Error = err.Error()
		return status
	}
	status.MmcssPriority = category
	status.IsOptimized = category == "High"
	return status
}
