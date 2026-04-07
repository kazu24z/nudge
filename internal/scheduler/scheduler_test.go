package scheduler

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/kazu24z/nudge/internal/config"
)

// --- isActiveAt tests ---

func TestIsActiveAt_EmptyAlwaysActive(t *testing.T) {
	r := config.Reminder{ActiveHours: ""}
	if !isActiveAt(r, time.Now()) {
		t.Error("empty active_hours should always be active")
	}
}

func TestIsActiveAt_WithinRange(t *testing.T) {
	r := config.Reminder{ActiveHours: "09:00-18:00"}
	at := time.Date(2024, 1, 1, 12, 0, 0, 0, time.Local)
	if !isActiveAt(r, at) {
		t.Error("12:00 should be active within 09:00-18:00")
	}
}

func TestIsActiveAt_BeforeRange(t *testing.T) {
	r := config.Reminder{ActiveHours: "09:00-18:00"}
	at := time.Date(2024, 1, 1, 8, 59, 0, 0, time.Local)
	if isActiveAt(r, at) {
		t.Error("08:59 should NOT be active for 09:00-18:00")
	}
}

func TestIsActiveAt_AfterRange(t *testing.T) {
	r := config.Reminder{ActiveHours: "09:00-18:00"}
	at := time.Date(2024, 1, 1, 18, 1, 0, 0, time.Local)
	if isActiveAt(r, at) {
		t.Error("18:01 should NOT be active for 09:00-18:00")
	}
}

func TestIsActiveAt_AtStartBoundary(t *testing.T) {
	r := config.Reminder{ActiveHours: "09:00-18:00"}
	at := time.Date(2024, 1, 1, 9, 0, 0, 0, time.Local)
	if !isActiveAt(r, at) {
		t.Error("09:00 should be active (start boundary inclusive)")
	}
}

func TestIsActiveAt_AtEndBoundary(t *testing.T) {
	r := config.Reminder{ActiveHours: "09:00-18:00"}
	at := time.Date(2024, 1, 1, 18, 0, 0, 0, time.Local)
	if !isActiveAt(r, at) {
		t.Error("18:00 should be active (end boundary inclusive)")
	}
}

func TestIsActiveAt_InvalidFormat(t *testing.T) {
	r := config.Reminder{ActiveHours: "invalid"}
	// Invalid format should be treated as always active (fail-open)
	if !isActiveAt(r, time.Now()) {
		t.Error("invalid active_hours should be treated as always active")
	}
}

// --- Scheduler paused tests ---

func TestScheduler_PausedDoesNotFire(t *testing.T) {
	cfg := &config.Config{
		Paused: true,
		Reminders: []config.Reminder{
			{
				ID:          "r1",
				Message:     "test",
				Interval:    10 * time.Millisecond,
				ActiveHours: "",
			},
		},
	}

	fired := false
	s := New(cfg, func(r config.Reminder) {
		fired = true
	})

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	s.Start(ctx)
	<-ctx.Done()

	if fired {
		t.Error("scheduler should not fire when paused=true")
	}
}

// --- Scheduler fires when active ---

func TestScheduler_FiresWhenActive(t *testing.T) {
	cfg := &config.Config{
		Paused: false,
		Reminders: []config.Reminder{
			{
				ID:          "r1",
				Message:     "test",
				Interval:    20 * time.Millisecond,
				ActiveHours: "",
			},
		},
	}

	var mu sync.Mutex
	var firedIDs []string
	s := New(cfg, func(r config.Reminder) {
		mu.Lock()
		firedIDs = append(firedIDs, r.ID)
		mu.Unlock()
	})

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	s.Start(ctx)
	<-ctx.Done()

	mu.Lock()
	count := len(firedIDs)
	mu.Unlock()

	if count == 0 {
		t.Error("scheduler should fire at least once when active")
	}
}

// --- ctx cancel stops scheduler ---

func TestScheduler_StopsOnCtxCancel(t *testing.T) {
	cfg := &config.Config{
		Paused: false,
		Reminders: []config.Reminder{
			{
				ID:          "r1",
				Message:     "test",
				Interval:    10 * time.Millisecond,
				ActiveHours: "",
			},
		},
	}

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan struct{})
	s := New(cfg, func(r config.Reminder) {})

	go func() {
		s.Start(ctx)
		close(done)
	}()

	// Let it run briefly, then cancel
	time.Sleep(30 * time.Millisecond)
	cancel()

	select {
	case <-done:
		// good: Start returned after ctx cancel
	case <-time.After(500 * time.Millisecond):
		t.Error("Start did not return after ctx cancel")
	}
}

// --- Reload test ---

