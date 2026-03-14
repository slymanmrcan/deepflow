package pomodoro

import (
	"fmt"
	"sync"
	"time"

	"github.com/user/deepflow/internal/notifications"
)

type State string

const (
	StateIdle       State = "idle"
	StateWork       State = "work"
	StateShortBreak State = "short_break"
	StateLongBreak  State = "long_break"
)

type Status struct {
	State             State         `json:"state"`
	Remaining         time.Duration `json:"remaining"` // In nanoseconds
	Original          time.Duration `json:"original"`
	SessionsCompleted int           `json:"sessions_completed"`
}

type Service struct {
	mu                sync.RWMutex
	State             State
	Remaining         time.Duration
	Original          time.Duration
	SessionsCompleted int
	stop              chan struct{}
}

var (
	WorkDuration       = 25 * time.Minute
	ShortBreakDuration = 5 * time.Minute
	LongBreakDuration  = 15 * time.Minute
	SessionsBeforeLong = 4
)

func NewService() *Service {
	return &Service{
		State:             StateIdle,
		SessionsCompleted: 0,
		stop:              make(chan struct{}),
	}
}

func (s *Service) GetStatus() Status {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return Status{
		State:             s.State,
		Remaining:         s.Remaining,
		Original:          s.Original,
		SessionsCompleted: s.SessionsCompleted,
	}
}

func (s *Service) Start(state State) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// If already running, stop first
	if s.State != StateIdle {
		s.stopTimer()
	}

	var duration time.Duration
	switch state {
	case StateWork:
		duration = WorkDuration
	case StateShortBreak:
		duration = ShortBreakDuration
	case StateLongBreak:
		duration = LongBreakDuration
	default:
		return fmt.Errorf("invalid state: %s", state)
	}

	s.State = state
	s.Original = duration
	s.Remaining = duration
	s.stop = make(chan struct{})

	go s.runTimer()

	return nil
}

func (s *Service) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopTimer()
	s.State = StateIdle
	s.Remaining = 0
}

// stopTimer assumes lock is held
func (s *Service) stopTimer() {
	select {
	case <-s.stop:
		// already closed
	default:
		close(s.stop)
	}
}

func (s *Service) runTimer() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.stop:
			return
		case <-ticker.C:
			s.mu.Lock()
			s.Remaining -= 1 * time.Second
			if s.Remaining <= 0 {
				s.onComplete()
				s.stopTimer()
				s.mu.Unlock()
				return
			}
			s.mu.Unlock()
		}
	}
}

func (s *Service) onComplete() {
	// Send notification
	var title, msg string
	switch s.State {
	case StateWork:
		s.SessionsCompleted++
		title = "Work Session Complete!"
		if s.SessionsCompleted%SessionsBeforeLong == 0 {
			msg = "Time for a Long Break! You've earned it."
		} else {
			msg = "Time for a short break."
		}
	case StateShortBreak, StateLongBreak:
		title = "Break Over!"
		msg = "Ready to get back to work?"
	}

	go notifications.SendNotification(title, msg)
	s.State = StateIdle
}
