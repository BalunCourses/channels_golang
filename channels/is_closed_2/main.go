package main

import "fmt"

// Need to show solution

func IsClosed(ch chan int) bool {
	select {
	case _, opened := <-ch:
		return !opened
	default:
		return false
	}
}

func main() {
	ch := make(chan int, 1)
	ch <- 1
	fmt.Println(IsClosed(ch))
	close(ch)
	fmt.Println(IsClosed(ch))
}
