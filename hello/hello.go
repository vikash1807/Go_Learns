package main

import (
	"fmt"
	"example.com/greetings"
)

func main() {
	// get a greeting message and print.

	message := greetings.Greet("Vikash")
	fmt.Println(message)
}