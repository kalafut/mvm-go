package mwm

import (
	"math"
	"math/big"
	"math/rand/v2"
	"reflect"
	"testing"
)

func TestWeightArithmetic(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	ws := []Weight{{}, NewWeight(1), NewWeight(-1), NewWeight(math.MaxInt64),
		NewWeight(math.MinInt64), {Lo: math.MaxUint64}, {Hi: 1}, {Hi: -1}}
	for range 200 {
		ws = append(ws, Weight{Hi: rng.Int64()>>2 - 1<<60, Lo: rng.Uint64()})
	}
	for _, a := range ws {
		for _, b := range ws {
			x, y := a.big(), b.big()
			if got, want := a.Add(b).big(), new(big.Int).Add(x, y); got.Cmp(want) != 0 {
				t.Fatalf("%v + %v = %v, want %v", a, b, got, want)
			}
			if got, want := a.Sub(b).big(), new(big.Int).Sub(x, y); got.Cmp(want) != 0 {
				t.Fatalf("%v - %v = %v, want %v", a, b, got, want)
			}
			if got, want := a.Less(b), x.Cmp(y) < 0; got != want {
				t.Fatalf("%v < %v = %v, want %v", a, b, got, want)
			}
		}
		if got := a.Add(a).half(); got != a {
			t.Fatalf("half of twice %v = %v", a, got)
		}
	}
	if got := NewWeight(math.MinInt64).String(); got != "-9223372036854775808" {
		t.Errorf("String() = %s", got)
	}
}

// Scaling every weight by 2^k doesn't change which matching is best, so the
// matcher must return the same one when the weights no longer fit in 64 bits.
func TestWideWeights(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 8))
	for trial := range 500 {
		n := 2 + rng.IntN(15)
		var small, wide []GraphEdge
		for i := range n {
			for j := i + 1; j < n; j++ {
				x := NewWeight(1 + rng.Int64N(1000))
				small = append(small, GraphEdge{Node1: int64(i), Node2: int64(j), Weight: x})
				for range 100 {
					x = x.Add(x)
				}
				wide = append(wide, GraphEdge{Node1: int64(i), Node2: int64(j), Weight: x})
			}
		}
		maxCard := trial%2 == 0
		want := NewMaximumWeightedMatching().MaxWeightMatching(small, maxCard)
		got := NewMaximumWeightedMatching().MaxWeightMatching(wide, maxCard)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("trial %d: got %v, want %v", trial, got, want)
		}
	}
}
