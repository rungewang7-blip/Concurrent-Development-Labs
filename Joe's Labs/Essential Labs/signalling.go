// Package main shows two goroutines synchronising through a channel.
package main

import (
	"fmt"
	"sync"
	"time"
)
//Global variables shared between functions --A BAD IDEA





// main runs two tasks that meet at an unbuffered channel.
func main() {
	var wg sync.WaitGroup
	barrier := make(chan bool)

	doStuffOne:= func() bool {
		fmt.Println("StuffOne - Part A")
		//wait here
		barrier <- true
		fmt.Println("StuffOne - PartB")
		wg.Done()
		return true
	}
	doStuffTwo := func () bool {
		time.Sleep(time.Second*5)
		fmt.Println("StuffTwo - Part A")
		//wait here
	
		<-barrier
		fmt.Println("StuffTwo - PartB")
		wg.Done()
		return true
	}
	wg.Add(2)
	go doStuffOne()
	go doStuffTwo()
	wg.Wait() //wait here until everyone (10 go routines) is done
	
}
