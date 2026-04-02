package ipc_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kazu24z/nudge/internal/ipc"
)

func tempSocketPath(t *testing.T) string {
	t.Helper()
	return filepath.Join(os.TempDir(), fmt.Sprintf("nudge_test_%d.sock", time.Now().UnixNano()))
}

func TestSendPauseCommand(t *testing.T) {
	socketPath := tempSocketPath(t)
	defer os.Remove(socketPath)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ready := make(chan struct{})
	handler := func(cmd ipc.Command) ipc.Response {
		if cmd == ipc.CmdPause {
			return ipc.Response{OK: true, Message: "paused"}
		}
		return ipc.Response{OK: false, Message: "unknown command"}
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- ipc.ListenAndServe(ctx, socketPath, handler, ready)
	}()

	select {
	case <-ready:
	case <-time.After(2 * time.Second):
		t.Fatal("server did not become ready in time")
	}

	resp, err := ipc.Send(socketPath, ipc.CmdPause)
	if err != nil {
		t.Fatalf("Send returned error: %v", err)
	}
	if !resp.OK {
		t.Errorf("expected OK=true, got OK=false, message=%q", resp.Message)
	}
	if resp.Message != "paused" {
		t.Errorf("expected message %q, got %q", "paused", resp.Message)
	}
}

func TestSendResumeCommand(t *testing.T) {
	socketPath := tempSocketPath(t)
	defer os.Remove(socketPath)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ready := make(chan struct{})
	handler := func(cmd ipc.Command) ipc.Response {
		if cmd == ipc.CmdResume {
			return ipc.Response{OK: true, Message: "resumed"}
		}
		return ipc.Response{OK: false, Message: "unknown command"}
	}

	go func() {
		ipc.ListenAndServe(ctx, socketPath, handler, ready) //nolint:errcheck
	}()

	select {
	case <-ready:
	case <-time.After(2 * time.Second):
		t.Fatal("server did not become ready in time")
	}

	resp, err := ipc.Send(socketPath, ipc.CmdResume)
	if err != nil {
		t.Fatalf("Send returned error: %v", err)
	}
	if !resp.OK {
		t.Errorf("expected OK=true, got OK=false, message=%q", resp.Message)
	}
	if resp.Message != "resumed" {
		t.Errorf("expected message %q, got %q", "resumed", resp.Message)
	}
}

func TestServerShutsDownOnContextCancel(t *testing.T) {
	socketPath := tempSocketPath(t)
	defer os.Remove(socketPath)

	ctx, cancel := context.WithCancel(context.Background())

	ready := make(chan struct{})
	handler := func(cmd ipc.Command) ipc.Response {
		return ipc.Response{OK: true, Message: "ok"}
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- ipc.ListenAndServe(ctx, socketPath, handler, ready)
	}()

	select {
	case <-ready:
	case <-time.After(2 * time.Second):
		t.Fatal("server did not become ready in time")
	}

	cancel()

	select {
	case err := <-errCh:
		if err != nil {
			t.Errorf("expected nil error on context cancel, got: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("server did not shut down in time after context cancel")
	}
}

func TestSendToNonExistentSocket(t *testing.T) {
	socketPath := filepath.Join(os.TempDir(), "nudge_nonexistent.sock")
	os.Remove(socketPath)

	_, err := ipc.Send(socketPath, ipc.CmdStatus)
	if err == nil {
		t.Error("expected error when sending to non-existent socket, got nil")
	}
}

func TestMultipleCommands(t *testing.T) {
	socketPath := tempSocketPath(t)
	defer os.Remove(socketPath)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ready := make(chan struct{})
	handler := func(cmd ipc.Command) ipc.Response {
		switch cmd {
		case ipc.CmdPause:
			return ipc.Response{OK: true, Message: "paused"}
		case ipc.CmdResume:
			return ipc.Response{OK: true, Message: "resumed"}
		case ipc.CmdStatus:
			return ipc.Response{OK: true, Message: "running"}
		case ipc.CmdStop:
			return ipc.Response{OK: true, Message: "stopped"}
		case ipc.CmdReload:
			return ipc.Response{OK: true, Message: "reloaded"}
		default:
			return ipc.Response{OK: false, Message: "unknown"}
		}
	}

	go func() {
		ipc.ListenAndServe(ctx, socketPath, handler, ready) //nolint:errcheck
	}()

	select {
	case <-ready:
	case <-time.After(2 * time.Second):
		t.Fatal("server did not become ready in time")
	}

	cases := []struct {
		cmd     ipc.Command
		wantMsg string
	}{
		{ipc.CmdPause, "paused"},
		{ipc.CmdResume, "resumed"},
		{ipc.CmdStatus, "running"},
		{ipc.CmdStop, "stopped"},
		{ipc.CmdReload, "reloaded"},
	}

	for _, tc := range cases {
		resp, err := ipc.Send(socketPath, tc.cmd)
		if err != nil {
			t.Fatalf("Send(%q) returned error: %v", tc.cmd, err)
		}
		if !resp.OK {
			t.Errorf("Send(%q): expected OK=true, got false", tc.cmd)
		}
		if resp.Message != tc.wantMsg {
			t.Errorf("Send(%q): expected message %q, got %q", tc.cmd, tc.wantMsg, resp.Message)
		}
	}
}
