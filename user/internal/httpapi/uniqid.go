package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// uniqid generates a short, unique, opaque identifier in the same spirit as
// PHP's uniqid(): a time-based hex prefix plus a few random hex characters,
// used as the user's public identifier shared with other users (friend
// requests, QR codes) instead of the numeric primary key.
func uniqid() string {
	now := time.Now()
	randomBytes := make([]byte, 3)
	_, _ = rand.Read(randomBytes)
	return fmt.Sprintf("%08x%05x%s", now.Unix(), now.Nanosecond()/1000%0x100000, hex.EncodeToString(randomBytes))
}
