package main

import (
	"sync"
	"sync/atomic"
	"testing"
)

// TestWriterIsAlone checks that a writer is never inside at the same time
// as another writer or a reader.
func TestWriterIsAlone(t *testing.T) {
	lock := newRWLock()
	var readersIn, writersIn, failures atomic.Int32
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(2)
		go func() { // reader
			defer wg.Done()
			for j := 0; j < 200; j++ {
				lock.startRead()
				readersIn.Add(1)
				if writersIn.Load() != 0 {
					failures.Add(1)
				}
				readersIn.Add(-1)
				lock.endRead()
			}
		}()
		go func() { // writer
			defer wg.Done()
			for j := 0; j < 200; j++ {
				lock.startWrite()
				if writersIn.Add(1) != 1 || readersIn.Load() != 0 {
					failures.Add(1)
				}
				writersIn.Add(-1)
				lock.endWrite()
			}
		}()
	}
	wg.Wait()
	if failures.Load() != 0 {
		t.Fatal("a writer shared the data with someone else")
	}
}
