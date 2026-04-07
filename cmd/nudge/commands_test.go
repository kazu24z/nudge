package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/kazu24z/nudge/internal/config"
)

// --- add command option parsing tests ---

func TestAddCommandFlagsDefaults(t *testing.T) {
	opts := addOptions{}
	cmd := newAddCmd(func(o addOptions) error {
		opts = o
		return nil
	})

	cmd.SetArgs([]string{"-m", "水飲め"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if opts.message != "水飲め" {
		t.Errorf("message: got %q, want %q", opts.message, "水飲め")
	}
	if opts.interval != "1h" {
		t.Errorf("interval default: got %q, want %q", opts.interval, "1h")
	}
	if opts.block {
		t.Errorf("block default: got true, want false")
	}
	if opts.activeHours != "" {
		t.Errorf("activeHours default: got %q, want empty", opts.activeHours)
	}
	if opts.days != "" {
		t.Errorf("days default: got %q, want empty", opts.days)
	}
}

func TestAddCommandFlagsExplicit(t *testing.T) {
	opts := addOptions{}
	cmd := newAddCmd(func(o addOptions) error {
		opts = o
		return nil
	})

	cmd.SetArgs([]string{"-m", "ストレッチ", "-i", "30m", "-b", "-a", "09:00-18:00"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if opts.message != "ストレッチ" {
		t.Errorf("message: got %q, want %q", opts.message, "ストレッチ")
	}
	if opts.interval != "30m" {
		t.Errorf("interval: got %q, want %q", opts.interval, "30m")
	}
	if !opts.block {
		t.Errorf("block: got false, want true")
	}
	if opts.activeHours != "09:00-18:00" {
		t.Errorf("activeHours: got %q, want %q", opts.activeHours, "09:00-18:00")
	}
}

func TestAddCommandFlagsExplicitDays(t *testing.T) {
	opts := addOptions{}
	cmd := newAddCmd(func(o addOptions) error {
		opts = o
		return nil
	})

	cmd.SetArgs([]string{"-m", "ストレッチ", "-d=mon,wed,fri"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if opts.days != "mon,wed,fri" {
		t.Errorf("days: got %q, want %q", opts.days, "mon,wed,fri")
	}
}

func TestAddCommandDaysFlagInvalid(t *testing.T) {
	// ValidateDays should reject invalid day names.
	err := config.ValidateDays("xyz")
	if err == nil {
		t.Error("expected error for invalid days 'xyz', got nil")
	}
}

func TestListCommandDaysColumn(t *testing.T) {
	reminders := []config.Reminder{
		{
			ID:          "abc12345",
			Message:     "水飲め",
			Interval:    30 * time.Minute,
			Block:       false,
			ActiveHours: "",
			Days:        "mon,wed,fri",
		},
		{
			ID:          "def67890",
			Message:     "ストレッチ",
			Interval:    1 * time.Hour,
			Block:       true,
			ActiveHours: "09:00-18:00",
			Days:        "",
		},
	}

	var buf bytes.Buffer
	printReminders(&buf, reminders)

	output := buf.String()

	// Check DAYS header exists
	if !strings.Contains(output, "DAYS") {
		t.Errorf("output does not contain DAYS header:\n%s", output)
	}
	// Check days value is displayed
	if !strings.Contains(output, "mon,wed,fri") {
		t.Errorf("output does not contain days %q:\n%s", "mon,wed,fri", output)
	}
	// Check empty days shows "-"
	if !strings.Contains(output, "-") {
		t.Errorf("output does not contain '-' for unset days:\n%s", output)
	}
}

func TestAddCommandMessageRequired(t *testing.T) {
	cmd := newAddCmd(func(o addOptions) error { return nil })
	cmd.SetArgs([]string{})
	if err := cmd.Execute(); err == nil {
		t.Error("expected error when --message not provided, got nil")
	}
}

func TestAddCommandShortFlags(t *testing.T) {
	opts := addOptions{}
	cmd := newAddCmd(func(o addOptions) error {
		opts = o
		return nil
	})

	// Test short flags
	cmd.SetArgs([]string{"--message", "休憩", "--interval", "45m"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if opts.message != "休憩" {
		t.Errorf("message: got %q, want %q", opts.message, "休憩")
	}
	if opts.interval != "45m" {
		t.Errorf("interval: got %q, want %q", opts.interval, "45m")
	}
}

// --- list command output format tests ---

func TestListCommandOutputFormat(t *testing.T) {
	reminders := []config.Reminder{
		{
			ID:          "abc12345",
			Message:     "水飲め",
			Interval:    30 * time.Minute,
			Block:       false,
			ActiveHours: "",
		},
		{
			ID:          "def67890",
			Message:     "ストレッチ",
			Interval:    1 * time.Hour,
			Block:       true,
			ActiveHours: "09:00-18:00",
		},
	}

	var buf bytes.Buffer
	printReminders(&buf, reminders)

	output := buf.String()

	if !strings.Contains(output, "abc12345") {
		t.Errorf("output does not contain id %q:\n%s", "abc12345", output)
	}
	if !strings.Contains(output, "水飲め") {
		t.Errorf("output does not contain message %q:\n%s", "水飲め", output)
	}
	if !strings.Contains(output, "30m0s") {
		t.Errorf("output does not contain interval %q:\n%s", "30m0s", output)
	}
	if !strings.Contains(output, "def67890") {
		t.Errorf("output does not contain id %q:\n%s", "def67890", output)
	}
	if !strings.Contains(output, "ストレッチ") {
		t.Errorf("output does not contain message %q:\n%s", "ストレッチ", output)
	}
	if !strings.Contains(output, "1h0m0s") {
		t.Errorf("output does not contain interval %q:\n%s", "1h0m0s", output)
	}
	if !strings.Contains(output, "09:00-18:00") {
		t.Errorf("output does not contain active hours %q:\n%s", "09:00-18:00", output)
	}
}

func TestListCommandEmptyOutput(t *testing.T) {
	var buf bytes.Buffer
	printReminders(&buf, []config.Reminder{})

	output := buf.String()
	if !strings.Contains(output, "no reminders") {
		t.Errorf("expected 'no reminders' in output for empty list, got:\n%s", output)
	}
}

// --- generateID tests ---

func TestGenerateIDLength(t *testing.T) {
	id := generateID()
	if len(id) == 0 {
		t.Error("generateID returned empty string")
	}
}

func TestGenerateIDUniqueness(t *testing.T) {
	ids := make(map[string]bool)
	for i := 0; i < 100; i++ {
		id := generateID()
		if ids[id] {
			t.Errorf("generateID produced duplicate: %q", id)
		}
		ids[id] = true
	}
}

// --- reload command tests ---

func TestNewReloadCmdUse(t *testing.T) {
	cmd := newReloadCmd()
	if cmd.Use != "reload" {
		t.Errorf("Use: got %q, want %q", cmd.Use, "reload")
	}
}

func TestNewReloadCmdShort(t *testing.T) {
	cmd := newReloadCmd()
	if cmd.Short != "Reload config without restarting the daemon" {
		t.Errorf("Short: got %q, want %q", cmd.Short, "Reload config without restarting the daemon")
	}
}
