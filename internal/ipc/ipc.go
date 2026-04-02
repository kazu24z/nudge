package ipc

// Command represents an IPC command sent from CLI to daemon.
type Command string

const (
	CmdPause  Command = "pause"
	CmdResume Command = "resume"
	CmdReload Command = "reload"
	CmdStatus Command = "status"
	CmdStop   Command = "stop"
)

// Message is the JSON payload sent over the Unix socket.
type Message struct {
	Command Command `json:"command"`
}

// Response is the JSON payload returned by the daemon.
type Response struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}
