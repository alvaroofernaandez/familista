package amigo

import (
	"math/rand/v2"
	"testing"
)

func TestDerangeIsAPermutationWithNoFixedPoint(t *testing.T) {
	for n := 3; n <= 12; n++ {
		for seed := uint64(0); seed < 300; seed++ {
			r := rand.New(rand.NewPCG(seed, uint64(n)))
			got := derange(n, r.IntN)
			if len(got) != n {
				t.Fatalf("n=%d seed=%d: len %d", n, seed, len(got))
			}
			seen := make([]bool, n)
			for i, to := range got {
				if to < 0 || to >= n || seen[to] {
					t.Fatalf("n=%d seed=%d: not a permutation: %v", n, seed, got)
				}
				seen[to] = true
				if to == i {
					t.Fatalf("n=%d seed=%d: %d gives to itself: %v", n, seed, i, got)
				}
			}
		}
	}
}

func TestDerangeWithDegenerateRandStillTerminatesAndHoldsTheRules(t *testing.T) {
	for _, rnd := range []func(int) int{func(int) int { return 0 }, func(n int) int { return n - 1 }} {
		got := derange(5, rnd)
		for i, to := range got {
			if to == i {
				t.Errorf("fixed point at %d: %v", i, got)
			}
		}
	}
}
