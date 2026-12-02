package logo

import "testing"

// Reference values from CPython: hash(0.5), hash(1.5), hash(2.0), hash(100.25) (= 401 * 2^59 mod 2^61-1 = 2^6+2^5+2^2+2^59).
func TestPyFloatHash(t *testing.T) {
	for v, want := range map[float64]int{0.5: 1152921504606846976, 1.5: 1152921504606846977, 2.0: 2, 100.25: 576460752303423588} {
		if got := pyFloatHash(v); got != want {
			t.Errorf("pyFloatHash(%v) = %d, want %d", v, got, want)
		}
	}
}
