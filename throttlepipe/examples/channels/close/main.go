package main

import "fmt"

func main() {
	ch := make(chan int)
	//Closing the channels without writing anything.
	close(ch)

	val, ok := <-ch
	//ok will print false indicating the channel is closed.
	//This is useful to publish that a channel is closed.
	fmt.Println(val, ok)

	closeMarkerCh := make(chan int)
	go func() {
		//closing channels after sending 2 values
		defer close(closeMarkerCh)
		closeMarkerCh <- 1
		closeMarkerCh <- 2
	}()

	//Below loop keeping reading from channel till its closed
	open := true
	for open {
		val, ok := <-closeMarkerCh
		open = ok
		fmt.Printf(" Value: %d, Ok: %v \n", val, ok)
	}

	intStream := make(chan int)
	go func() {
		defer close(intStream)
		for i := 1; i <= 5; i++ {
			intStream <- i
		}
	}()

	//range function shortens the above loop where we were checking for channel open.
	//It will complete the for loop when channel is closed.
	for integer := range intStream {
		fmt.Printf("%v ", integer)
	}
}
