package mathrandhelper

import (
	"math"
	"testing"
)

// TestNewCryptoRand_Uniformity is a coarse statistical sanity check that
// NewCryptoRand produces uniformly distributed values. It would fail against a
// source that decodes bytes as a variable-length integer (which skews heavily
// toward small values).
func TestNewCryptoRand_Uniformity(t *testing.T) {
	r := NewCryptoRand()
	const n = 100_000

	// Fraction of full-range Uint64 values above the midpoint should be ~0.5.
	var high int
	for range n {
		if r.Uint64() > math.MaxUint64/2 {
			high++
		}
	}
	frac := float64(high) / n
	if frac < 0.45 || frac > 0.55 {
		t.Errorf("fraction of Uint64 above midpoint = %.3f, want ~0.5", frac)
	}
}

// TestNewCryptoRand_Float64Buckets performs a chi-square goodness-of-fit test
// on Float64 values bucketed into equal intervals over [0, 1).
func TestNewCryptoRand_Float64Buckets(t *testing.T) {
	r := NewCryptoRand()
	const (
		buckets = 10
		n       = 100_000
	)
	var counts [buckets]int
	for range n {
		f := r.Float64()
		if f < 0 || f >= 1 {
			t.Fatalf("Float64 out of range: %v", f)
		}
		counts[int(f*buckets)]++
	}

	expected := float64(n) / buckets
	var chiSq float64
	for _, c := range counts {
		d := float64(c) - expected
		chiSq += d * d / expected
	}
	// Critical value for 9 degrees of freedom at p=0.001 is ~27.9. A correct
	// uniform source stays well below this; a badly skewed one blows past it.
	if chiSq > 27.9 {
		t.Errorf("chi-square = %.2f exceeds threshold; distribution not uniform (counts=%v)", chiSq, counts)
	}
}
