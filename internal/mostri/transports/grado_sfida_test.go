package transports

import "testing"

func TestParseGradoSfida(t *testing.T) {
	casi := []struct {
		in     string
		atteso float64
		ok     bool
	}{
		{"1/8", 0.125, true},
		{"1/4", 0.25, true},
		{" 1/2 ", 0.5, true},
		{"0.25", 0.25, true},
		{"0,5", 0.5, true},
		{"0", 0, true},
		{"17", 17, true},
		{"1/0", 0, false},
		{"abc", 0, false},
		{"-1", 0, false},
	}
	for _, c := range casi {
		v, ok := ParseGradoSfida(c.in)
		if ok != c.ok || (ok && v != c.atteso) {
			t.Errorf("ParseGradoSfida(%q) = (%v, %v), atteso (%v, %v)", c.in, v, ok, c.atteso, c.ok)
		}
	}
}
