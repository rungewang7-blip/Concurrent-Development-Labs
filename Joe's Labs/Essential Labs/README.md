# Go Concurrency Essentials

These examples practise basic concurrency in Go:

- `atomic.go`: updates a shared counter using atomic operations.
- `mutex.go`: protects a shared counter using a mutex.
- `signalling.go`: synchronises two goroutines using a channel.
- `semaphore.go`: uses a buffered channel to limit concurrent tasks.
- `sem-ex.go`: uses a semaphore to limit concurrent Collatz calculations.

## Requirements

- Go 1.27.0 or newer, as specified in `go.mod`.
- `golang.org/x/sync`, used by `sem-ex.go` and listed in `go.mod`.

## Running the examples

Open a terminal in this directory and run each example separately:

```sh
go run atomic.go
go run mutex.go
go run signalling.go
go run semaphore.go
go run sem-ex.go
```

Each file has its own `main` function, so the files cannot be built together
as one package. The atomic and mutex examples should both print `10000` as
their final result. The order of output from concurrent tasks can vary.

The examples are based on the materials provided by Dr Joseph Kehoe.

## To Do

- No known errors.

## Author

Runge Wang (C00304516)

## Documentation

Code documentation: see [DOCS.md](DOCS.md).

## License and sources

- `atomic.go`, `mutex.go`, `signalling.go` and `semaphore.go` are Dr Joseph
  Kehoe's lab examples. The supplied files do not state a license.
- My change is the semaphore struct with `Init`, `Acquite` and `Release` in
  `semaphore.go`. My changes are licensed under the MIT License; see the
  repository [LICENSE](../../LICENSE).
- `sem-ex.go` is the worker-pool example from the `golang.org/x/sync/semaphore`
  package, copyright The Go Authors, under a BSD-style license
  (https://cs.opensource.google/go/x/sync/+/master:LICENSE).

## GitHub

[Go Concurrency Essentials lab folder](https://github.com/rungewang7-blip/Concurrent-Development-Labs/tree/main/Joe%27s%20Labs/Essential%20Labs)
