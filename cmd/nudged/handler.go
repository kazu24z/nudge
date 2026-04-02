package main

import (
	"fmt"
	"sync"

	"github.com/kazu24z/nudge/internal/config"
	"github.com/kazu24z/nudge/internal/ipc"
)

// schedulerReloader is the minimal interface the daemon uses to reload the scheduler.
type schedulerReloader interface {
	Reload(cfg *config.Config)
}

// daemon holds the runtime state for the nudged daemon.
type daemon struct {
	mu        sync.Mutex
	cfg       *config.Config
	scheduler schedulerReloader
	stopCh    chan struct{}
}

// handle processes an IPC command and returns a response.
func (d *daemon) handle(cmd ipc.Command) ipc.Response {
	d.mu.Lock()
	defer d.mu.Unlock()

	switch cmd {
	case ipc.CmdPause:
		d.cfg.Paused = true
		d.scheduler.Reload(d.cfg)
		return ipc.Response{OK: true, Message: "paused"}

	case ipc.CmdResume:
		d.cfg.Paused = false
		d.scheduler.Reload(d.cfg)
		return ipc.Response{OK: true, Message: "resumed"}

	case ipc.CmdReload:
		d.scheduler.Reload(d.cfg)
		return ipc.Response{OK: true, Message: "reloaded"}

	case ipc.CmdStatus:
		state := "running"
		if d.cfg.Paused {
			state = "paused"
		}
		msg := fmt.Sprintf("%s, %d reminder(s)", state, len(d.cfg.Reminders))
		return ipc.Response{OK: true, Message: msg}

	case ipc.CmdStop:
		if d.stopCh != nil {
			select {
			case d.stopCh <- struct{}{}:
			default:
			}
		}
		return ipc.Response{OK: true, Message: "stopping"}

	default:
		return ipc.Response{OK: false, Message: fmt.Sprintf("unknown command: %s", cmd)}
	}
}
