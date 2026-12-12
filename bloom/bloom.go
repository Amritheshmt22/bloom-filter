// Package bloom implements a Bloom filter: a compact set that can say
// "definitely not present" or "probably present".
//
// The trade it makes is memory for certainty. A filter holding a million
// items at a 1% false-positive rate needs about 1.2 MB, against tens of
// megabytes for the strings themselves - and it never returns a false
// negative, so it is safe to use as a gate in front of a real lookup.
//
// Two parameters matter:
//
//	m - how many bits the filter has
//	k - how many hash functions each item uses
//
// Both are derived from the capacity and the target false-positive rate using
// the standard formulas (m = -n·ln p / (ln 2)², k = (m/n)·ln 2), so callers say
// what they need rather than how to build it.
package bloom

import (
	"hash/fnv"
	"math"
)

// Filter is a Bloom filter. It is not safe for concurrent writes; give each
// goroutine its own filter or guard it with a mutex.
type Filter struct {
	bits  []uint64
	m     uint64 // number of bits
	k     int    // number of hash functions
	items uint64 // number of Add calls
}

// Stats describes a filter's shape and how full it is.
type Stats struct {
	Bits          uint64  `json:"bits"`
	HashFunctions int     `json:"hash_functions"`
	Items         uint64  `json:"items"`
	FillRatio     float64 `json:"fill_ratio"`
	EstFPRate     float64 `json:"estimated_false_positive_rate"`
}

// New builds a filter sized for capacity items at the given false-positive
// rate. A capacity below 1 is treated as 1; a rate outside (0,1) is clamped.
func New(capacity int, falsePositiveRate float64) *Filter {
	if capacity < 1 {
		capacity = 1
	}
	if falsePositiveRate <= 0 || falsePositiveRate >= 1 {
		falsePositiveRate = 0.01
	}

	n := float64(capacity)
	ln2 := math.Ln2
	m := uint64(math.Ceil(-n * math.Log(falsePositiveRate) / (ln2 * ln2)))
	if m < 64 {
		m = 64
	}
	k := int(math.Round(float64(m) / n * ln2))
	if k < 1 {
		k = 1
	}
	if k > 30 {
		k = 30
	}
	return &Filter{
		bits: make([]uint64, (m+63)/64),
		m:    m,
		k:    k,
	}
}

// Add inserts an item.
func (f *Filter) Add(item string) {
	h1, h2 := hashPair(item)
	for i := 0; i < f.k; i++ {
		pos := (h1 + uint64(i)*h2) % f.m
		f.bits[pos/64] |= 1 << (pos % 64)
	}
	f.items++
}

// Test reports whether the item may be present. False means it is definitely
// absent; true means it is probably present.
func (f *Filter) Test(item string) bool {
	h1, h2 := hashPair(item)
	for i := 0; i < f.k; i++ {
		pos := (h1 + uint64(i)*h2) % f.m
		if f.bits[pos/64]&(1<<(pos%64)) == 0 {
			return false
		}
	}
	return true
}

// Len reports how many items have been added.
func (f *Filter) Len() uint64 { return f.items }

// Stats reports the filter's shape, fill ratio and the false-positive rate
// predicted by the current fill: p ≈ (bits set / total bits)^k.
func (f *Filter) Stats() Stats {
	var set uint64
	for _, word := range f.bits {
		set += uint64(popcount(word))
	}
	fill := float64(set) / float64(f.m)
	return Stats{
		Bits:          f.m,
		HashFunctions: f.k,
		Items:         f.items,
		FillRatio:     fill,
		EstFPRate:     math.Pow(fill, float64(f.k)),
	}
}

// hashPair returns two independent 64-bit hashes of the item. Two is enough:
// Kirsch and Mitzenmacher showed that h1 + i·h2 for i in [0,k) behaves like k
// independent hash functions, at the cost of two hashes instead of k.
func hashPair(item string) (uint64, uint64) {
	first := fnv.New64a()
	_, _ = first.Write([]byte(item))

	second := fnv.New64()
	_, _ = second.Write([]byte(item))

	h2 := second.Sum64() | 1 // an odd step visits every bucket before repeating
	return first.Sum64(), h2
}

func popcount(x uint64) int {
	count := 0
	for x != 0 {
		x &= x - 1
		count++
	}
	return count
}
