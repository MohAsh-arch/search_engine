# search_engine

A search engine in Go over a static corpus, built from scratch to learn
data structures at implementation depth. Each component is a justified
structural choice, not a library call.

## Components

| # | Topic | Component | Package | Status |
|---|-------|-----------|---------|--------|
| 1 | Binary search and complexity | Posting list lookup | `postings` | Done |
| 2 | Arrays and hash tables | Inverted index | `index` | Planned |
| 3 | Linked lists, stacks, queues | Posting list internals | `postings` | Planned |
| 4 | Trees and B-trees | Trie for prefix autocomplete | `autocomplete` | Planned |
| 5 | Sorting | Ranking by relevance score | `ranking` | Planned |
| 6 | Graphs | Document graph traversal | `graph` | Planned |
| 7 | Recursion and DP | Edit distance for fuzzy matching | `fuzzy` | Planned |

## How each component is documented

1. **Complexity:** derived from an operation count at a concrete n, then Big-O.
2. **Production scenario:** one real system that uses this structure.
3. **Where the naive choice fails:** one scenario where the obvious
   alternative is wrong, and why.

## Component 1: Posting list lookup (`postings`)

A posting list is the sorted list of document IDs that contain a word.
Lookup answers: is document D in this word's list?

`BinarySearch(s []int, target int) (int, bool)` requires `s` sorted ascending.
It returns the index and `true`, or `-1` and `false`.

### Complexity

Worst case (target missing), 2 comparisons per pass (`==`, then `>`):

| n  | passes | comparisons |
|----|--------|-------------|
| 16 | 5      | 10          |
| 32 | 6      | 12          |

Each doubling of n adds one pass, so passes = log2(n) + 1 and
comparisons = 2 * log2(n) + 2. That is **O(log n)**
(for example c = 4, n0 = 2).

`LinearSearch` makes n comparisons in the same case, so O(n).

### Production scenario

Search engines keep posting lists sorted by document ID so that lookups and
multi-word intersections can skip ahead instead of scanning. Lucene-based
systems such as Elasticsearch are built around sorted posting lists.

### Where the naive choice fails

Scanning linearly is fine for tiny lists but wrong for common words, whose
lists can hold millions of IDs. At n = 1,000,000, linear search took
231,637 ns per lookup against 18.75 ns for binary search, about 12,000x
slower. At 10,000 lookups per second, linear search would spend roughly
2.3 seconds of CPU time every second on this one operation.

### Benchmark

Target missing (worst case), Intel i7-12650H, Go benchmark, ns/op:

| n         | linear  | binary |
|-----------|---------|--------|
| 8         | 2.2     | 3.1    |
| 16        | 4.0     | 4.0    |
| 24        | 6.0     | 4.0    |
| 64        | 18.4    | 5.3    |
| 1,024     | 239.5   | 9.7    |
| 1,000,000 | 231,637 | 18.75  |

Linear time doubles when n doubles, matching n comparisons. Binary time adds a
fixed amount per doubling, matching log n passes. The crossover is around
n = 16 on this machine: at small n, binary search pays per-pass costs
(computing `mid`, reassigning `lo` and `hi`, a data-dependent branch) that
a linear scan does not. The crossover is specific to this CPU.

## Development

```
go test ./...
go test -bench=. -run=^$ ./postings
```