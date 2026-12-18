package line

import "testing"

func TestDecodeInitString(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{`ATE0\12AT+MS=103,1\12ATS0=1\12`, "ATE0\nAT+MS=103,1\nATS0=1\n"},
		{`A\\B`, `A\B`},
		{`A\101B`, "AAB"},
		{`A\1B`, "A\x01B"},
		{`A\nB`, `A\nB`},
	}
	for _, tt := range tests {
		if got := decodeInitString(tt.in); got != tt.want {
			t.Errorf("decodeInitString(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestPrepareInitString(t *testing.T) {
	if got := prepareInitString(`ATE0\12`); got != "ATE0\nATS0=1\n" {
		t.Errorf("prepareInitString without S0 = %q", got)
	}
	if got := prepareInitString(`ATE0\12ATS0=3\12`); got != "ATE0\nATS0=3\n" {
		t.Errorf("prepareInitString with S0 = %q", got)
	}
	if got := prepareInitString(`ATE0\12ATS0=0\12AT+MS=103,1`); got != "ATE0\nATS0=0\nAT+MS=103,1\n" {
		t.Errorf("prepareInitString explicit disable = %q", got)
	}
}
