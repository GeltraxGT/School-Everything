// Package ids generates opaque identifiers. No sequential or
// guessable IDs are exposed for tenant-owned records.
package ids

import (
	"crypto/rand"
	"encoding/hex"
)

// New returns a 128-bit random hex identifier.
func New() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}

// CorrelationID returns a fresh correlation identifier for a request.
func CorrelationID() string { return New() }
