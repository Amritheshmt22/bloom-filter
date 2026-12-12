package bloom

import (
	"fmt"
	"testing"
)

func TestNoFalseNegatives(t *testing.T) {
	f := New(10000, 0.01)
	for i := 0; i < 10000; i++ {
		f.Add(fmt.Sprintf("item-%d", i))
	}
	for i := 0; i < 10000; i++ {
		if !f.Test(fmt.Sprintf("item-%d", i)) {
			t.Fatalf("item-%d reported absent after being added", i)
		}
	}
}

func TestEmptyFilterSaysAbsent(t *testing.T) {
	f := New(100, 0.01)
	if f.Test("anything") {
		t.Fatal("an empty filter must report everything absent")
	}
	if f.Len() != 0 {
		t.Fatalf("Len = %d, want 0", f.Len())
	}
}

func TestParametersAreSane(t *testing.T) {
	cases := []struct {
		capacity int
		rate     float64
	}{
		{1, 0.01},
		{100, 0.01},
		{100000, 0.01},
		{100000, 0.001},
		{1000, 0.1},
	}
	for _, c := range cases {
		f := New(c.capacity, c.rate)
		stats := f.Stats()
		if stats.Bits < 64 {
			t.Errorf("capacity %d: bits = %d, want at least 64", c.capacity, stats.Bits)
		}
		if stats.HashFunctions < 1 || stats.HashFunctions > 30 {
			t.Errorf("capacity %d: k = %d, out of range", c.capacity, stats.HashFunctions)
		}
		// A tighter rate must cost more bits.
		if c.rate == 0.001 {
			loose := New(c.capacity, 0.01)
			if stats.Bits <= loose.Stats().Bits {
				t.Errorf("0.001 rate should need more bits than 0.01")
			}
		}
	}
}

func TestFalsePositiveRateStaysNearTarget(t *testing.T) {
	const capacity = 10000
	const target = 0.01
	f := New(capacity, target)
	for i := 0; i < capacity; i++ {
		f.Add(fmt.Sprintf("present-%d", i))
	}

	// Items that were never added: every "present" answer here is a false positive.
	const trials = 20000
	falsePositives := 0
	for i := 0; i < trials; i++ {
		if f.Test(fmt.Sprintf("absent-%d", i)) {
			falsePositives++
		}
	}
	rate := float64(falsePositives) / float64(trials)
	if rate > target*3 {
		t.Fatalf("observed false-positive rate %.4f is far above the %.2f target", rate, target)
	}
	if rate > 0.05 {
		t.Fatalf("observed false-positive rate %.4f is too high", rate)
	}
}

func TestFillRatioGrowsAndEstimateTracksIt(t *testing.T) {
	f := New(1000, 0.01)
	before := f.Stats()
	if before.FillRatio != 0 {
		t.Fatalf("fill ratio of an empty filter = %v, want 0", before.FillRatio)
	}

	for i := 0; i < 500; i++ {
		f.Add(fmt.Sprintf("x-%d", i))
	}
	after := f.Stats()
	if after.FillRatio <= 0 || after.FillRatio >= 1 {
		t.Fatalf("fill ratio = %v, want something between 0 and 1", after.FillRatio)
	}
	if after.EstFPRate <= 0 {
		t.Fatalf("estimated false-positive rate = %v, want > 0", after.EstFPRate)
	}
	if after.Items != 500 {
		t.Fatalf("items = %d, want 500", after.Items)
	}
}

func TestDuplicateAddsStillReportPresent(t *testing.T) {
	f := New(10, 0.01)
	for i := 0; i < 5; i++ {
		f.Add("same")
	}
	if !f.Test("same") {
		t.Fatal("duplicate adds must still test present")
	}
	if f.Len() != 5 {
		t.Fatalf("Len = %d, want 5 (it counts adds, not distinct items)", f.Len())
	}
}

func TestDeterministicAcrossFilters(t *testing.T) {
	first := New(1000, 0.01)
	second := New(1000, 0.01)
	for i := 0; i < 200; i++ {
		item := fmt.Sprintf("v-%d", i)
		first.Add(item)
		second.Add(item)
	}
	for i := 0; i < 200; i++ {
		item := fmt.Sprintf("v-%d", i)
		if first.Test(item) != second.Test(item) {
			t.Fatalf("filters disagree on %q; hashing must be deterministic", item)
		}
	}
	if first.Stats().FillRatio != second.Stats().FillRatio {
		t.Fatal("identical contents should give identical fill ratios")
	}
}
