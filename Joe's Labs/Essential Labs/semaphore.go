// Package main shows a semaphore made from a buffered channel.
package main

import (
    "fmt"
    "sync"
    "time"
)
// semaphore limits how many goroutines run at once.
//make struct containing channel
//add init, acquire and release
type semaphore struct {
	theCounter chan struct{}
}
// Init sets the semaphore to allow maxGoroutines at once.
func Init(sem *semaphore, maxGoroutines int){
    sem.theCounter = make(chan struct{}, maxGoroutines)
}
// Acquite takes a slot, waiting if none is free.
func Acquite(sem *semaphore){
    sem.theCounter <- struct{}{}
}
// Release gives a slot back.
func Release(sem *semaphore) {
    <-sem.theCounter
}
// main runs 20 tasks, at most five at a time.
func main() {
    maxGoroutines := 5
    sembox := semaphore{}
    Init( &sembox , maxGoroutines)
    var wg sync.WaitGroup
    for i := 0; i < 20; i++ {
        wg.Add(1)
        go func(i int) {
            defer wg.Done()
            Acquite(&sembox)
            defer Release(&sembox)
            
            // Simulate a task
            fmt.Printf("Running task %d\n", i)
            time.Sleep(2 * time.Second)
        }(i)
    }
    wg.Wait()
}
