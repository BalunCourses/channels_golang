package main

import (
	"fmt"
	"log"
	"time"
)

func main() {
	doWork := func(strings <-chan string) {
		go func() {
			for str := range strings { // blocked
				fmt.Println(str)
			}

			log.Println("doWork exited")
		}()
	}

	strings := make(chan string)
	doWork(strings)
	strings <- "Test"
	close(strings)

	time.Sleep(time.Second)
	fmt.Println("Done")

	// ...
}
