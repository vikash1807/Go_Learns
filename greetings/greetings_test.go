package greetings

import (
	"testing"
	"regexp"
)


// TestGreetName calls greetings.Greet with a name, checking for a 
// valid return value
func TestGreetName(t *testing.T){
	name := "Alan"
	want := regexp.MustCompile(`\b`+name+`\b`)

	msg, err := Greet(name)
	if !want.MatchString(msg) || err != nil {
		t.Errorf(`Greet("Alan") = %q, %v, want match for %#q, nil`, msg, err, want)
	}
}
// TestHelloEmpty calls greetings.Hello with an empty string,
// checking for an error.
func TestGreetEmpty(t *testing.T) {
	msg, err := Greet("")
	if msg != "" || err == nil {
		t.Errorf(`Greet("") = %q, %v, want "", error`, msg, err)
	}
}