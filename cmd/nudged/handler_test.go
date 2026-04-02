package main

import (
	"strings"
	"testing"

	"github.com/kazu24z/nudge/internal/config"
	"github.com/kazu24z/nudge/internal/ipc"
)

// mockScheduler captures Reload calls for testing.
type mockScheduler struct {
	reloadCalled int
	lastCfg      *config.Config
}

func (m *mockScheduler) Reload(cfg *config.Config) {
	m.reloadCalled++
	m.lastCfg = cfg
}

func newTestDaemon(cfg *config.Config) (*daemon, *mockScheduler) {
	ms := &mockScheduler{}
	d := &daemon{
		cfg:       cfg,
		scheduler: ms,
	}
	return d, ms
}

// --- pause command ---

func TestHandlePause(t *testing.T) {
	cfg := &config.Config{Paused: false, Reminders: []config.Reminder{
		{ID: "r1", Message: "test"},
	}}
	d, ms := newTestDaemon(cfg)

	resp := d.handle(ipc.CmdPause)

	if !resp.OK {
		t.Errorf("expected OK=true, got false: %s", resp.Message)
	}
	if !d.cfg.Paused {
		t.Error("expected cfg.Paused=true after pause")
	}
	if ms.reloadCalled != 1 {
		t.Errorf("expected Reload called once, got %d", ms.reloadCalled)
	}
}

func TestHandlePauseAlreadyPaused(t *testing.T) {
	cfg := &config.Config{Paused: true}
	d, ms := newTestDaemon(cfg)

	resp := d.handle(ipc.CmdPause)

	if !resp.OK {
		t.Errorf("expected OK=true, got false: %s", resp.Message)
	}
	if !d.cfg.Paused {
		t.Error("expected cfg.Paused=true")
	}
	if ms.reloadCalled != 1 {
		t.Errorf("expected Reload called once, got %d", ms.reloadCalled)
	}
}

// --- resume command ---

func TestHandleResume(t *testing.T) {
	cfg := &config.Config{Paused: true}
	d, ms := newTestDaemon(cfg)

	resp := d.handle(ipc.CmdResume)

	if !resp.OK {
		t.Errorf("expected OK=true, got false: %s", resp.Message)
	}
	if d.cfg.Paused {
		t.Error("expected cfg.Paused=false after resume")
	}
	if ms.reloadCalled != 1 {
		t.Errorf("expected Reload called once, got %d", ms.reloadCalled)
	}
}

// --- status command ---

func TestHandleStatusRunning(t *testing.T) {
	cfg := &config.Config{Paused: false, Reminders: []config.Reminder{
		{ID: "r1"}, {ID: "r2"},
	}}
	d, _ := newTestDaemon(cfg)

	resp := d.handle(ipc.CmdStatus)

	if !resp.OK {
		t.Errorf("expected OK=true, got false: %s", resp.Message)
	}
	if !strings.Contains(resp.Message, "running") {
		t.Errorf("expected 'running' in message, got %q", resp.Message)
	}
	if !strings.Contains(resp.Message, "2") {
		t.Errorf("expected reminder count '2' in message, got %q", resp.Message)
	}
}

func TestHandleStatusPaused(t *testing.T) {
	cfg := &config.Config{Paused: true, Reminders: []config.Reminder{
		{ID: "r1"},
	}}
	d, _ := newTestDaemon(cfg)

	resp := d.handle(ipc.CmdStatus)

	if !resp.OK {
		t.Errorf("expected OK=true, got false: %s", resp.Message)
	}
	if !strings.Contains(resp.Message, "paused") {
		t.Errorf("expected 'paused' in message, got %q", resp.Message)
	}
	if !strings.Contains(resp.Message, "1") {
		t.Errorf("expected reminder count '1' in message, got %q", resp.Message)
	}
}

// --- stop command ---

func TestHandleStop(t *testing.T) {
	cfg := &config.Config{}
	d, _ := newTestDaemon(cfg)

	// Provide a stop channel so the handler can signal.
	stopCh := make(chan struct{}, 1)
	d.stopCh = stopCh

	resp := d.handle(ipc.CmdStop)

	if !resp.OK {
		t.Errorf("expected OK=true, got false: %s", resp.Message)
	}

	select {
	case <-stopCh:
		// stop signal received
	default:
		t.Error("expected stop signal to be sent on stopCh")
	}
}

// --- reload command ---

func TestHandleReload(t *testing.T) {
	cfg := &config.Config{Reminders: []config.Reminder{{ID: "r1"}}}
	d, ms := newTestDaemon(cfg)

	resp := d.handle(ipc.CmdReload)

	if !resp.OK {
		t.Errorf("expected OK=true, got false: %s", resp.Message)
	}
	if ms.reloadCalled != 1 {
		t.Errorf("expected Reload called once, got %d", ms.reloadCalled)
	}
}

// --- unknown command ---

func TestHandleUnknownCommand(t *testing.T) {
	cfg := &config.Config{}
	d, _ := newTestDaemon(cfg)

	resp := d.handle(ipc.Command("unknown"))

	if resp.OK {
		t.Error("expected OK=false for unknown command")
	}
}
