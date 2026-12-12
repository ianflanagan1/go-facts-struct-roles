// Package crossing holds structs from another package of the project, whose
// classes it learns from that package's facts.
package crossing

import "example.com/lib"

// Holder holds lib.Pinned, a value only because of its unexported parse
// function, so Holder is a value too.
type Holder struct { // want Holder:`&\{value\}`
	P lib.Pinned
}

// Wrapper holds lib.Handler, a shell.
type Wrapper struct { // want Wrapper:`&\{shell\}`
	H lib.Handler
}
