# Producer–Consumer

A producer creates 20 numbered events and places them in a buffered channel.
Two consumers take events from the shared buffer. Once production is finished,
the channel closes and the program waits for both consumers to finish.

## Run and test

From this directory:

```sh
go run .
go test -timeout 20s
go test -race -timeout 20s
```

The output contains each event number from 0 to 19 once; the order can vary.
Go 1.23 or newer is required. The program uses only the standard library.

## Files and source

- `main.go`: event, producer, consumer, and shared buffer.
- `main_test.go`: checks that every event is consumed exactly once.
- `go.mod`: Go module and version.

The producer, consumer, event and buffer ideas come from Dr Joseph Kehoe's
C++ lab skeleton. I wrote this version in Go. It uses a buffer of 5 and two
consumers so the output is short and easy to follow; the numbers are
constants in `main.go` and can be changed.

## To Do

- No known errors.

## Author

Runge Wang (C00304516)

## Documentation

Code documentation: see [DOCS.md](DOCS.md).

## License

Written by Runge Wang (C00304516). Licensed under the MIT License; see the
repository [LICENSE](../LICENSE).

## GitHub

[Producer-Consumer lab folder](https://github.com/rungewang7-blip/Concurrent-Development-Labs/tree/main/ProducerConsumer)
