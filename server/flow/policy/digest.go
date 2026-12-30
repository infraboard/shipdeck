package policy

import (
	"crypto/sha256"
	"encoding/hex"
)

func digestBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
