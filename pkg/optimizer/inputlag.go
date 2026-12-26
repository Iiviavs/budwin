package optimizer

import (
	"sync"
	"syscall"
)

var (
	winmmDLL        = syscall.NewLazyDLL("winmm.dll")
	timeBeginPeriod = winmmDLL.NewProc("timeBeginPeriod")
	timeEndPeriod   = winmmDLL.NewProc("timeEndPeriod")
	user32DLL       = syscall.NewLazyDLL("user32.dll")
	timerMu         sync.Mutex
	timerActive     bool
)

// Own exactly one timer request; repeated enables must not leak references.
func EnableHighPrecisionTimer() bool {
	timerMu.Lock()
	defer timerMu.Unlock()
	if timerActive {
		return true
	}
	r, _, _ := timeBeginPeriod.Call(1)
	if r != 0 {
		return false
	}
	timerActive = true
	return true
}
func DisableHighPrecisionTimer() bool {
	timerMu.Lock()
	defer timerMu.Unlock()
	if !timerActive {
		return true
	}
	r, _, _ := timeEndPeriod.Call(1)
	if r != 0 {
		return false
	}
	timerActive = false
	return true
}
func IsTimerActive() bool {
	timerMu.Lock()
	defer timerMu.Unlock()
	return timerActive
}

// Permanent mouse/DVR tweaks have no rollback and are no longer applied.
func OptimizeMouseRawInput() bool { return false }
func DisableGameDVR() bool        { return false }
func SetUserTimerRequest(enable bool) bool {
	gameSession.mu.Lock()
	defer gameSession.mu.Unlock()
	if gameSession.snapshot != nil {
		return false
	}
	if enable {
		return EnableHighPrecisionTimer()
	}
	return DisableHighPrecisionTimer()
}
func OptimizeInputLatency() bool { return SetUserTimerRequest(true) }