func TestScheduler_Reload(t *testing.T) {
	cfg := &config.Config{
		Paused: false,
		Reminders: []config.Reminder{
			{
				ID:          "r1",
				Message:     "original",
				Interval:    10 * time.Millisecond,
				ActiveHours: "",
			},
		},
	}

	var mu sync.Mutex
	var firedMessages []string
	s := New(cfg, func(r config.Reminder) {
		mu.Lock()
		firedMessages = append(firedMessages, r.Message)
		mu.Unlock()
	})

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	s.Start(ctx)

	time.Sleep(50 * time.Millisecond)

	newCfg := &config.Config{
		Paused: true, // pause after reload
		Reminders: []config.Reminder{
			{
				ID:          "r1",
				Message:     "reloaded",
				Interval:    10 * time.Millisecond,
				ActiveHours: "",
			},
		},
	}
	s.Reload(newCfg)

	// Wait for context to finish
	<-ctx.Done()

	mu.Lock()
	defer mu.Unlock()
	// After reload with paused=true, no "reloaded" messages should appear
	for _, msg := range firedMessages {
		if msg == "reloaded" {
			t.Error("after reload with paused=true, should not fire 'reloaded'")
		}
	}
}

// --- nextAlignedTime tests ---

func TestNextAlignedTime_1hInterval_Mid(t *testing.T) {
	// 18:37 with 1h interval -> next aligned is 19:00
	now := time.Date(2024, 1, 1, 18, 37, 0, 0, time.UTC)
	want := time.Date(2024, 1, 1, 19, 0, 0, 0, time.UTC)
	got := nextAlignedTime(now, 1*time.Hour)
	if !got.Equal(want) {
		t.Errorf("nextAlignedTime(%v, 1h) = %v, want %v", now, got, want)
	}
}

func TestNextAlignedTime_30mInterval_Mid(t *testing.T) {
	// 18:37 with 30m interval -> next aligned is 19:00
	now := time.Date(2024, 1, 1, 18, 37, 0, 0, time.UTC)
	want := time.Date(2024, 1, 1, 19, 0, 0, 0, time.UTC)
	got := nextAlignedTime(now, 30*time.Minute)
	if !got.Equal(want) {
		t.Errorf("nextAlignedTime(%v, 30m) = %v, want %v", now, got, want)
	}
}

func TestNextAlignedTime_30mInterval_Early(t *testing.T) {
	// 18:10 with 30m interval -> next aligned is 18:30
	now := time.Date(2024, 1, 1, 18, 10, 0, 0, time.UTC)
	want := time.Date(2024, 1, 1, 18, 30, 0, 0, time.UTC)
	got := nextAlignedTime(now, 30*time.Minute)
	if !got.Equal(want) {
		t.Errorf("nextAlignedTime(%v, 30m) = %v, want %v", now, got, want)
	}
}

func TestNextAlignedTime_ExactBoundary(t *testing.T) {
	// 18:00 exactly with 1h interval -> next aligned is 19:00 (exact boundary goes to next)
	now := time.Date(2024, 1, 1, 18, 0, 0, 0, time.UTC)
	want := time.Date(2024, 1, 1, 19, 0, 0, 0, time.UTC)
	got := nextAlignedTime(now, 1*time.Hour)
	if !got.Equal(want) {
		t.Errorf("nextAlignedTime(%v, 1h) = %v, want %v", now, got, want)
	}
}

func TestNextAlignedTime_1hInterval_Seconds(t *testing.T) {
	// 18:00:01 with 1h interval -> next aligned is 19:00:00
	now := time.Date(2024, 1, 1, 18, 0, 1, 0, time.UTC)
	want := time.Date(2024, 1, 1, 19, 0, 0, 0, time.UTC)
	got := nextAlignedTime(now, 1*time.Hour)
	if !got.Equal(want) {
		t.Errorf("nextAlignedTime(%v, 1h) = %v, want %v", now, got, want)
	}
}

// --- active_hours outside range ---

// --- Days filtering tests ---

func TestIsActiveAt_MatchingDay(t *testing.T) {
	// 2024-01-03 is a Wednesday
	r := config.Reminder{Days: "mon,wed,fri"}
	at := time.Date(2024, 1, 3, 12, 0, 0, 0, time.Local)
	if !isActiveAt(r, at) {
		t.Error("Wednesday should be active when days=mon,wed,fri")
	}
}

func TestIsActiveAt_NonMatchingDay(t *testing.T) {
	// 2024-01-03 is a Wednesday
	r := config.Reminder{Days: "mon,fri"}
	at := time.Date(2024, 1, 3, 12, 0, 0, 0, time.Local)
	if isActiveAt(r, at) {
		t.Error("Wednesday should NOT be active when days=mon,fri")
	}
}

func TestIsActiveAt_EmptyDaysEveryDay(t *testing.T) {
	r := config.Reminder{Days: ""}
	at := time.Date(2024, 1, 3, 12, 0, 0, 0, time.Local) // Wednesday
	if !isActiveAt(r, at) {
		t.Error("empty days should be active every day")
	}
}

