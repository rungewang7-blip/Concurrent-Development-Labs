// Package main is the Producer-Consumer lab: a buffered channel is the
// shared buffer between one producer and two consumers.
package main

import (
	"fmt"
	"sync"
)

// event is an item produced and then consumed.
type event struct {
	id int
}

// producer puts count events into the buffer, then closes it.
// The buffered channel is the shared buffer.
func producer(buffer chan<- event, count int) {
	for i := 0; i < count; i++ {
		buffer <- event{id: i}
	}
	close(buffer) // No more events will be produced.
}

// consumer takes events from the buffer until it is closed.
func consumer(buffer <-chan event, consumed chan<- event, wg *sync.WaitGroup) {
	defer wg.Done()
	for item := range buffer {
		consumed <- item
	}
}

// main starts the producer and consumers and prints each consumed event.
func main() {
	const eventCount = 20
	const bufferSize = 5
	const consumerCount = 2

	buffer := make(chan event, bufferSize)
	consumed := make(chan event)
	var wg sync.WaitGroup
	wg.Add(consumerCount)
	for i := 0; i < consumerCount; i++ {
		go consumer(buffer, consumed, &wg)
	}
	go producer(buffer, eventCount)
	go func() {
		wg.Wait()
		close(consumed)
	}()
	for item := range consumed {
		fmt.Println("Consumed event", item.id)
	}
}
