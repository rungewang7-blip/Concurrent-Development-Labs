# Barrier Lab

This program implements a simple barrier using goroutines, a mutex and a
semaphore in Go. All goroutines must finish Part A before any goroutine
starts Part B.

## Requirements

- Go 1.27.0 or newer (see `go.mod`).
- `golang.org/x/sync` for the semaphore (listed in `go.mod`, downloaded
  automatically by `go run`).

## How to Run

Open a terminal in this directory and run:

```sh
go run barrier.go
```

## Expected Result

All goroutines complete Part A before any goroutine starts Part B.

## Files

- `barrier.go`: the barrier program.
- `go.mod`, `go.sum`: Go module and dependency versions.
- `COPYING.GPLv3`: full text of the GNU GPL version 3.

## To Do

- No known errors. The barrier is used once only; the reusable version is in
  [ReusableBarrier](../ReusableBarrier).

## Author

Runge Wang (C00304516), based on Dr. Joseph Kehoe's template.

## Documentation

Code documentation: see [DOCS.md](DOCS.md).

## License

`barrier.go` is based on Dr. Joseph Kehoe's GPL-licensed template and is
licensed under the GNU General Public License version 3 or later. A copy of
version 3 is included in [COPYING.GPLv3](COPYING.GPLv3). The repository's
MIT license does not override the GPL terms applicable to `barrier.go`.

## GitHub

[Barrier lab folder](https://github.com/rungewang7-blip/Concurrent-Development-Labs/tree/main/Barrier)
