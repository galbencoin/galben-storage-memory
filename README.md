# galben-storage-memory

Implements an immutable in-memory AVL tree for Galben storage views.

This repository is an internal Go module of the Galben node (`galben.org/node/internal/storage/memory`).

## Features

- Generic key-value lookups and ordered iteration
- Copy-on-write insertions and deletions
- Independent snapshots for state validation

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.
- The related Galben modules in sibling directories, using the shared Go workspace.

## Testing

Run from this repository directory:

```sh
go test ./...
```

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
