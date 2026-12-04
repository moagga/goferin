package main

import (
	"fmt"
	"time"
)

func main() {

	//Unblocking above code & running will return in deadlock
	//A channel must have a reader also. Just writing to it without reader won't make this routine exit
	//noRead := make(chan int)
	//noRead <- 3

	ch := make(chan int)
	go func() {
		fmt.Println("sleeping go routine 1 for 2 sec")
		time.Sleep(time.Duration(2) * time.Second)
		ch <- 1
	}()
	go func() {
		fmt.Println("sleeping go routine 2 for 4 sec")
		time.Sleep(time.Duration(4) * time.Second)
		ch <- 2
	}()
	fmt.Println(<-ch)
	/*
		Go channels are blocking. The main go-routine is blocked on reading from channel.
		It will be unblocked by reading one value. Thus, it will always ensure that first go routine
		finishes. Second one would keep sleeping and won't write to channel as main will exit before that.
	*/
}
