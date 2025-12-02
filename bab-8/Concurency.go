package main

import (
	"fmt"
	"time"
)

/*
func main() {
	var massage = make(chan string)

	var sayHello = func(who string) {
		var data = fmt.Sprintf("Hello, %s!", who)
		massage <- data
	}

	go sayHello("Alice")
	go sayHello("Bob")

	fmt.Println(<-massage)
	fmt.Println(<-massage)
}
*/

func main() {
	var start = time.Now()

	fmt.Println("Start", time.Since(start))
	c := make(chan string)
	go func() {
		time.Sleep(1 * time.Second)
		fmt.Println("Goroutine finished, at time %v\n", time.Since(start))
		c <- "Result from goroutine"
	}()

	fmt.Println("Waiting for goroutine to finish...")
	result := <-c
	fmt.Println("Received:", result)
	fmt.Println("Total time:", time.Since(start))
}
