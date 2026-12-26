package optimizer

import (
	"errors"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"
)

type fakeBoost struct {
	state                                       boostSnapshot
	saved                                       *boostSnapshot
	calls                                       []string
	failSave, failApply, failRestore, failClear bool
	recovery                                    bool
}

func (f *fakeBoost) Capture(pid int32) (boostSnapshot, error) {
	f.calls = append(f.calls, "capture")
	return f.state, nil
}
func (f *fakeBoost) Apply(state boostSnapshot) error {
	f.calls = append(f.calls, "apply")
	if f.failApply {
		return errors.New("apply")
	}
	return nil
}
func (f *fakeBoost) Restore(state boostSnapshot, recovery bool) error {
	f.calls = append(f.calls, "restore")
	f.recovery = recovery
	if state != f.state {
		return errors.New("wrong snapshot")
	}
	if f.failRestore {
		return errors.New("restore")
	}
	return nil
}
func (f *fakeBoost) Load() (*boostSnapshot, error) { return f.saved, nil }
func (f *fakeBoost) Save(state boostSnapshot) error {
	f.calls = append(f.calls, "save")
	if f.failSave {
		return errors.New("save")
	}
	f.saved = &state
	return nil
}
func (f *fakeBoost) Clear() error {
	f.calls = append(f.calls, "clear")
	if f.failClear {
		return errors.New("clear")
	}
	f.saved = nil
	return nil
}
func fakeSession() (*boostSession, *fakeBoost) {
	f := &fakeBoost{state: boostSnapshot{Version: 1, PowerGUID: "custom-plan", TimerActive: true, PID: 42, CreatedAt: 123, Priority: 0x4000}}
	return &boostSession{backend: f}, f
}
func TestBoostJournalsBeforeApplyAndRestoresOriginalState(t *testing.T) {
	s, f := fakeSession()
	if err := s.enable(42); err != nil {
		t.Fatal(err)
	}
	if err := s.enable(42); err != nil {
		t.Fatal(err)
	}
	if !s.active {
		t.Fatal("boost not active")
	}
	if err := s.disable(); err != nil {
		t.Fatal(err)
	}
	if s.active || s.snapshot != nil || f.saved != nil {
		t.Fatal("session not cleared")
	}
	want := []string{"capture", "save", "apply", "restore", "clear"}
	if !reflect.DeepEqual(f.calls, want) {
		t.Fatalf("calls %v, want %v", f.calls, want)
	}
}
func TestBoostDoesNotMutateWhenJournalFails(t *testing.T) {
	s, f := fakeSession()
	f.failSave = true
	if s.enable(42) == nil {
		t.Fatal("expected save failure")
	}
	if !reflect.DeepEqual(f.calls, []string{"capture", "save"}) || s.active {
		t.Fatal(f.calls)
	}
}
func TestBoostRollsBackPartialApply(t *testing.T) {
	s, f := fakeSession()
	f.failApply = true
	if s.enable(42) == nil {
		t.Fatal("expected apply failure")
	}
	if s.active || s.snapshot != nil || f.saved != nil {
		t.Fatal("rollback did not finish")
	}
	if !reflect.DeepEqual(f.calls, []string{"capture", "save", "apply", "restore", "clear"}) {
		t.Fatal(f.calls)
	}
}
func TestBoostKeepsJournalUntilRestoreSucceeds(t *testing.T) {
	s, f := fakeSession()
	if err := s.enable(42); err != nil {
		t.Fatal(err)
	}
	f.failRestore = true
	if s.disable() == nil || f.saved == nil || s.snapshot == nil {
		t.Fatal("failed restore lost recovery data")
	}
	f.failRestore = false
	if err := s.disable(); err != nil {
		t.Fatal(err)
	}
	if f.saved != nil {
		t.Fatal("successful retry did not clear journal")
	}
}
func TestBoostFailedRollbackBlocksAnotherEnable(t *testing.T) {
	s, f := fakeSession()
	f.failApply = true
	f.failRestore = true
	if s.enable(42) == nil {
		t.Fatal("expected failure")
	}
	if s.active || s.snapshot == nil {
		t.Fatal("must expose pending restoration")
	}
	before := len(f.calls)
	if s.enable(42) == nil || len(f.calls) != before {
		t.Fatal("must restore before enabling again")
	}
}
func TestBoostCrashRecoveryRestoresSavedState(t *testing.T) {
	s, f := fakeSession()
	f.saved = &f.state
	if err := s.recover(); err != nil {
		t.Fatal(err)
	}
	if !f.recovery || f.saved != nil || s.snapshot != nil {
		t.Fatal("recovery did not finish")
	}
}
func TestBoostDoesNotOverwriteUnrecoveredJournal(t *testing.T) {
	s, f := fakeSession()
	f.saved = &f.state
	if s.enable(42) == nil || len(f.calls) != 0 {
		t.Fatal("existing recovery state overwritten")
	}
}
func TestBoostRetainsSnapshotWhenJournalCannotBeCleared(t *testing.T) {
	s, f := fakeSession()
	if err := s.enable(42); err != nil {
		t.Fatal(err)
	}
	f.failClear = true
	if s.disable() == nil || s.active || s.snapshot == nil {
		t.Fatal("journal cleanup must be retryable")
	}
	f.failClear = false
	if err := s.disable(); err != nil {
		t.Fatal(err)
	}
}
func TestBenchmarkDoesNotInventStability(t *testing.T) {
	start := time.Now().Add(-10 * time.Second)
	b := BenchmarkEngine{startTime: start, stoppedAt: start.Add(5 * time.Second), cpuSamples: []float64{40, 98}, ramSamples: []float64{50}, gpuSamples: []uint32{20, 60}}
	summary := b.getSummaryLocked()
	if summary.StabilityScore != nil {
		t.Fatal("stability must be unmeasured")
	}
	if summary.DurationSeconds != 5 || summary.AvgCpuPercent != 69 || summary.AvgRamPercent != 50 || summary.AvgGpuLoad != 40 {
		t.Fatalf("incorrect telemetry summary: %+v", summary)
	}
}
func TestUnsupportedTweaksReportNoMeasuredBenefit(t *testing.T) {
	audio := GetAudioLatencyStatus()
	if audio.BufferLatencyMs != nil || audio.ExclusiveMode != nil {
		t.Fatal("audio measurements invented")
	}
	fps := ApplyUltimateFpsBoost()
	if fps.Error == "" || fps.GpuSchedulingUnlocked != nil || fps.HighPriorityQueueActive != nil {
		t.Fatal("unsupported FPS bundle reported success")
	}
	quiet := ToggleScreenShareSilentMode(true)
	if quiet.Error == "" || quiet.IsSilentModeActive || quiet.CpuTempReductionC != nil || quiet.EstimatedFanDb != nil {
		t.Fatal("quiet mode invented a result")
	}
	if SetMultiMonitorSettings(MultiMonitorSettings{DimSecondaryMonitors: true}).DimSecondaryMonitors {
		t.Fatal("unimplemented dimming reported active")
	}
}

func TestRecoveryJournalRoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	backend := windowsBoostBackend{}
	state := boostSnapshot{Version: 1, PowerGUID: "{381b4222-f694-41f0-9685-ff5bb260df2e}", TimerActive: true, PID: 42, CreatedAt: 123, Priority: 0x4000}
	if err := backend.Save(state); err != nil {
		t.Fatal(err)
	}
	loaded, err := backend.Load()
	if err != nil || loaded == nil || *loaded != state {
		t.Fatalf("journal round trip: %+v %v", loaded, err)
	}
	if err := backend.Save(state); err == nil {
		t.Fatal("existing recovery journal was overwritten")
	}
	if err := backend.Clear(); err != nil {
		t.Fatal(err)
	}
	if loaded, err := backend.Load(); err != nil || loaded != nil {
		t.Fatalf("cleared journal: %+v %v", loaded, err)
	}
	path := filepath.Join(dir, "budwin", "boost-session.json")
	if err := os.WriteFile(path, []byte("{invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := backend.Load(); err == nil {
		t.Fatal("corrupt journal accepted")
	}
}

func TestConcurrentBoostEnablesOnlyApplyOnce(t *testing.T) {
	s, f := fakeSession()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := s.enable(42); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if !reflect.DeepEqual(f.calls, []string{"capture", "save", "apply"}) {
		t.Fatal(f.calls)
	}
}
func TestRecoveryRetryDoesNotRecreateDeadProcessTimerRequest(t *testing.T) {
	s, f := fakeSession()
	f.saved = &f.state
	f.failRestore = true
	if s.recover() == nil {
		t.Fatal("expected recovery failure")
	}
	f.failRestore = false
	if err := s.disable(); err != nil {
		t.Fatal(err)
	}
	if !f.recovery {
		t.Fatal("retry lost crash-recovery semantics")
	}
}
func TestPriorityRestoreRejectsReusedPIDWithoutChangingProcess(t *testing.T) {
	h, created, err := boostProcess(int32(os.Getpid()))
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(h)
	before, err := windows.GetPriorityClass(h)
	if err != nil {
		t.Fatal(err)
	}
	state := boostSnapshot{PID: int32(os.Getpid()), CreatedAt: created + 1, Priority: windows.HIGH_PRIORITY_CLASS}
	if err := setSavedProcessPriority(state, state.Priority, true); err != nil {
		t.Fatal(err)
	}
	after, err := windows.GetPriorityClass(h)
	if err != nil || before != after {
		t.Fatal("reused PID was modified", err)
	}
}
