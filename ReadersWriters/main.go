// Package main is the Readers-Writers lab.
//
// Author: Runge Wang (C00304516).
// License: MIT, see ../LICENSE.
//
// Many readers may read at the same time, but a writer must be alone.
// A turnstile stops writers from starving: once a writer is waiting,
// new readers queue behind it.
package main

import (
	"fmt"
	"sync"
	"time"
)

// rwLock holds the locks shared by readers and writers.
type rwLock struct {
	mutex     sync.Mutex // protects readCount
	readCount int        // number of readers inside
	roomEmpty chan bool  // one token: taken while someone uses the data
	turnstile sync.Mutex // a waiting writer holds this so new readers wait
}

// newRWLock makes a lock with the room empty.
func newRWLock() *rwLock {
	l := &rwLock{roomEmpty: make(chan bool, 1)}
	l.roomEmpty <- true
	return l
}

// startRead lets a reader in. The first reader takes the room.
func (l *rwLock) startRead() {
	l.turnstile.Lock() // wait here if a writer is waiting
	l.turnstile.Unlock()

	l.mutex.Lock()
	l.readCount++
	if l.readCount == 1 {
		<-l.roomEmpty
	}
	l.mutex.Unlock()
}

// endRead lets a reader out. The last reader frees the room.
func (l *rwLock) endRead() {
	l.mutex.Lock()
	l.readCount--
	if l.readCount == 0 {
		l.roomEmpty <- true
	}
	l.mutex.Unlock()
}

// startWrite holds the turnstile and waits until the room is empty.
func (l *rwLock) startWrite() {
	l.turnstile.Lock()
	<-l.roomEmpty
}

// endWrite frees the room and the turnstile.
func (l *rwLock) endWrite() {
	l.roomEmpty <- true
	l.turnstile.Unlock()
}

// main starts five readers and three writers that share one number.
func main() {
	lock := newRWLock()
	data := 0
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 3; j++ {
				lock.startRead()
				fmt.Printf("Reader %d reads %d\n", id, data)
				time.Sleep(10 * time.Millisecond)
				lock.endRead()
			}
		}(i)
	}

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 3; j++ {
				lock.startWrite()
				data++
				fmt.Printf("Writer %d writes %d\n", id, data)
				time.Sleep(10 * time.Millisecond)
				lock.endWrite()
			}
		}(i)
	}

	wg.Wait()
	fmt.Println("Final value:", data)
}
