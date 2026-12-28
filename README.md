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

An edit copies only the path from the root to the affected key. The cost of creating a branch or undoing a change therefore does not depend on the number of unrelated entries. Discarding a root releases the nodes that no other view shares.

`Range` visits keys in `[start, end)` in ascending byte order. The tree does not persist data and does not copy the values it stores, so values must be immutable.

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.
- The `galben-storage` module version pinned in `go.mod`, from the module cache or a configured proxy, or its sibling checkout in a local Go workspace.

## Testing

Run from this repository directory:

```sh
go test ./...
```

The tests cover rotations, range boundaries, snapshots and random edit sequences on independent branches.

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
