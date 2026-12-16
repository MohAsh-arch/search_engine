# search_engine

A search engine in Go over a static corpus, built from scratch to learn
data structures at implementation depth. Each component is a justified
structural choice, not a library call.

## Components

| # | Topic | Component | Package | Status |
|---|-------|-----------|---------|--------|
| 1 | Binary search and complexity | Posting list lookup | `postings` | In progress |
| 2 | Arrays and hash tables | Inverted index | `index` | Planned |
| 3 | Linked lists, stacks, queues | Posting list internals | `postings` | Planned |
| 4 | Trees and B-trees | Trie for prefix autocomplete | `autocomplete` | Planned |
| 5 | Sorting | Ranking by relevance score | `ranking` | Planned |
| 6 | Graphs | Document graph traversal | `graph` | Planned |
| 7 | Recursion and DP | Edit distance for fuzzy matching | `fuzzy` | Planned |

## How each component is documented

Every component answers three questions:

1. **Complexity:** derived from an actual operation count at a concrete n,
   then stated as Big-O.
2. **Production scenario:** one real system where this structure is used.
3. **Where the naive choice fails:** one scenario where the obvious
   alternative would be wrong, and why.

## Component 1: Posting list lookup (`postings`)

A posting list is the sorted list of document IDs that contain a word.
Lookup checks whether a document ID is in that list.

- **Complexity:** TODO (operation count at n = 16, then the formula, then the class)
- **Production scenario:** TODO
- **Where the naive choice fails:** TODO
- **Benchmark:** TODO (binary search vs linear search, with the crossover n)

## Development

```
go test ./...
go test -bench=. ./postings
```