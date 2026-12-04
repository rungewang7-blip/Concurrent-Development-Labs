// Package main shows a shared counter updated with atomic operations.
package main

import (
    "fmt"
	"sync"
	"sync/atomic"
)
//Global variables shared between functions --A BAD IDEA
var wg sync.WaitGroup


// addsAtomic adds 1 to total n times using an atomic add.
func addsAtomic(n int, total *atomic.Int64) bool {
	for i:=0; i< n; i++ {
		total.Add(1)
	}
	wg.Done() //let waitgroup know we have finished
	return true
}

// main starts 10 goroutines and prints the final total.
func main() {

var total atomic.Int64

	
	//for loop using range option
	for i:=range 10 {
		//the waitgroup is used as a barrier
		// init it to number of go routines
	        wg.Add(1)
		fmt.Println("go Routine ", i)
		go addsAtomic(1000,&total)
	}
	wg.Wait() //wait here until everyone (10 go routines) is done
	fmt.Println(total.Load())
	
}
