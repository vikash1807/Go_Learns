package greetings

import (
	"errors"
	"fmt"
)

// Greet returns an message for the named person.
func Greet(name string) (string, error) {
	// If no name is given, return an error with a message.
	if name == "" {
		return "", errors.New("empty name")
	}

	// If a name is given, return a value that embeds the name
	// in greeting.
	message := fmt.Sprintf("Hi %s. Welcome!", name)

	return message, nil
}