func TestIsActiveAt_DaysAndActiveHoursAND(t *testing.T) {
	// 2024-01-03 is a Wednesday, time is within active hours
	r := config.Reminder{
		Days:        "wed",
		ActiveHours: "09:00-18:00",
	}
	at := time.Date(2024, 1, 3, 12, 0, 0, 0, time.Local)
	if !isActiveAt(r, at) {
		t.Error("Wednesday 12:00 should be active with days=wed and active_hours=09:00-18:00")
	}
}

func TestIsActiveAt_DaysMatchButOutsideHours(t *testing.T) {
	// 2024-01-03 is a Wednesday, time is outside active hours
	r := config.Reminder{
		Days:        "wed",
		ActiveHours: "09:00-18:00",
	}
	at := time.Date(2024, 1, 3, 23, 0, 0, 0, time.Local)
	if isActiveAt(r, at) {
		t.Error("Wednesday 23:00 should NOT be active when active_hours=09:00-18:00")
	}
}

func TestIsActiveAt_DayCrossover_FridayNight(t *testing.T) {
	// Friday 23:00 - should be active if days=fri
	r := config.Reminder{Days: "fri"}
	at := time.Date(2024, 1, 5, 23, 0, 0, 0, time.Local) // Friday
	if !isActiveAt(r, at) {
		t.Error("Friday 23:00 should be active when days=fri")
	}
}

func TestIsActiveAt_DayCrossover_SaturdayMorning(t *testing.T) {
	// Saturday 01:00 - should NOT be active if days=fri
	r := config.Reminder{Days: "fri"}
	at := time.Date(2024, 1, 6, 1, 0, 0, 0, time.Local) // Saturday
	if isActiveAt(r, at) {
		t.Error("Saturday 01:00 should NOT be active when days=fri")
	}
}

func TestIsActiveAt_DaysInvalidFormatFailOpen(t *testing.T) {
	// Invalid days format should fail-open (treat as every day)
	r := config.Reminder{Days: "xyz"}
	at := time.Date(2024, 1, 3, 12, 0, 0, 0, time.Local)
	if !isActiveAt(r, at) {
		t.Error("invalid days format should fail-open (treat as every day)")
	}
}

func TestScheduler_FiresOnMatchingDay(t *testing.T) {
	// Wednesday 2024-01-03
	fixedTime := time.Date(2024, 1, 3, 12, 0, 0, 0, time.Local)

	cfg := &config.Config{
		Reminders: []config.Reminder{
			{
				ID:       "r1",
				Message:  "test",
				Interval: 20 * time.Millisecond,
				Days:     "wed",
			},
		},
	}

	var mu sync.Mutex
	fired := false
	s := newWithClock(cfg, func(r config.Reminder) {
		mu.Lock()
		fired = true
		mu.Unlock()
	}, func() time.Time {
		return fixedTime
	})

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	s.Start(ctx)
	<-ctx.Done()

	mu.Lock()
	defer mu.Unlock()
	if !fired {
		t.Error("scheduler should fire on matching day (Wednesday)")
	}
}

func TestScheduler_DoesNotFireOnNonMatchingDay(t *testing.T) {
	// Wednesday 2024-01-03 but days=mon,fri
	fixedTime := time.Date(2024, 1, 3, 12, 0, 0, 0, time.Local)

	cfg := &config.Config{
		Reminders: []config.Reminder{
			{
				ID:       "r1",
				Message:  "test",
				Interval: 10 * time.Millisecond,
				Days:     "mon,fri",
			},
		},
	}

	fired := false
	s := newWithClock(cfg, func(r config.Reminder) {
		fired = true
	}, func() time.Time {
		return fixedTime
	})

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	s.Start(ctx)
	<-ctx.Done()

	if fired {
		t.Error("scheduler should not fire on non-matching day")
	}
}

func TestScheduler_DoesNotFireOutsideActiveHours(t *testing.T) {
	// Use a time-injectable scheduler via nowFunc
	// active_hours is a range that doesn't include "now" (midnight)
	cfg := &config.Config{
		Paused: false,
		Reminders: []config.Reminder{
			{
				ID:          "r1",
				Message:     "daytime",
				Interval:    10 * time.Millisecond,
				ActiveHours: "09:00-18:00",
			},
		},
	}

	fired := false
	s := newWithClock(cfg, func(r config.Reminder) {
		fired = true
	}, func() time.Time {
		// Return midnight (outside 09:00-18:00)
		return time.Date(2024, 1, 1, 0, 0, 0, 0, time.Local)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	s.Start(ctx)
	<-ctx.Done()

	if fired {
		t.Error("scheduler should not fire outside active_hours")
	}
}
