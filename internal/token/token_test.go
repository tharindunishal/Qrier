package token

import (
	"strings"
	"testing"
)

func TestAlphabet(t *testing.T) {
	if len(Alphabet) != 32 {
		t.Fatalf("alphabet has %d characters, want 32 (needed for unbiased mapping)", len(Alphabet))
	}
	for _, c := range "0O1lI" {
		if strings.ContainsRune(Alphabet, c) {
			t.Errorf("alphabet contains ambiguous character %q", c)
		}
	}
}

func TestNew(t *testing.T) {
	seen := map[string]bool{}
	for range 1000 { // "range over an int" loops 1000 times (Go 1.22+)
		tok := New()
		if len(tok) != Length {
			t.Fatalf("token %q has length %d, want %d", tok, len(tok), Length)
		}
		for _, c := range tok {
			if !strings.ContainsRune(Alphabet, c) {
				t.Fatalf("token %q contains %q, which is not in the alphabet", tok, c)
			}
		}
		if seen[tok] {
			t.Fatalf("duplicate token %q", tok)
		}
		seen[tok] = true
	}
}

func TestEqual(t *testing.T) {
	tests := []struct {
		got, want string
		ok        bool
	}{
		{"abcdefghjkmn", "abcdefghjkmn", true},
		{"abcdefghjkmN", "abcdefghjkmn", false}, // case matters
		{"abcdefghjkm", "abcdefghjkmn", false},  // too short
		{"abcdefghjkmnp", "abcdefghjkmn", false},
		{"", "abcdefghjkmn", false},
	}
	for _, tt := range tests {
		if Equal(tt.got, tt.want) != tt.ok {
			t.Errorf("Equal(%q, %q) = %v, want %v", tt.got, tt.want, !tt.ok, tt.ok)
		}
	}
}
