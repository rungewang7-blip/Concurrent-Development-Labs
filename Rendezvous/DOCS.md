# Rendezvous: Code Documentation

## Design

Two unbuffered channels are used. Each goroutine sends on `arrived` after Part A and then blocks on `release`. `main` receives one `arrived` message per goroutine, so it only continues when every goroutine has finished Part A. It then sends one `release` message per goroutine, letting them all start Part B. Because nobody can receive from `release` before `main` sends, no goroutine can start Part B early.

## API documentation

Generated with `go doc -all -u -cmd .` (run it in the folder to see the latest version).

```text
package main // import "rendezvous"

Package main is the Rendezvous lab.

This program implements a rendezvous using Go channels.
All goroutines must finish Part A before they can start Part B.
--------------------------------------------

FUNCTIONS

func WorkWithRendezvous(
	wg *sync.WaitGroup,
	Num int,
	arrived chan bool,
	release chan bool,
) bool
    WorkWithRendezvous does Part A, reports to main, waits to be released,
    then does Part B.

func main()
    main waits for every goroutine to arrive, then releases them all.

```

