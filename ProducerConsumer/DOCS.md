# Producer-Consumer: Code Documentation

## Design

A buffered channel is the shared buffer. The channel handles the locking: the producer blocks when the buffer is full and consumers block when it is empty. When the producer has finished it closes the channel, so the consumers' `range` loops end. A `sync.WaitGroup` waits for both consumers before the `consumed` channel is closed, so `main` knows when to stop.

## API documentation

Generated with `go doc -all -u -cmd .` (run it in the folder to see the latest version).

```text
package main // import "producerconsumer"

Package main is the Producer-Consumer lab: a buffered channel is the shared
buffer between one producer and two consumers.

FUNCTIONS

func consumer(buffer <-chan event, consumed chan<- event, wg *sync.WaitGroup)
    consumer takes events from the buffer until it is closed.

func main()
    main starts the producer and consumers and prints each consumed event.

func producer(buffer chan<- event, count int)
    producer puts count events into the buffer, then closes it. The buffered
    channel is the shared buffer.


TYPES

type event struct {
	id int
}
    event is an item produced and then consumed.

```

