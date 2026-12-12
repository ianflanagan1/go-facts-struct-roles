// Package testparse declares structs whose parse function, or pointer
// method, is only in a test file, which counts only for a struct declared in
// a test file.
package testparse

// Conn holds a pointer, so without a parse function it is a shell.
type Conn struct { // want Conn:`&\{shell\}`
	Next *int
}

// Count has a method with a pointer receiver only in a test file, so it
// stays a value.
type Count struct { // want Count:`&\{value\}`
	N int
}
