# Readers-Writers: Code Documentation

## Design

`roomEmpty` is a channel with one token that whoever is using the data holds. A writer takes it for itself. The first reader takes it for all the readers, and the last reader to leave gives it back; `readCount` counts the readers and is protected by `mutex`. Without anything else a steady stream of readers could keep the room busy for ever and starve the writers. The `turnstile` mutex fixes this: every reader passes through it, and a waiting writer holds it, so new readers queue behind the writer until it has finished.

## API documentation

Generated with `go doc -all -u -cmd .` (run it in the folder to see the latest version).

```text
package main // import "readerswriters"

Package main is the Readers-Writers lab.

Author: Runge Wang (C00304516). License: MIT, see ../LICENSE.

Many readers may read at the same time, but a writer must be alone. A turnstile
stops writers from starving: once a writer is waiting, new readers queue behind
it.

FUNCTIONS

func main()
    main starts five readers and three writers that share one number.


TYPES

type rwLock struct {
	mutex     sync.Mutex // protects readCount
	readCount int        // number of readers inside
	roomEmpty chan bool  // one token: taken while someone uses the data
	turnstile sync.Mutex // a waiting writer holds this so new readers wait
}
    rwLock holds the locks shared by readers and writers.

func newRWLock() *rwLock
    newRWLock makes a lock with the room empty.

func (l *rwLock) endRead()
    endRead lets a reader out. The last reader frees the room.

func (l *rwLock) endWrite()
    endWrite frees the room and the turnstile.

func (l *rwLock) startRead()
    startRead lets a reader in. The first reader takes the room.

func (l *rwLock) startWrite()
    startWrite holds the turnstile and waits until the room is empty.

```
