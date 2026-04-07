package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

// Reminder represents a single health reminder.
type Reminder struct {
	ID          string
	Message     string
	Interval    time.Duration
	Block       bool
	ActiveHours string // "09:00-18:00" format; empty means always active
	Days        string // "mon,wed,fri" format; empty means every day
}

// Config holds the application configuration.
type Config struct {
	Paused             bool
	DefaultActiveHours string
	Reminders          []Reminder
}

// tomlReminder is the TOML-serializable form of Reminder.
type tomlReminder struct {
	ID          string `toml:"id"`
	Message     string `toml:"message"`
	Interval    string `toml:"interval"`
	Block       bool   `toml:"block"`
	ActiveHours string `toml:"active_hours"`
	Days        string `toml:"days,omitempty"`
}

// tomlConfig is the TOML-serializable form of Config.
type tomlConfig struct {
	Paused             bool           `toml:"paused"`
	DefaultActiveHours string         `toml:"default_active_hours"`
	Reminders          []tomlReminder `toml:"reminders"`
}

// ConfigDir returns the path to ~/.config/nudge/.
func ConfigDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = os.Getenv("HOME")
	}
	return filepath.Join(home, ".config", "nudge")
}

// configFilePath returns the full path to the config file.
func configFilePath() string {
	return filepath.Join(ConfigDir(), "config.toml")
}

// Load reads and parses ~/.config/nudge/config.toml.
// If the file does not exist, it returns a default Config.
func Load() (*Config, error) {
	path := configFilePath()

	var tc tomlConfig
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return &Config{}, nil
	}

	if _, err := toml.DecodeFile(path, &tc); err != nil {
		return nil, fmt.Errorf("config: failed to decode %s: %w", path, err)
	}

	cfg := &Config{
		Paused:             tc.Paused,
		DefaultActiveHours: tc.DefaultActiveHours,
	}

	for _, tr := range tc.Reminders {
		d, err := time.ParseDuration(tr.Interval)
		if err != nil {
			return nil, fmt.Errorf("config: invalid interval %q for reminder %q: %w", tr.Interval, tr.ID, err)
		}
		cfg.Reminders = append(cfg.Reminders, Reminder{
			ID:          tr.ID,
			Message:     tr.Message,
			Interval:    d,
			Block:       tr.Block,
			ActiveHours: tr.ActiveHours,
			Days:        tr.Days,
		})
	}

	return cfg, nil
}

// Save writes cfg to ~/.config/nudge/config.toml, creating directories as needed.
func Save(cfg *Config) error {
	dir := ConfigDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("config: failed to create directory %s: %w", dir, err)
	}

	tc := tomlConfig{
		Paused:             cfg.Paused,
		DefaultActiveHours: cfg.DefaultActiveHours,
	}

	for _, r := range cfg.Reminders {
		tc.Reminders = append(tc.Reminders, tomlReminder{
			ID:          r.ID,
			Message:     r.Message,
			Interval:    r.Interval.String(),
			Block:       r.Block,
			ActiveHours: r.ActiveHours,
			Days:        r.Days,
		})
	}

	path := configFilePath()
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("config: failed to create file %s: %w", path, err)
	}
	defer f.Close()

	if err := toml.NewEncoder(f).Encode(tc); err != nil {
		return fmt.Errorf("config: failed to encode config: %w", err)
	}

	return nil
}

// dayMap maps abbreviated day names to time.Weekday values.
var dayMap = map[string]time.Weekday{
	"sun": time.Sunday, "mon": time.Monday, "tue": time.Tuesday,
	"wed": time.Wednesday, "thu": time.Thursday, "fri": time.Friday, "sat": time.Saturday,
}

// reverseDayMap maps time.Weekday to abbreviated day names.
var reverseDayMap = map[time.Weekday]string{
	time.Sunday: "sun", time.Monday: "mon", time.Tuesday: "tue",
	time.Wednesday: "wed", time.Thursday: "thu", time.Friday: "fri", time.Saturday: "sat",
}

// ValidateDays validates a comma-separated list of day abbreviations.
// Empty string is valid (means every day). Invalid day names return an error.
// Case-insensitive, duplicates and empty elements are ignored.
func ValidateDays(days string) error {
	if strings.TrimSpace(days) == "" || strings.Trim(days, ", ") == "" {
		return nil
	}

	parts := strings.Split(days, ",")
	for _, p := range parts {
		p = strings.TrimSpace(strings.ToLower(p))
		if p == "" {
			continue
		}
		if _, ok := dayMap[p]; !ok {
			return fmt.Errorf("config: invalid day %q in days %q", p, days)
		}
	}
	return nil
}

// ParseDays parses a comma-separated string of day abbreviations into a slice of time.Weekday.
// Empty string returns nil. Duplicates are removed. Case-insensitive.
func ParseDays(s string) ([]time.Weekday, error) {
	if strings.TrimSpace(s) == "" || strings.Trim(s, ", ") == "" {
		return nil, nil
	}

	seen := make(map[time.Weekday]bool)
	var result []time.Weekday

	parts := strings.Split(s, ",")
	for _, p := range parts {
		p = strings.TrimSpace(strings.ToLower(p))
		if p == "" {
			continue
		}
		d, ok := dayMap[p]
		if !ok {
			return nil, fmt.Errorf("config: invalid day %q in days %q", p, s)
		}
		if !seen[d] {
			seen[d] = true
			result = append(result, d)
		}
	}
	return result, nil
}

// FormatDays converts a slice of time.Weekday into a comma-separated string.
func FormatDays(days []time.Weekday) string {
	if len(days) == 0 {
		return ""
	}
	parts := make([]string, len(days))
	for i, d := range days {
		parts[i] = reverseDayMap[d]
	}
	return strings.Join(parts, ",")
}

// activeHoursPattern matches "HH:MM-HH:MM" format.
var activeHoursPattern = regexp.MustCompile(`^(\d{2}):(\d{2})-(\d{2}):(\d{2})$`)

// ValidateActiveHours validates the active_hours string.
// Empty string is valid (means always active).
// Format must be "HH:MM-HH:MM" with valid time values.
func ValidateActiveHours(s string) error {
	if s == "" {
		return nil
	}

	m := activeHoursPattern.FindStringSubmatch(s)
	if m == nil {
		return fmt.Errorf("config: invalid active_hours format %q, expected HH:MM-HH:MM", s)
	}

	// m[1]=startHH, m[2]=startMM, m[3]=endHH, m[4]=endMM
	parts := []struct {
		name string
		val  string
		max  int
	}{
		{"start hour", m[1], 23},
		{"start minute", m[2], 59},
		{"end hour", m[3], 23},
		{"end minute", m[4], 59},
	}

	for _, p := range parts {
		n, err := strconv.Atoi(p.val)
		if err != nil || n < 0 || n > p.max {
			return fmt.Errorf("config: invalid %s %q in active_hours %q", p.name, p.val, s)
		}
	}

	return nil
}
