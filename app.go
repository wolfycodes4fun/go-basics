package main

import (
	"fmt"
)

func main() {
	fmt.Println("Hello World!")
	// time.Sleep(10 * time.Second)

	// Checking out pointers
	age := 32
	newAge := &age
	*newAge = 64

	fmt.Println("newAge: ", newAge)
	fmt.Println("Age: ", age)
	fmt.Println("newAge value: ", *newAge)
}
