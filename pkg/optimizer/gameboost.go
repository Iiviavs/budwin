package optimizer

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/shirou/gopsutil/v3/process"
	"golang.org/x/sys/windows"
)

var (
	getForegroundWnd   = user32DLL.NewProc("GetForegroundWindow")
	getWndThreadProcId = user32DLL.NewProc("GetWindowThreadProcessId")
)

type GameBoostResult struct {
	Active         bool    `json:"active"`
	FreedRamMb     float64 `json:"freedRamMb"`
	TimerActive    bool    `json:"timerActive"`
	PowerPlan      string  `json:"powerPlan"`
	Error          string  `json:"error"`
	RestorePending bool    `json:"restorePending"`
}

var gameSession = boostSession{backend: windowsBoostBackend{}}

type windowsBoostBackend struct{}

// Do not flush other processes' working sets or mislabel RSS changes as standby
// memory reclaimed. The legacy API is a no-op until a measured tool exists.
func PurgeStandbyRAM() float64 { return 0 }

func foregroundGamePID() int32 {
	wnd, _, _ := getForegroundWnd.Call()
	if wnd == 0 {
		return 0
	}
	var pid uint32
	getWndThreadProcId.Call(wnd, uintptr(unsafe.Pointer(&pid)))
	p, err := process.NewProcess(int32(pid))
	if err != nil {
		return 0
	}
	name, err := p.Name()
	if err != nil {
		return 0
	}
	if _, known := knownGameExecutables[strings.ToLower(name)]; !known {
		return 0
	}
	return int32(pid)
}
func boostProcess(pid int32) (windows.Handle, int64, error) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_INFORMATION|windows.PROCESS_SET_INFORMATION, false, uint32(pid))
	if err != nil {
		return 0, 0, err
	}
	var created, exited, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(h, &created, &exited, &kernel, &user); err != nil {
		windows.CloseHandle(h)
		return 0, 0, err
	}
	return h, created.Nanoseconds(), nil
}
func (windowsBoostBackend) Capture(pid int32) (boostSnapshot, error) {
	guid, err := activePowerGUID()
	if err != nil {
		return boostSnapshot{}, err
	}
	state := boostSnapshot{Version: 1, PowerGUID: guid, TimerActive: IsTimerActive(), PID: pid}
	if pid != 0 {
		h, created, err := boostProcess(pid)
		if err != nil {
			return state, err
		}
		defer windows.CloseHandle(h)
		priority, err := windows.GetPriorityClass(h)
		if err != nil {
			return state, err
		}
		state.CreatedAt, state.Priority = created, priority
	}
	return state, nil
}
func (windowsBoostBackend) Apply(state boostSnapshot) error {
	if err := activatePowerGUID("{" + GuidHighPerformance + "}"); err != nil {
		return err
	}
	if !EnableHighPrecisionTimer() {
		return errors.New("timer request failed")
	}
	if state.PID != 0 {
		return setSavedProcessPriority(state, windows.HIGH_PRIORITY_CLASS, false)
	}
	return nil
}
func setSavedProcessPriority(state boostSnapshot, priority uint32, restoring bool) error {
	h, created, err := boostProcess(state.PID)
	if restoring && errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
		return nil
	} // Game exited.
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	if created != state.CreatedAt {
		if restoring {
			return nil
		} // PID reused: never modify the replacement.
		return errors.New("game process changed before boost was applied")
	}
	var exitCode uint32
	if err := windows.GetExitCodeProcess(h, &exitCode); err != nil {
		return err
	}
	if exitCode != 259 {
		if restoring {
			return nil
		}
		return errors.New("game already exited")
	}
	if err := windows.SetPriorityClass(h, priority); err != nil {
		return err
	}
	actual, err := windows.GetPriorityClass(h)
	if err != nil {
		return err
	}
	if actual != priority {
		return errors.New("game priority change could not be verified")
	}
	return nil
}
func (windowsBoostBackend) Restore(state boostSnapshot, recovery bool) error {
	var errs []error
	if err := activatePowerGUID(state.PowerGUID); err != nil {
		errs = append(errs, fmt.Errorf("restore power plan: %w", err))
	}
	// Requests owned by a previous process ended with that process. Do not
	// recreate them during crash recovery.
	if !recovery {
		ok := DisableHighPrecisionTimer
		if state.TimerActive {
			ok = EnableHighPrecisionTimer
		}
		if !ok() {
			errs = append(errs, errors.New("restore timer request failed"))
		}
	}
	if state.PID != 0 {
		if err := setSavedProcessPriority(state, state.Priority, true); err != nil {
			errs = append(errs, fmt.Errorf("restore game priority: %w", err))
		}
	}
	return errors.Join(errs...)
}
func boostJournalPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "budwin", "boost-session.json"), nil
}
func (windowsBoostBackend) Load() (*boostSnapshot, error) {
	path, err := boostJournalPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var state boostSnapshot
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, err
	}
	if state.Version != 1 {
		return nil, errors.New("unsupported Game Boost recovery data")
	}
	if _, err := windows.GUIDFromString(state.PowerGUID); err != nil {
		return nil, err
	}
	if state.PID < 0 || (state.PID != 0 && (state.CreatedAt == 0 || !validPriority(state.Priority))) {
		return nil, errors.New("invalid Game Boost process recovery data")
	}
	return &state, nil
}
func validPriority(value uint32) bool {
	switch value {
	case windows.IDLE_PRIORITY_CLASS, windows.BELOW_NORMAL_PRIORITY_CLASS, windows.NORMAL_PRIORITY_CLASS, windows.ABOVE_NORMAL_PRIORITY_CLASS, windows.HIGH_PRIORITY_CLASS, windows.REALTIME_PRIORITY_CLASS:
		return true
	}
	return false
}
func (windowsBoostBackend) Save(state boostSnapshot) error {
	path, err := boostJournalPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	// A complete, flushed temporary journal is renamed into place before Apply.
	f, err := os.CreateTemp(filepath.Dir(path), "boost-session-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	from, err := windows.UTF16PtrFromString(f.Name())
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	// Write through the move and refuse to overwrite any existing recovery data.
	return windows.MoveFileEx(from, to, windows.MOVEFILE_WRITE_THROUGH)
}
func (windowsBoostBackend) Clear() error {
	path, err := boostJournalPath()
	if err != nil {
		return err
	}
	err = os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
func boostResult(err error) GameBoostResult {
	gameSession.mu.Lock()
	defer gameSession.mu.Unlock()
	result := GameBoostResult{Active: gameSession.active, TimerActive: IsTimerActive(), PowerPlan: GetActivePowerPlan(), RestorePending: gameSession.snapshot != nil && !gameSession.active, Error: gameSession.lastError}
	if err != nil {
		result.Error = err.Error()
	}
	return result
}
func EnableGameBoost() GameBoostResult                { return enableGameBoostForPID(foregroundGamePID()) }
func enableGameBoostForPID(pid int32) GameBoostResult { return boostResult(gameSession.enable(pid)) }
func DisableGameBoost() GameBoostResult               { return boostResult(gameSession.disable()) }
func IsGameBoostActive() bool {
	gameSession.mu.Lock()
	defer gameSession.mu.Unlock()
	return gameSession.active
}
func RecoverGameBoost() error { return gameSession.recover() }
func ShutdownGameBoost() error {
	err := gameSession.disable()
	if !DisableHighPrecisionTimer() {
		err = errors.Join(err, errors.New("release timer request failed"))
	}
	return err
}

// Compile-time assertion keeps the native backend aligned with tested sessions.
var _ boostBackend = windowsBoostBackend{}

func GetGameBoostStatus() GameBoostResult { return boostResult(nil) }
