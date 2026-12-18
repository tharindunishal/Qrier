package units

import "testing"

func TestBytes(t *testing.T) {
	tests := map[int64]string{
		0:             "0 B",
		999:           "999 B",
		1000:          "1.0 KB",
		1_500_000:     "1.5 MB",
		999_960_000:   "1.0 GB", // rounds up into the next unit, not "1000.0 MB"
		4_700_000_000: "4.7 GB",
	}
	for n, want := range tests {
		if got := Bytes(n); got != want {
			t.Errorf("Bytes(%d) = %q, want %q", n, got, want)
		}
	}
}
