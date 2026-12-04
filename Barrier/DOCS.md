# Barrier: Code Documentation

## Design

A counter protected by a `sync.Mutex` records how many goroutines have finished Part A. A weighted semaphore with one permit starts closed (`main` acquires it first). Every goroutine except the last waits on the semaphore. The last one to arrive releases it, and each goroutine that gets through releases it again for the next one (a turnstile). The mutex stops two goroutines changing the counter at the same time.

## API documentation

Generated with `go doc -all -u -cmd .` (run it in the folder to see the latest version).

```text
package main // import "barrier"

Package main is the Barrier lab: a mutex-protected counter and a semaphore make
every goroutine finish Part A before any starts Part B.

FUNCTIONS

func doStuff(goNum int, wg *sync.WaitGroup, counter *int,
	theLock *sync.Mutex, sem *semaphore.Weighted,
	totalRoutines int, ctx context.Context) bool
    Place a barrier in this function --use Mutex's and Semaphores

    doStuff does Part A, waits at the barrier, then does Part B. The last
    goroutine to arrive opens the semaphore for the others.

func main()
    main closes the barrier, starts the goroutines and waits for them.

```

