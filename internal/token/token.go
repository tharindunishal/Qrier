// Package token creates and checks the random access token that goes in the
// URL. Only someone who has seen the QR code (or the URL) knows it.
package token

import (
	"crypto/rand"
	"crypto/subtle"
)

// Alphabet holds the characters a token can contain: lowercase letters and
// digits, without the look-alikes 0/o and 1/l. It has exactly 32 characters,
// so each random byte maps to one character without bias (256 is a multiple
// of 32), and every character carries 5 bits of randomness.
const Alphabet = "23456789abcdefghijkmnpqrstuvwxyz"

// Length is the number of characters in a token: 12 × 5 = 60 random bits.
const Length = 12

// New returns a fresh random token.
func New() string {
	b := make([]byte, Length)
	// crypto/rand (not math/rand) is the cryptographically secure source.
	// Since Go 1.24, rand.Read never returns an error: if the OS can't give
	// random bytes, the program stops rather than continue insecurely.
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = Alphabet[b[i]%byte(len(Alphabet))]
	}
	return string(b)
}

// Equal reports whether got matches want. It takes the same time whether
// the first or the last character differs, so an attacker can't guess the
// token one character at a time by measuring response times.
func Equal(got, want string) bool {
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}
