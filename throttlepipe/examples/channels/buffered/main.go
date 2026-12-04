package main

import (
	"fmt"
)

func main() {

	intStream := make(chan int)
	go func() {
		defer close(intStream)
		defer fmt.Println("Producer Done.")
		for i := range 5 {
			fmt.Printf("Sending: %d\n", i)
			intStream <- i
		}
	}()

	go func() {
		for integer := range intStream {
			fmt.Printf("Received second %v.\n", integer)
		}
	}()

	for integer := range intStream {
		fmt.Printf("Received first %v.\n", integer)
	}
}
