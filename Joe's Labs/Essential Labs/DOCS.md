# Go Concurrency Essentials: Code Documentation

## Design

Each file is a separate small program showing one tool. `atomic.go` and
`mutex.go` both stop lost updates to a shared counter: one with an atomic add,
the other by holding a `sync.Mutex` around each update. `signalling.go` makes
two goroutines meet at an unbuffered channel. `semaphore.go` builds a counting
semaphore from a buffered channel so that at most five tasks run at once, and
`sem-ex.go` does the same job with the `golang.org/x/sync/semaphore` package.

## Functions

Every file has its own `main`, so `go doc` cannot document the folder as one
package. The functions in each file are:

- `atomic.go`
  - `addsAtomic(n, total)`: adds 1 to `total` n times using an atomic add.
  - `main()`: starts 10 goroutines and prints the final total.
- `mutex.go`
  - `adds(n, theLock)`: adds 1 to `total` n times, holding the lock for each update.
  - `main()`: starts 10 goroutines and prints the final total.
- `signalling.go`
  - `main()`: runs two tasks that meet at an unbuffered channel.
- `semaphore.go`
  - `semaphore`: a struct holding a buffered channel.
  - `Init(sem, maxGoroutines)`: sets how many goroutines may run at once.
  - `Acquite(sem)`: takes a slot, waiting if none is free.
  - `Release(sem)`: gives a slot back.
  - `main()`: runs 20 tasks, at most five at a time.
- `sem-ex.go`
  - `main()`: uses a weighted semaphore as a worker pool to compute Collatz steps.
  - `collatzSteps(n)`: returns the number of Collatz steps from n to 1.
