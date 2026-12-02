package hand

import "testing"

// Reference values from CPython: random.seed(n); random.random().
func TestRandMatchesCPython(t *testing.T) {
	if got := NewRand(0).Float(); got != 0.8444218515250481 {
		t.Fatalf("seed 0: got %v", got)
	}
	if got := NewRand(42).Float(); got != 0.6394267984578837 {
		t.Fatalf("seed 42: got %v", got)
	}
}

func TestSeedOf(t *testing.T) {
	// "ab": (1*97 + 2*98) * 7919 % 100003 = 20198
	if got := SeedOf("ab"); got != 20198 {
		t.Fatalf("got %d", got)
	}
}
