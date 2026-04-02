package config_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kazu24z/nudge/internal/config"
)

// configDirに一時ディレクトリを使うためのヘルパー
func withTempHome(t *testing.T, fn func(tmpDir string)) {
	t.Helper()
	tmpDir := t.TempDir()
	original := os.Getenv("HOME")
	t.Setenv("HOME", tmpDir)
	defer func() {
		os.Setenv("HOME", original)
	}()
	fn(tmpDir)
}

// TestConfigDir は ConfigDir() が正しいパスを返すことを確認する
func TestConfigDir(t *testing.T) {
	withTempHome(t, func(tmpDir string) {
		got := config.ConfigDir()
		want := filepath.Join(tmpDir, ".config", "nudge")
		if got != want {
			t.Errorf("ConfigDir() = %q, want %q", got, want)
		}
	})
}

// TestLoadDefault はファイルが存在しない場合にデフォルト値で返すことを確認する
func TestLoadDefault(t *testing.T) {
	withTempHome(t, func(_ string) {
		cfg, err := config.Load()
		if err != nil {
			t.Fatalf("Load() returned unexpected error: %v", err)
		}
		if cfg.Paused != false {
			t.Errorf("default Paused = %v, want false", cfg.Paused)
		}
		if cfg.DefaultActiveHours != "" {
			t.Errorf("default DefaultActiveHours = %q, want empty string", cfg.DefaultActiveHours)
		}
		if len(cfg.Reminders) != 0 {
			t.Errorf("default Reminders length = %d, want 0", len(cfg.Reminders))
		}
	})
}

// TestSaveAndLoad はSave/Loadのラウンドトリップを確認する
func TestSaveAndLoad(t *testing.T) {
	withTempHome(t, func(_ string) {
		original := &config.Config{
			Paused:             true,
			DefaultActiveHours: "09:00-18:00",
			Reminders: []config.Reminder{
				{
					ID:          "abc123",
					Message:     "水飲め",
					Interval:    1 * time.Hour,
					Block:       true,
					ActiveHours: "",
				},
				{
					ID:          "def456",
					Message:     "ストレッチ",
					Interval:    30 * time.Minute,
					Block:       false,
					ActiveHours: "10:00-17:00",
				},
			},
		}

		if err := config.Save(original); err != nil {
			t.Fatalf("Save() returned unexpected error: %v", err)
		}

		loaded, err := config.Load()
		if err != nil {
			t.Fatalf("Load() after Save() returned unexpected error: %v", err)
		}

		if loaded.Paused != original.Paused {
			t.Errorf("Paused = %v, want %v", loaded.Paused, original.Paused)
		}
		if loaded.DefaultActiveHours != original.DefaultActiveHours {
			t.Errorf("DefaultActiveHours = %q, want %q", loaded.DefaultActiveHours, original.DefaultActiveHours)
		}
		if len(loaded.Reminders) != len(original.Reminders) {
			t.Fatalf("Reminders length = %d, want %d", len(loaded.Reminders), len(original.Reminders))
		}

		for i, r := range loaded.Reminders {
			orig := original.Reminders[i]
			if r.ID != orig.ID {
				t.Errorf("Reminders[%d].ID = %q, want %q", i, r.ID, orig.ID)
			}
			if r.Message != orig.Message {
				t.Errorf("Reminders[%d].Message = %q, want %q", i, r.Message, orig.Message)
			}
			if r.Interval != orig.Interval {
				t.Errorf("Reminders[%d].Interval = %v, want %v", i, r.Interval, orig.Interval)
			}
			if r.Block != orig.Block {
				t.Errorf("Reminders[%d].Block = %v, want %v", i, r.Block, orig.Block)
			}
			if r.ActiveHours != orig.ActiveHours {
				t.Errorf("Reminders[%d].ActiveHours = %q, want %q", i, r.ActiveHours, orig.ActiveHours)
			}
		}
	})
}

// TestSaveCreatesDirectory はSaveがディレクトリを自動作成することを確認する
func TestSaveCreatesDirectory(t *testing.T) {
	withTempHome(t, func(tmpDir string) {
		cfg := &config.Config{}
		if err := config.Save(cfg); err != nil {
			t.Fatalf("Save() returned unexpected error: %v", err)
		}

		configPath := filepath.Join(tmpDir, ".config", "nudge", "config.toml")
		if _, err := os.Stat(configPath); os.IsNotExist(err) {
			t.Errorf("config file was not created at %s", configPath)
		}
	})
}

// TestActiveHoursValidFormat は正常なactive_hoursフォーマットを確認する
func TestActiveHoursValidFormat(t *testing.T) {
	withTempHome(t, func(_ string) {
		cfg := &config.Config{
			Reminders: []config.Reminder{
				{
					ID:          "r1",
					Message:     "test",
					Interval:    time.Hour,
					ActiveHours: "09:00-18:00",
				},
			},
		}

		if err := config.Save(cfg); err != nil {
			t.Fatalf("Save() returned unexpected error: %v", err)
		}

		loaded, err := config.Load()
		if err != nil {
			t.Fatalf("Load() returned unexpected error: %v", err)
		}
		if loaded.Reminders[0].ActiveHours != "09:00-18:00" {
			t.Errorf("ActiveHours = %q, want %q", loaded.Reminders[0].ActiveHours, "09:00-18:00")
		}
	})
}

// TestActiveHoursInvalidFormat は不正なactive_hoursフォーマットでエラーになることを確認する
func TestActiveHoursInvalidFormat(t *testing.T) {
	tests := []struct {
		name        string
		activeHours string
	}{
		{"missing separator", "0900-1800"},
		{"wrong separator", "09:00/18:00"},
		{"invalid time", "25:00-18:00"},
		{"partial", "09:00-"},
		{"plain text", "always"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := config.ValidateActiveHours(tt.activeHours)
			if err == nil {
				t.Errorf("ValidateActiveHours(%q) should return error but got nil", tt.activeHours)
			}
		})
	}
}

// TestActiveHoursEmptyIsValid は空文字列が有効であることを確認する（常時アクティブ）
func TestActiveHoursEmptyIsValid(t *testing.T) {
	err := config.ValidateActiveHours("")
	if err != nil {
		t.Errorf("ValidateActiveHours(\"\") should return nil but got: %v", err)
	}
}

// TestActiveHoursNormalCases は正常なフォーマットが有効であることを確認する
func TestActiveHoursNormalCases(t *testing.T) {
	tests := []struct {
		name        string
		activeHours string
	}{
		{"standard", "09:00-18:00"},
		{"midnight", "00:00-23:59"},
		{"short day", "10:30-12:00"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := config.ValidateActiveHours(tt.activeHours)
			if err != nil {
				t.Errorf("ValidateActiveHours(%q) should return nil but got: %v", tt.activeHours, err)
			}
		})
	}
}
