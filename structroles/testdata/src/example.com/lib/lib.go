// Package lib declares types that other packages of the project import.
package lib

import "errors"

// Port is a named int.
type Port int

// Config is a value with an exported parse function.
type Config struct {
	Host string
	Port Port
}

// ParseConfig parses a Config.
func ParseConfig(host string) (Config, error) {
	if host == "" {
		return Config{}, errors.New("no host")
	}
	return Config{Host: host, Port: 1}, nil
}

// Pinned holds a slice, and only its unexported parse function, which
// export data leaves out, makes it a value.
type Pinned struct {
	Names []string
}

func parsePinned(names []string) (Pinned, error) {
	return Pinned{Names: names}, nil
}

// Handler is a shell that holds a value.
type Handler struct {
	C    Config
	Next *Handler
}

// Digits is a named array of value-safe elements.
type Digits [3]Port

// Ptrs is a named array of pointers.
type Ptrs [2]*int

// Ref is a named pointer.
type Ref *int

// Sealed is a sum type: only this package can implement it.
type Sealed interface{ isSealed() }

// Pair is a generic value.
type Pair[A, B any] struct {
	First  A
	Second B
}

// Box is a generic shell.
type Box[T any] struct {
	Items []T
}

// Registry is a named collection of values.
type Registry map[string]Config

// Ports is a named collection of values.
type Ports []Port

// Names is a named collection that holds no value.
type Names []string
