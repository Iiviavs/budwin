package optimizer

import (
	"errors"
	"fmt"
	"sync"
)

type boostSnapshot struct {
	Version     int
	PowerGUID   string
	TimerActive bool
	PID         int32
	CreatedAt   int64
	Priority    uint32
}
type boostBackend interface {
	Capture(int32) (boostSnapshot, error)
	Apply(boostSnapshot) error
	Restore(boostSnapshot, bool) error
	Load() (*boostSnapshot, error)
	Save(boostSnapshot) error
	Clear() error
}
type boostSession struct {
	mu         sync.Mutex
	backend    boostBackend
	snapshot   *boostSnapshot
	active     bool
	recovering bool
	lastError  string
}

func (s *boostSession) enable(pid int32) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active {
		return nil
	}
	if s.snapshot != nil {
		return errors.New("restore the pending Game Boost session first")
	}
	saved, err := s.backend.Load()
	if err != nil {
		return s.fail(err)
	}
	if saved != nil {
		s.snapshot = saved
		s.recovering = true
		return s.fail(errors.New("previous Game Boost session needs recovery"))
	}
	state, err := s.backend.Capture(pid)
	if err != nil {
		return s.fail(err)
	}
	// Journal before any mutation. If a write fails, Windows is untouched.
	if err = s.backend.Save(state); err != nil {
		return s.fail(err)
	}
	s.snapshot = &state
	if err = s.backend.Apply(state); err != nil {
		rollback := s.restoreLocked(false)
		return s.fail(errors.Join(fmt.Errorf("Game Boost failed: %w", err), rollback))
	}
	s.active = true
	s.lastError = ""
	return nil
}
func (s *boostSession) fail(err error) error {
	s.lastError = err.Error()
	return err
}
func (s *boostSession) restoreLocked(recovery bool) error {
	if s.snapshot == nil {
		return nil
	}
	s.active = false
	if err := s.backend.Restore(*s.snapshot, recovery || s.recovering); err != nil {
		return s.fail(err)
	}
	if err := s.backend.Clear(); err != nil {
		return s.fail(err)
	}
	s.snapshot = nil
	s.recovering = false
	s.lastError = ""
	return nil
}
func (s *boostSession) disable() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.restoreLocked(false)
}
func (s *boostSession) recover() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, err := s.backend.Load()
	if err != nil {
		return s.fail(err)
	}
	s.snapshot = state
	s.recovering = state != nil
	return s.restoreLocked(true)
}
