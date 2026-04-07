package main

import (
	"testing"
	"time"

	"github.com/kazu24z/nudge/internal/config"
)

// editOptions holds the result of running the edit command.
// We capture what was passed to the run function for assertion.
type editRunCapture struct {
	id   string
	opts editOptions
}

func makeEditTestConfig() *config.Config {
	return &config.Config{
		Reminders: []config.Reminder{
			{
				ID:          "abc123",
				Message:     "水飲め",
				Interval:    30 * time.Minute,
				Block:       true,
				ActiveHours: "09:00-18:00",
				Days:        "mon,wed,fri",
			},
			{
				ID:          "def456",
				Message:     "ストレッチ",
				Interval:    1 * time.Hour,
				Block:       false,
				ActiveHours: "",
				Days:        "",
			},
		},
	}
}

// TestEditCommandIntervalChange verifies that specifying -i updates only the interval.
func TestEditCommandIntervalChange(t *testing.T) {
	cfg := makeEditTestConfig()

	var savedCfg *config.Config
	cmd := newEditCmd(func(id string, opts editOptions, load func() (*config.Config, error), save func(*config.Config) error) error {
		c, err := load()
		if err != nil {
			return err
		}
		savedCfg = c
		return runEdit(id, opts, c, save)
	}, func() (*config.Config, error) {
		return cfg, nil
	}, func(c *config.Config) error {
		savedCfg = c
		return nil
	})

	cmd.SetArgs([]string{"abc123", "-i", "45m"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var updated *config.Reminder
	for i := range savedCfg.Reminders {
		if savedCfg.Reminders[i].ID == "abc123" {
			updated = &savedCfg.Reminders[i]
			break
		}
	}
	if updated == nil {
		t.Fatal("reminder abc123 not found after edit")
	}

	if updated.Interval != 45*time.Minute {
		t.Errorf("interval: got %v, want %v", updated.Interval, 45*time.Minute)
	}
	// Other fields should remain unchanged
	if updated.Message != "水飲め" {
		t.Errorf("message should not change: got %q, want %q", updated.Message, "水飲め")
	}
	if !updated.Block {
		t.Errorf("block should not change: got false, want true")
	}
	if updated.ActiveHours != "09:00-18:00" {
		t.Errorf("active_hours should not change: got %q, want %q", updated.ActiveHours, "09:00-18:00")
	}
}

// TestEditCommandMessageChange verifies that specifying -m updates only the message.
func TestEditCommandMessageChange(t *testing.T) {
	cfg := makeEditTestConfig()

	var savedCfg *config.Config
	cmd := newEditCmd(func(id string, opts editOptions, load func() (*config.Config, error), save func(*config.Config) error) error {
		c, err := load()
		if err != nil {
			return err
		}
		return runEdit(id, opts, c, save)
	}, func() (*config.Config, error) {
		return cfg, nil
	}, func(c *config.Config) error {
		savedCfg = c
		return nil
	})

	cmd.SetArgs([]string{"abc123", "-m", "新しいメッセージ"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var updated *config.Reminder
	for i := range savedCfg.Reminders {
		if savedCfg.Reminders[i].ID == "abc123" {
			updated = &savedCfg.Reminders[i]
			break
		}
	}
	if updated == nil {
		t.Fatal("reminder abc123 not found after edit")
	}

	if updated.Message != "新しいメッセージ" {
		t.Errorf("message: got %q, want %q", updated.Message, "新しいメッセージ")
	}
	// Other fields should remain unchanged
	if updated.Interval != 30*time.Minute {
		t.Errorf("interval should not change: got %v, want %v", updated.Interval, 30*time.Minute)
	}
}

// TestEditCommandUnspecifiedFlagsPreserved verifies that unspecified flags keep their current values.
func TestEditCommandUnspecifiedFlagsPreserved(t *testing.T) {
	cfg := makeEditTestConfig()

	var savedCfg *config.Config
	cmd := newEditCmd(func(id string, opts editOptions, load func() (*config.Config, error), save func(*config.Config) error) error {
		c, err := load()
		if err != nil {
			return err
		}
		return runEdit(id, opts, c, save)
	}, func() (*config.Config, error) {
		return cfg, nil
	}, func(c *config.Config) error {
		savedCfg = c
		return nil
	})

	// Only change message, everything else should stay
	cmd.SetArgs([]string{"abc123", "-m", "changed"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var updated *config.Reminder
	for i := range savedCfg.Reminders {
		if savedCfg.Reminders[i].ID == "abc123" {
			updated = &savedCfg.Reminders[i]
			break
		}
	}
	if updated == nil {
		t.Fatal("reminder abc123 not found after edit")
	}

	if updated.Message != "changed" {
		t.Errorf("message: got %q, want %q", updated.Message, "changed")
	}
	if updated.Interval != 30*time.Minute {
		t.Errorf("interval preserved: got %v, want %v", updated.Interval, 30*time.Minute)
	}
	if !updated.Block {
		t.Errorf("block preserved: got false, want true")
	}
	if updated.ActiveHours != "09:00-18:00" {
		t.Errorf("active_hours preserved: got %q, want %q", updated.ActiveHours, "09:00-18:00")
	}
}

// TestEditCommandNotFound verifies that editing a non-existent ID returns an error.
func TestEditCommandNotFound(t *testing.T) {
	cfg := makeEditTestConfig()

	cmd := newEditCmd(func(id string, opts editOptions, load func() (*config.Config, error), save func(*config.Config) error) error {
		c, err := load()
		if err != nil {
			return err
		}
		return runEdit(id, opts, c, save)
	}, func() (*config.Config, error) {
		return cfg, nil
	}, func(c *config.Config) error {
		return nil
	})

	cmd.SetArgs([]string{"nonexistent", "-m", "test"})
	if err := cmd.Execute(); err == nil {
		t.Error("expected error for non-existent ID, got nil")
	}
}

// TestEditCommandDaysUpdate verifies that specifying -d updates the days field.
func TestEditCommandDaysUpdate(t *testing.T) {
	cfg := makeEditTestConfig()

	var savedCfg *config.Config
	cmd := newEditCmd(func(id string, opts editOptions, load func() (*config.Config, error), save func(*config.Config) error) error {
		c, err := load()
		if err != nil {
			return err
		}
		return runEdit(id, opts, c, save)
	}, func() (*config.Config, error) {
		return cfg, nil
	}, func(c *config.Config) error {
		savedCfg = c
		return nil
	})

	cmd.SetArgs([]string{"abc123", "-d=mon,fri"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var updated *config.Reminder
	for i := range savedCfg.Reminders {
		if savedCfg.Reminders[i].ID == "abc123" {
			updated = &savedCfg.Reminders[i]
			break
		}
	}
	if updated == nil {
		t.Fatal("reminder abc123 not found after edit")
	}

	if updated.Days != "mon,fri" {
		t.Errorf("days: got %q, want %q", updated.Days, "mon,fri")
	}
	// Other fields should remain unchanged
	if updated.Message != "水飲め" {
		t.Errorf("message should not change: got %q, want %q", updated.Message, "水飲め")
	}
}

// TestEditCommandDaysReset verifies that --days= (empty) resets days to every day.
func TestEditCommandDaysReset(t *testing.T) {
	cfg := makeEditTestConfig()

	var savedCfg *config.Config
	cmd := newEditCmd(func(id string, opts editOptions, load func() (*config.Config, error), save func(*config.Config) error) error {
		c, err := load()
		if err != nil {
			return err
		}
		return runEdit(id, opts, c, save)
	}, func() (*config.Config, error) {
		return cfg, nil
	}, func(c *config.Config) error {
		savedCfg = c
		return nil
	})

	cmd.SetArgs([]string{"abc123", "--days="})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var updated *config.Reminder
	for i := range savedCfg.Reminders {
		if savedCfg.Reminders[i].ID == "abc123" {
			updated = &savedCfg.Reminders[i]
			break
		}
	}
	if updated == nil {
		t.Fatal("reminder abc123 not found after edit")
	}

	if updated.Days != "" {
		t.Errorf("days: got %q, want empty (every day)", updated.Days)
	}
}

// TestEditCommandDaysUnchanged verifies that not specifying -d leaves days unchanged.
func TestEditCommandDaysUnchanged(t *testing.T) {
	cfg := makeEditTestConfig()

	var savedCfg *config.Config
	cmd := newEditCmd(func(id string, opts editOptions, load func() (*config.Config, error), save func(*config.Config) error) error {
		c, err := load()
		if err != nil {
			return err
		}
		return runEdit(id, opts, c, save)
	}, func() (*config.Config, error) {
		return cfg, nil
	}, func(c *config.Config) error {
		savedCfg = c
		return nil
	})

	// Only change message, days should stay as "mon,wed,fri"
	cmd.SetArgs([]string{"abc123", "-m", "changed"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var updated *config.Reminder
	for i := range savedCfg.Reminders {
		if savedCfg.Reminders[i].ID == "abc123" {
			updated = &savedCfg.Reminders[i]
			break
		}
	}
	if updated == nil {
		t.Fatal("reminder abc123 not found after edit")
	}

	if updated.Days != "mon,wed,fri" {
		t.Errorf("days should not change: got %q, want %q", updated.Days, "mon,wed,fri")
	}
}

// TestEditCommandDaysInvalid verifies that invalid days produce an error.
func TestEditCommandDaysInvalid(t *testing.T) {
	cfg := makeEditTestConfig()

	cmd := newEditCmd(func(id string, opts editOptions, load func() (*config.Config, error), save func(*config.Config) error) error {
		c, err := load()
		if err != nil {
			return err
		}
		return runEdit(id, opts, c, save)
	}, func() (*config.Config, error) {
		return cfg, nil
	}, func(c *config.Config) error {
		return nil
	})

	cmd.SetArgs([]string{"abc123", "-d=monday"})
	if err := cmd.Execute(); err == nil {
		t.Error("expected error for invalid days 'monday', got nil")
	}
}
