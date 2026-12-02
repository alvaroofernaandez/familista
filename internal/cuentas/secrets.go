package cuentas

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"math/big"
)

// newToken returns 32 random bytes, base64url-encoded without padding.
func newToken() string {
	b := make([]byte, 32)
	rand.Read(b) // never fails (crypto/rand panics on failure since Go 1.24)
	return base64.RawURLEncoding.EncodeToString(b)
}

// newCode returns a uniformly random 6-digit code.
func newCode() string {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%06d", n.Int64())
}

func hash(s string) []byte {
	h := sha256.Sum256([]byte(s))
	return h[:]
}

// codeHash binds a code to its login row (salted with the row's token hash),
// so equal codes of different rows hash differently.
func codeHash(tokenHash []byte, code string) []byte {
	h := sha256.New()
	h.Write(tokenHash)
	h.Write([]byte(code))
	return h.Sum(nil)
}
