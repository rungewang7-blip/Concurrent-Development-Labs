# Reusable Barrier: Code Documentation

## Design

The barrier uses an atomic counter and two turnstiles, each a channel with room for one token. The first turnstile opens when the last goroutine arrives, and each goroutine passes the token on to the next. The second turnstile is closed at the same moment and only opens when the counter drops back to zero, so no goroutine can lap the others and re-enter the barrier early. Using two turnstiles is what lets the same barrier be used in every round.

## API documentation

Generated with `go doc -all -u -cmd .` (run it in the folder to see the latest version).

```text
package main // import "reusablebarrier"

Package main is the Reusable Barrier lab: two turnstiles let the same barrier be
used again in every round.

FUNCTIONS

func main()
    main runs five goroutines through the barrier for three rounds.


TYPES

type barrier struct {
	total      int32
	arrived    atomic.Int32
	turnstile1 chan bool
	turnstile2 chan bool
}
    barrier is a reusable barrier for total goroutines. A buffered channel with
    one token acts as a turnstile.

func newBarrier(total int32) *barrier
    newBarrier makes a barrier for total goroutines.

func (b *barrier) wait()
    wait blocks until all goroutines have arrived, then resets the barrier so it
    can be used again.

```

