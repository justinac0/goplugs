package main

import (
	"fmt"
)

var VERSION_MAJOR int = 0
var VERSION_MINOR int = 0
var VERSION_PATCH int = 1
var SOME_STRING string = "Lorem Ipsum!"

func Greeter(name string) string {
	return fmt.Sprintf("Hello, %s!", name)
}

func Greeter2(name string) string {
	return fmt.Sprintf("Hello, %s. What's up?", name)
}
