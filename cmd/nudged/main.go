package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/kazu24z/nudge/internal/config"
	"github.com/kazu24z/nudge/internal/ipc"
	"github.com/kazu24z/nudge/internal/notify"
	"github.com/kazu24z/nudge/internal/scheduler"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "nudged: failed to load config: %v\n", err)
		os.Exit(1)
	}

	sched := scheduler.New(cfg, func(r config.Reminder) {
		if err := notify.Show(r.Message, r.Block); err != nil {
			fmt.Fprintf(os.Stderr, "nudged: notify error: %v\n", err)
		}
	})

	stopCh := make(chan struct{}, 1)

	d := &daemon{
		cfg:       cfg,
		scheduler: sched,
		stopCh:    stopCh,
	}

	socketPath := filepath.Join(config.ConfigDir(), "nudge.sock")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start IPC server.
	ipcReady := make(chan struct{})
	ipcErrCh := make(chan error, 1)
	go func() {
		ipcErrCh <- ipc.ListenAndServe(ctx, socketPath, d.handle, ipcReady)
	}()

	<-ipcReady

	// Start scheduler in background.
	schedCtx, schedCancel := context.WithCancel(ctx)
	defer schedCancel()
	go func() {
		sched.Start(schedCtx)
	}()

	// Wait for stop signal (IPC stop command or OS signal).
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)

	select {
	case <-stopCh:
		fmt.Fprintln(os.Stderr, "nudged: stop command received")
	case sig := <-sigCh:
		fmt.Fprintf(os.Stderr, "nudged: received signal %v\n", sig)
	}

	// Graceful shutdown: cancel context to stop IPC server and scheduler.
	cancel()

	if err := <-ipcErrCh; err != nil {
		fmt.Fprintf(os.Stderr, "nudged: ipc error: %v\n", err)
	}
}
