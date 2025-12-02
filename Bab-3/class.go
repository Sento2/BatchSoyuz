package main

import "fmt"

type counter struct {
	Value int
}

func (c *counter) increment (){
	if c == nil {
		return
	}
	c.Value++
}

func main() {
	c := counter{9}
	c.increment()
	fmt.Println(c.Value)
}