# galben-storage-memory

Implements an immutable in-memory AVL tree for Galben storage views.

This repository is an internal Go module of the Galben node (`galben.org/node/internal/storage/memory`).

## Features

- Generic key-value lookups and ordered iteration
- Copy-on-write insertions and deletions
- Independent snapshots for state validation

## Usage

`New[V]()` returns an empty `storage.View[V]`. Keep the result of every `Put` and `Delete`, since the original view does not change.

```go
empty := memory.New[int]()
a := empty.Put("x", 1)
b := a.Put("x", 2) // a still returns 1
```

Keeping a view or switching back to a saved view takes O(1) time. With n entries, `Get`, `Put` and `Delete` take O(log n) key comparisons. Each edit copies O(log n) nodes and shares untouched subtrees. Nodes become eligible for garbage collection when no live view references them.

`Range` visits keys in `[start, end)` in ascending byte order and stops when the visitor returns `false`. It examines O(log n + k) nodes for k visited entries.

The tree does not persist data or deep-copy stored values. Values must be immutable. Multiple goroutines can read the same view and derive independent branches concurrently. If a goroutine replaces a shared view variable, synchronize reads and writes to that variable.

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.
- The `galben-storage` module version pinned in `go.mod`, from the module cache or a configured proxy, or its sibling checkout in a local Go workspace.

## Testing

Run from this repository directory:

```sh
go test ./...
```

To check concurrent access, run `go test -race ./...`.

The tests cover AVL balance after each edit, snapshots, binary key ranges, early termination, subtree pruning and concurrent branches.

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
