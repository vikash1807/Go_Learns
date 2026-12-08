package greetings

import (
	"errors"
	"fmt"
	"math/rand"
)


// Greet returns an message for the named person.
func Greet(name string) (string, error) {
	// If no name is given, return an error with a message.
	if name == "" {
		return "", errors.New("empty name")
	}

	// If a name is given, return a value that embeds the name in a
	// random greeting message.
	message := fmt.Sprintf(randomFormat(), name)

	return message, nil
}


func Greets(names []string) (map[string]string, error) {
	// a map to associate names with messages.
	messages := make(map[string]string)

	// loop through the recieved slice of names, calling Greet function
	// to get a message for each name.
	for _, name := range names {
		message, err := Greet(name)

		if err != nil {
			return nil, err
		}
		
		// in the map, assciate each message with name
		messages[name] = message
	}
	return messages, nil
}


// randomFormat returns one of a set of greeting messages. The returned
// message is selected at random.
func randomFormat() string{
	// a slice of message formats
	formats := []string {
		"Hii %s. Welcome!",
		"Great to see you. %s!",
		"Hail %s! Well met.",
	}

	// return one of selected random format in [0, len(formats))
	return formats[rand.Intn(len(formats))]
}