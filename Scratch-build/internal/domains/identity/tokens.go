// Opaque tokens for sessions, refresh tokens, CSRF tokens, and
// invitation acceptance. Only a SHA-256 hash of a token is stored;
// the raw token travels only in the cookie, the Authorization
// header, or the invitation path, and is never logged.
package identity

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// newToken returns a fresh 256-bit opaque token.
func newToken() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("identity: generate token: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

// hashToken returns the SHA-256 hex digest stored in the database.
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
