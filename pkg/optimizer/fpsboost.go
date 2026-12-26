package optimizer

import (
	"golang.org/x/sys/windows/registry"
	"strings"
)

type FpsTweakStatus struct {
	UltimatePowerPlanActive *bool  `json:"ultimatePowerPlanActive"`
	GameDvrDisabled         *bool  `json:"gameDvrDisabled"`
	CpuCoreParkingDisabled  *bool  `json:"cpuCoreParkingDisabled"`
	HighPriorityQueueActive *bool  `json:"highPriorityQueueActive"`
	GpuSchedulingUnlocked   *bool  `json:"gpuSchedulingUnlocked"`
	Error                   string `json:"error"`
}

// The old bundle changed permanent settings, ignored failures, then reported
// every feature enabled. Keep it read-only until each tweak has a rollback.
func ApplyUltimateFpsBoost() FpsTweakStatus {
	status := GetFpsOptimizationStatus()
	status.Error = "The FPS tweak bundle is disabled. Use reversible Game Boost; no settings were changed."
	return status
}
func GetFpsOptimizationStatus() FpsTweakStatus {
	var status FpsTweakStatus
	if plan, err := activePowerGUID(); err == nil {
		ultimate := strings.EqualFold(plan, "{e9a42b02-d5df-448d-aa00-03f14749eb61}")
		status.UltimatePowerPlanActive = &ultimate
		acMin, e1 := readPowerIndex(plan, "{0cc5b647-c1df-4637-891a-dec35c318583}", true)
		dcMin, e2 := readPowerIndex(plan, "{0cc5b647-c1df-4637-891a-dec35c318583}", false)
		if e1 == nil && e2 == nil {
			disabled := acMin == 100 && dcMin == 100
			status.CpuCoreParkingDisabled = &disabled
		}
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, `System\GameConfigStore`, registry.QUERY_VALUE)
	if err == nil {
		defer k.Close()
		if value, _, err := k.GetIntegerValue("GameDVR_Enabled"); err == nil {
			disabled := value == 0
			status.GameDvrDisabled = &disabled
		}
	}
	// Scheduling and hardware GPU scheduling have not been queried.
	return status
}
