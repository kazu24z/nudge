package scheduler

import (
	"context"
	"regexp"
	"strconv"
	"sync"
	"time"

	"github.com/kazu24z/nudge/internal/config"
)

// FireFunc is called when a reminder fires.
type FireFunc func(reminder config.Reminder)

// nowFunc returns the current time. Injectable for testing.
type nowFunc func() time.Time

// Scheduler manages reminder timers based on config.
type Scheduler struct {
	mu     sync.Mutex
	cfg    *config.Config
	fire   FireFunc
	now    nowFunc
	cancel context.CancelFunc
}

// New creates a Scheduler using wall-clock time.
func New(cfg *config.Config, fire FireFunc) *Scheduler {
	return newWithClock(cfg, fire, time.Now)
}

// newWithClock creates a Scheduler with a custom clock (for testing).
func newWithClock(cfg *config.Config, fire FireFunc, now nowFunc) *Scheduler {
	return &Scheduler{
		cfg:  cfg,
		fire: fire,
		now:  now,
	}
}

// Start launches the scheduler. It blocks until ctx is cancelled.
func (s *Scheduler) Start(ctx context.Context) {
	innerCtx, innerCancel := context.WithCancel(ctx)
	s.mu.Lock()
	s.cancel = innerCancel
	reminders := s.cfg.Reminders
	paused := s.cfg.Paused
	s.mu.Unlock()

	if paused {
		<-innerCtx.Done()
		return
	}

	var wg sync.WaitGroup
	for _, r := range reminders {
		r := r
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.runReminder(innerCtx, r)
		}()
	}

	<-innerCtx.Done()
	wg.Wait()
}

// Reload updates the config and restarts internal timers.
func (s *Scheduler) Reload(cfg *config.Config) {
	s.mu.Lock()
	cancel := s.cancel
	s.cfg = cfg
	s.mu.Unlock()

	if cancel != nil {
		cancel()
	}
}

// nextAlignedTime returns the next clock-aligned time for the given interval.
// For example, if now is 18:37 and interval is 1h, it returns 19:00.
// If now is exactly on a boundary (e.g. 18:00 with 1h), it returns the next boundary (19:00).
func nextAlignedTime(now time.Time, interval time.Duration) time.Time {
	nowNano := now.UnixNano()
	intervalNano := interval.Nanoseconds()
	next := time.Unix(0, ((nowNano/intervalNano)+1)*intervalNano)
	return next
}

// runReminder runs a single reminder loop until ctx is cancelled.
// It first waits until the next clock-aligned time, then fires on each interval.
func (s *Scheduler) runReminder(ctx context.Context, r config.Reminder) {
	now := s.now()
	next := nextAlignedTime(now, r.Interval)
	delay := next.Sub(now)

	initialTimer := time.NewTimer(delay)
	defer initialTimer.Stop()

	select {
	case <-ctx.Done():
		return
	case <-initialTimer.C:
	}

	ticker := time.NewTicker(r.Interval)
	defer ticker.Stop()

	// Fire once at the first aligned time, then continue on each tick.
	s.tryFire(r)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.tryFire(r)
		}
	}
}

// tryFire fires the reminder if the scheduler is not paused and the time is active.
func (s *Scheduler) tryFire(r config.Reminder) {
	s.mu.Lock()
	paused := s.cfg.Paused
	now := s.now()
	s.mu.Unlock()

	if paused {
		return
	}
	if isActiveAt(r, now) {
		s.fire(r)
	}
}

// activeHoursPattern matches "HH:MM-HH:MM".
var activeHoursPattern = regexp.MustCompile(`^(\d{2}):(\d{2})-(\d{2}):(\d{2})$`)

// isActiveAt reports whether the reminder should fire at the given time.
func isActiveAt(r config.Reminder, at time.Time) bool {
	// Check day-of-week filter
	if r.Days != "" {
		days, err := config.ParseDays(r.Days)
		if err != nil {
			// fail-open: invalid days format, treat as every day
		} else {
			weekday := at.Weekday()
			found := false
			for _, d := range days {
				if d == weekday {
					found = true
					break
				}
			}
			if !found {
				return false
			}
		}
	}

	if r.ActiveHours == "" {
		return true
	}

	m := activeHoursPattern.FindStringSubmatch(r.ActiveHours)
	if m == nil {
		// Invalid format: fail-open (treat as always active)
		return true
	}

	startH, _ := strconv.Atoi(m[1])
	startM, _ := strconv.Atoi(m[2])
	endH, _ := strconv.Atoi(m[3])
	endM, _ := strconv.Atoi(m[4])

	nowMins := at.Hour()*60 + at.Minute()
	startMins := startH*60 + startM
	endMins := endH*60 + endM

	return nowMins >= startMins && nowMins <= endMins
}
