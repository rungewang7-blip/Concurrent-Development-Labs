# Readers-Writers

Five readers and three writers share one number. Many readers may read at the
same time, but a writer must be alone. A turnstile makes new readers wait
behind a waiting writer, so writers cannot be starved by a steady stream of
readers.

## Requirements

- Go 1.23 or newer (see `go.mod`). Only the standard library is used.

## How to Run and Test

From this directory:

```sh
go run .
go test
```

## Expected Result

Readers print the value they read and writers print the new value. The order
varies, but the program always finishes with `Final value: 9` (three writers
each write three times).

## Files

- `main.go`: the readers-writers lock and the program that uses it.
- `main_test.go`: checks that a writer never shares the data with anyone else.
- `go.mod`: Go module and version.

## To Do

- No known errors.
- No official starter code was given; confirm with the lecturer that this
  solution covers the task.

## Author

Runge Wang (C00304516)

## Source

Based on the 1 October 2026 class discussion on the readers-writers problem
and writer starvation.

## Documentation

Code documentation: see [DOCS.md](DOCS.md).

## License

Written by Runge Wang (C00304516). Licensed under the MIT License; see the
repository [LICENSE](../LICENSE).

## GitHub

[Readers-Writers lab folder](https://github.com/rungewang7-blip/Concurrent-Development-Labs/tree/main/ReadersWriters)
