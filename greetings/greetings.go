package greetings

import (
	"fmt"
)

func Greet(name string) string {
	// Return a greeting message for the named person."
	message := fmt.Sprintf("Hi %s. Welcome!", name)

	return message;
}