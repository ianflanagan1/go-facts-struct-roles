// Package classes declares a struct type of each class.
package classes

import "errors"

// Nothing has no fields.
type Nothing struct{} // want Nothing:`&\{empty\}`

// Row has a tagged field, so it is a record whatever else it holds.
type Row struct { // want Row:`&\{record\}`
	ID   int `db:"id"`
	Name string
	Next *Row
}

// Nested has its only tag inside an anonymous struct field, which counts as
// if it were inline.
type Nested struct { // want Nested:`&\{record\}`
	Inner struct {
		ID int `db:"id"`
	}
}

// Point is a value by its shape alone: no tags, no shell marker, no
// collection, though it has no parse function.
type Point struct{ X, Y int } // want Point:`&\{value\}`

// Alias is another name for Point, which is the type that gets the fact.
type Alias = Point

// Port is a named int, which isn't a struct and gets no fact.
type Port int

// Server has a parse function.
type Server struct { // want Server:`&\{value\}`
	Host string
	Port Port
}

func parseServer(host string, port int) (Server, error) {
	if host == "" {
		return Server{}, errors.New("no host")
	}
	return Server{Host: host, Port: Port(port)}, nil
}

// Pinned holds a slice and a pointer, but its parse function pins it as a
// value.
type Pinned struct { // want Pinned:`&\{value\}`
	Names []string
	Next  *int
}

// ParsePinned parses a Pinned.
func ParsePinned(names []string) (Pinned, error) {
	return Pinned{Names: names, Next: nil}, nil
}

// Handler holds a pointer and no parse function: a shell.
type Handler struct { // want Handler:`&\{shell\}`
	Next *int
}

// List holds a slice and no parse function: a shell.
type List struct { // want List:`&\{shell\}`
	Items []int
}

// Wrapper holds a shell struct: a shell.
type Wrapper struct { // want Wrapper:`&\{shell\}`
	H Handler
}

// Holds holds a value struct and an empty struct: a value.
type Holds struct { // want Holds:`&\{value\}`
	S Server
	N Nothing
}

// point is unexported, and gets a fact all the same.
type point struct{ x int } // want point:`&\{value\}`

// Local declares a struct type inside a function, which gets no fact,
// since no other package can name it.
func Local() int {
	type inner struct{ P *int }
	return len([]inner{})
}

// Counter holds only basic fields, but has a method with a pointer
// receiver and no parse function: a shell.
type Counter struct { // want Counter:`&\{shell\}`
	N int
}

// Add adds one.
func (c *Counter) Add() { c.N++ }

// Total holds only basic fields and has a method with a pointer receiver,
// but its parse function pins it as a value.
type Total struct { // want Total:`&\{value\}`
	N int
}

// Add adds one.
func (t *Total) Add() { t.N++ }

func parseTotal(n int) (Total, error) {
	return Total{N: n}, nil
}

// Reader has a method with a value receiver only: still a value.
type Reader struct { // want Reader:`&\{value\}`
	N int
}

// Get returns N.
func (r Reader) Get() int { return r.N }
