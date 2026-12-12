// Package parsefuncs declares functions that are parse functions and
// functions that look like them but aren't.
package parsefuncs

import (
	"errors"
	"time"
)

// Port is a named int.
type Port int

// Server is a struct.
type Server struct { // want "struct Server: value, parse function true"
	Host string // want "field Host: value-safe"
}

// Pair is a generic struct.
type Pair[A, B any] struct { // want "struct Pair: value, parse function true"
	First  A // want "field First: value-safe"
	Second B // want "field Second: value-safe"
}

var errEmpty = errors.New("empty") // want "errEmpty: project false, class -, kind shell marker, value type false, holds value false"

// Parse is a parse function of Port.
func Parse(s string) (Port, error) { // want "Parse: parse function of Port"
	return Port(len(s)), nil
}

// ParseTotal is a parse function of Port.
func ParseTotal(s string) (Port, error) { // want "ParseTotal: parse function of Port"
	return Port(len(s)), nil
}

func parse(s string) (Port, error) { // want "parse: parse function of Port"
	return Port(len(s)), nil
}

func parseServer(s string) (Server, error) { // want "parseServer: parse function of Server"
	if s == "" {
		return Server{}, errEmpty
	}
	return Server{Host: s}, nil
}

func parsePair[A, B any](a A, b B) (Pair[A, B], error) { // want "parsePair: parse function of Pair"
	return Pair[A, B]{First: a, Second: b}, nil
}

// Not parse functions:

func parseSwapped[A, B any](a A, b B) (Pair[B, A], error) {
	return Pair[B, A]{First: b, Second: a}, nil
}

func parseInts(a, b int) (Pair[int, int], error) {
	return Pair[int, int]{First: a, Second: b}, nil
}

// Parser has a lower-case letter after Parse.
func Parser(s string) (Port, error) {
	return Port(len(s)), nil
}

func parsePointer(s string) (*Server, error) {
	return &Server{Host: s}, nil
}

func parseThree(s string) (Server, int, error) {
	return Server{Host: s}, 0, nil
}

func parseOk(s string) (Server, bool) {
	return Server{Host: s}, true
}

func parseDuration(s string) (time.Duration, error) {
	return time.ParseDuration(s)
}

func readServer(s string) (Server, error) {
	return Server{Host: s}, nil
}

// Reader has a Parse method, which isn't a package-level function.
type Reader struct{} // want "struct Reader: empty, parse function false"

// Parse is a method.
func (Reader) Parse(s string) (Port, error) {
	return Port(len(s)), nil
}

var _ = []any{parse, parseServer, parsePair[int, int], parseSwapped[int, int], parseInts, parsePointer, parseThree, parseOk, parseDuration, readServer} // want "_: project false, class -, kind collection, value type false, holds value false"
