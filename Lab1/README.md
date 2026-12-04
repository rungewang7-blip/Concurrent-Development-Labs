# Lab 1 Semaphores

Three small Go examples based on Dr Joseph Kehoe's semaphore lecture:

- `signalling`: the second task waits for a signal from the first.
- `rendezvous`: A1 and B1 must both finish before A2 or B2 starts.
- `mutual-exclusion`: a one-token channel protects a shared counter.

The buffered channels act as simple semaphores. Run these commands from the
`Lab1` directory:

```sh
go run ./signalling
go run ./rendezvous
go run ./mutual-exclusion
```

The counter should finish at 100000. The order of A1 and B1 can vary, as can
the order of A2 and B2.

The supplied 2023 lecture asks for C/C++, a Makefile and Doxygen. These examples
use Go, following the current preference discussed for the labs; whether the
older submission instructions still apply needs to be checked with the lecturer.

## Requirements

- Go 1.23 or newer (see `go.mod`). Only the standard library is used.

## Files

- `signalling/main.go`: signalling example.
- `rendezvous/main.go`: rendezvous example.
- `mutual-exclusion/main.go`: mutual exclusion example.
- `go.mod`: Go module and version.

## To Do

- No known errors.
- Confirm with the lecturer that Go is accepted instead of C/C++.

## Author

Runge Wang (C00304516)

## Documentation

Code documentation: see [DOCS.md](DOCS.md).

## License

Written by Runge Wang (C00304516). Licensed under the MIT License; see the
repository [LICENSE](../LICENSE). The tasks come from Dr Joseph Kehoe's
semaphore lecture; no template code was copied.

## GitHub

[Lab 1 folder](https://github.com/rungewang7-blip/Concurrent-Development-Labs/tree/main/Lab1)
