# Lab 1 Semaphores: Code Documentation

## Design

Each example uses a buffered Go channel as a semaphore: sending puts a token in, receiving takes one out and waits if there is none. In `signalling`, the second task waits on an empty channel until the first task sends a token. In `rendezvous`, each task sends its own "arrived" signal and then waits for the other's, so neither can reach its second step before both have done their first. In `mutual-exclusion`, a channel holding one token acts as a lock: a goroutine must take the token before changing the counter and puts it back afterwards, so the final total is always 100000.

## API documentation

Generated with `go doc -all -u -cmd .` (run it in the folder to see the latest version).

### `signalling`

```text
package main // import "lab1/signalling"

Package main is the Lab 1 signalling example: the second task waits for a signal
from the first task.

FUNCTIONS

func main()
    main runs the two tasks joined by a signal channel.

```

### `rendezvous`

```text
package main // import "lab1/rendezvous"

Package main is the Lab 1 rendezvous example: A1 and B1 must both finish before
A2 or B2 can start.

FUNCTIONS

func main()
    main runs the two tasks, each signalling the other before going on.

```

### `mutual-exclusion`

```text
package main // import "lab1/mutual-exclusion"

Package main is the Lab 1 mutual exclusion example: a channel with one token
works as a semaphore so only one goroutine changes total at a time.

FUNCTIONS

func main()
    main starts 100 goroutines that each add 1000 to a shared counter.

```

