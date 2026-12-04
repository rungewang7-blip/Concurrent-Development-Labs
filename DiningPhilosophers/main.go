// Dining Philosophers Template Code
// Author: Joseph Kehoe
// Created: 21/10/24
// GPL Licence: GNU GPL version 3 or later (see ../Barrier/COPYING.GPLv3)
// Modified by: Runge Wang (C00304516)

// Package main is the Dining Philosophers lab: at most four philosophers
// may reach for forks at once, so a deadlock cannot happen.
package main

import (
	"fmt"
	"sync"
)

// philCount is the number of philosophers and forks.
const philCount = 5

// rounds is how many times each philosopher eats.
const rounds = 3

// think prints that a philosopher is thinking.
func think(index int) {
	fmt.Println("Philosopher", index, "is thinking")
}

// eat prints that a philosopher is eating.
func eat(index int) {
	fmt.Println("Philosopher", index, "is eating")
}

// getForks picks up the left fork, then the right fork.
func getForks(index int, forks map[int]chan bool) {
	forks[index] <- true
	forks[(index+1)%philCount] <- true
}

// putForks puts down both forks.
func putForks(index int, forks map[int]chan bool) {
	<-forks[index]
	<-forks[(index+1)%philCount]
}

// doPhilStuff is one philosopher: think, enter the room, eat, leave.
func doPhilStuff(index int, wg *sync.WaitGroup, forks map[int]chan bool, room chan bool) {
	defer wg.Done()
	for i := 0; i < rounds; i++ {
		think(index)
		// At most four philosophers may try to pick up forks at once.
		room <- true
		getForks(index, forks)
		eat(index)
		putForks(index, forks)
		<-room
	}
}

// main makes the forks and the room, then starts the philosophers.
func main() {
	var wg sync.WaitGroup
	wg.Add(philCount)

	forks := make(map[int]chan bool)
	for k := 0; k < philCount; k++ {
		forks[k] = make(chan bool, 1)
	}
	room := make(chan bool, philCount-1)
	for n := 0; n < philCount; n++ {
		go doPhilStuff(n, &wg, forks, room)
	}
	wg.Wait()
}
