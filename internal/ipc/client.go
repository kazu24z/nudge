package ipc

import (
	"encoding/json"
	"net"
)

// Send connects to the daemon via Unix socket, sends cmd, and returns the
// Response. The caller is responsible for handling the response.
func Send(socketPath string, cmd Command) (*Response, error) {
	conn, err := net.Dial("unix", socketPath)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	msg := Message{Command: cmd}
	if err := json.NewEncoder(conn).Encode(msg); err != nil {
		return nil, err
	}

	var resp Response
	if err := json.NewDecoder(conn).Decode(&resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
