package ipc

import (
	"context"
	"encoding/json"
	"net"
	"os"
)

// Handler is a function that processes a Command and returns a Response.
type Handler func(cmd Command) Response

// ListenAndServe listens on the given Unix socket path and dispatches incoming
// commands to handler. It signals readiness by closing the ready channel once
// the listener is accepting connections. It shuts down cleanly when ctx is
// cancelled, returning nil.
func ListenAndServe(ctx context.Context, socketPath string, handler Handler, ready chan<- struct{}) error {
	// Remove stale socket file if present.
	os.Remove(socketPath)

	ln, err := net.Listen("unix", socketPath)
	if err != nil {
		return err
	}

	// Signal readiness before entering the accept loop.
	if ready != nil {
		close(ready)
	}

	// Close the listener when ctx is done so Accept unblocks.
	go func() {
		<-ctx.Done()
		ln.Close()
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			// If the context was cancelled, treat as clean shutdown.
			select {
			case <-ctx.Done():
				return nil
			default:
				return err
			}
		}
		go handleConn(conn, handler)
	}
}

func handleConn(conn net.Conn, handler Handler) {
	defer conn.Close()

	var msg Message
	if err := json.NewDecoder(conn).Decode(&msg); err != nil {
		resp := Response{OK: false, Message: "invalid request: " + err.Error()}
		json.NewEncoder(conn).Encode(resp) //nolint:errcheck
		return
	}

	resp := handler(msg.Command)
	json.NewEncoder(conn).Encode(resp) //nolint:errcheck
}
