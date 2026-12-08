package main

import (
	"fmt"
	"log"

	"example.com/greetings"
)

func main() {
	// Set properties of a predefined Logger, including the log entry
	//  prefix, and a flag to disable timestamps etc.

	log.SetPrefix("greetings: ")
	log.SetFlags(0)

	names := []string{"alan", "aman", "marry"}
	messages, err := greetings.Greets(names	)

	// if an error is returned, print it to the console	and exit the 
	// program.
	if err != nil {
		log.Fatal(err)
	}

	// if no error is returned, print message to the console.
	fmt.Println(messages)
}