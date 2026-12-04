// Package main is the Lab 1 signalling example: the second task waits
// for a signal from the first task.
package main

import (
	"fmt"
	"sync"
)

// main runs the two tasks joined by a signal channel.
func main() {
	// No token means the second goroutine must wait for the signal.
	signal := make(chan bool, 1)
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		fmt.Println("First task finished")
		signal <- true
	}()

	go func() {
		defer wg.Done()
		<-signal
		fmt.Println("Second task starts")
	}()

	wg.Wait()
}
