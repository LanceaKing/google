package play

import "testing"

func TestCardinal(t *testing.T) {
	tests := map[uint64]string{
		999:         "999",
		1000:        "1.00 thousand",
		601_690_000: "601.69 million",
	}
	for value, want := range tests {
		if got := formatCardinal(value); got != want {
			t.Errorf("formatCardinal(%d) = %q, want %q", value, got, want)
		}
	}
}

func TestSize(t *testing.T) {
	tests := map[uint64]string{
		1:          "1 byte",
		1000:       "1.00 kilobyte",
		73_240_000: "73.24 megabyte",
	}
	for value, want := range tests {
		if got := formatSize(value); got != want {
			t.Errorf("formatSize(%d) = %q, want %q", value, got, want)
		}
	}
}
