// Package generics declares generic struct types, which are classified by
// their declaration, not by any instantiation.
package generics

// Pair is a value: its fields are type parameters.
type Pair[A, B any] struct { // want Pair:`&\{value\}`
	First  A
	Second B
}

// Box is a shell: it holds a slice.
type Box[T any] struct { // want Box:`&\{shell\}`
	Items []T
}

// Opt holds a pointer, but its generic parse function pins it as a value.
type Opt[T any] struct { // want Opt:`&\{value\}`
	V *T
}

func parseOpt[T any](v *T) (Opt[T], error) {
	return Opt[T]{V: v}, nil
}

// Fixed holds a pointer, and a function returning one instantiation of it
// isn't its parse function.
type Fixed[T any] struct { // want Fixed:`&\{shell\}`
	V *T
}

func parseFixed(v *int) (Fixed[int], error) {
	return Fixed[int]{V: v}, nil
}

// Uses holds an instantiation of Pair with a pointer, which is value-safe
// because Pair is a value; reporting the type argument is
// no-mixed-struct-roles' job.
type Uses struct { // want Uses:`&\{value\}`
	P Pair[*int, int]
}

// Boxed holds an instantiation of Box, which is a shell.
type Boxed struct { // want Boxed:`&\{shell\}`
	B Box[int]
}
