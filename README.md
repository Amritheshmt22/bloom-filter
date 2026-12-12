# bloom-filter

A Bloom filter in Go, standard library only: a set that answers "definitely
not here" or "probably here" in a couple of bytes per item.

```
$ go run ./cmd/bloomfilter -n 100000 -p 0.01 -trials 50000 -query hello,item-5
inserted 100000 items
filter: 958506 bits (117.0 KiB), 7 hash functions, fill 51.9%
estimated false-positive rate: 1.0079%
measured  false-positive rate: 1.0540% over 50000 absent items
bytes per item: 1.20
  hello                definitely absent
  item-5               probably present
```

That is 100,000 strings held in 117 KiB, with the measured error rate landing
on the 1% target.

## What it does

- `bloom.New(capacity, falsePositiveRate)` sizes the filter from what you need
  rather than making you pick bit counts: `m = -n·ln p / (ln 2)²` bits and
  `k = (m/n)·ln 2` hash functions.
- `Add(item)` sets `k` bits. `Test(item)` checks those `k` bits: if any is
  clear the item is definitely absent, if all are set it is probably present.
- `Stats()` reports bits, hash functions, items, fill ratio, and the
  false-positive rate predicted by the current fill (`fill^k`).
- A CLI that inserts `n` generated items (or a real word list), measures the
  actual false-positive rate against items that were never added, and prints
  bytes per item.

There are no false negatives, ever. That is what makes it safe as a gate in
front of an expensive lookup: "absent" means skip the lookup, "present" means
go and check for real.

## How it works

```
item ──▶ h1, h2 ──▶ positions (h1 + i·h2) mod m  for i in [0,k)
                          │
                          ▼
                    set those k bits  ──▶  Test = are all k bits set?
```

Three details that make it work:

**Two hashes stand in for k.** Rather than computing `k` independent hashes,
the filter uses FNV-1a twice and derives `k` positions as `h1 + i·h2`. Kirsch
and Mitzenmacher showed this behaves like `k` independent functions, so the
cost is two hashes per item instead of seven (for `k=7`). The second hash is
forced odd so the step through the bit space is coprime with the size and
visits every bucket before repeating.

**The parameters come from the target rate.** A 1% filter needs about 9.6 bits
per item and 7 hash functions; a 0.1% filter needs about 14.4 bits and 10.
`New` computes both, so the caller states a requirement instead of tuning
constants by hand.

**Fill ratio predicts the error rate.** After inserting `n` items the expected
fill is `1 - e^(-kn/m)`, and the false-positive rate is `fill^k`. `Stats`
reports both, which is how you notice a filter that has been over-filled: the
error rate climbs steeply once the fill passes about half.

## Key files

| File | What is inside |
| --- | --- |
| `bloom/bloom.go` | `Filter`, `New`, `Add`, `Test`, `Stats`, the double-hashing helper and a popcount. |
| `bloom/bloom_test.go` | 7 tests: no false negatives, empty filter, parameter sanity, measured error rate, fill growth, duplicates, determinism. |
| `cmd/bloomfilter/main.go` | The CLI: generate or load items, measure accuracy, query specific strings, `-json` output. |
| `go.mod` | Module definition. No dependencies. |

## How to run

Needs Go 1.22 or newer.

```bash
# generate 100k items at a 1% target and measure the real error rate
go run ./cmd/bloomfilter -n 100000 -p 0.01 -trials 50000

# use a real word list and ask about specific strings
go run ./cmd/bloomfilter -words /usr/share/dict/words -p 0.001 -query hello,world

# machine-readable
go run ./cmd/bloomfilter -n 10000 -json

# tests
go test ./...
go test -v ./...     # per-test output
```

## What I learned

- **The error rate is a measurement, not a promise.** The formulas give the
  expected rate; the only honest way to claim 1% is to insert `n` items and
  test `m` items that were never added. The CLI does exactly that, which is why
  the README quotes 1.05% rather than 1%.
- **Bytes per item is the whole point.** 1.2 bytes per string versus roughly
  20-30 bytes for the strings themselves is what buys the filter its place in a
  cache or a database read path.
- **Fill ratio is the early warning.** A filter sized for 100k items still
  works at 50k, but the false-positive rate is far below target; push it to
  500k and it saturates and starts answering "probably present" to everything.
  Reporting `fill^k` makes that visible.
- **Two hashes are enough, and odd matters.** A zero step in `h1 + i·h2` would
  set the same bit `k` times, and an even step with an even-sized bit space
  would only touch half the buckets. Forcing the step odd removes the second
  problem for free.

## Limits and next steps

- Not safe for concurrent writes (a `sync.Mutex` or a sharded filter is the fix).
- Cannot delete: clearing a bit would break other items. A counting Bloom
  filter or a cuckoo filter supports removal.
- `Len()` counts `Add` calls, not distinct items - the filter does not know the
  difference, and that is the trade it makes for its size.
- No serialisation yet.
- Next steps: a counting variant with removal, a cuckoo filter for a better
  lookup-to-space ratio, and a sharded version safe for concurrent use.

## AI assistance

Built with an AI pair programmer (Instinct) writing code, tests and this README
alongside me. The design, the measurements and running the tests were done in
the same session. Treat it as AI-assisted work, not purely hand-written code.
