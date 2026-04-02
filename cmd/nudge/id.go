package main

import (
	"crypto/rand"
	"encoding/hex"
)

// generateID generates a random 8-character hex ID.
func generateID() string {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		panic("generateID: failed to read random bytes: " + err.Error())
	}
	return hex.EncodeToString(b)
}
