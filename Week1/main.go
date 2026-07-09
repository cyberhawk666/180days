package main

import (
	"fmt"
	"sync"
	// "os"
)

var wg sync.WaitGroup
func main() {
	wg.Add(1)
	fmt.Println("Starting with goroutines - coz why not")

	say("hello")
	go say("world")
	go func() {
		defer wg.Done()
		say("trial")
	}()

	wg.Wait()
}

func say(s string){
	for i:=0; i<3; i++ { 
		fmt.Println(s)
	}
}
