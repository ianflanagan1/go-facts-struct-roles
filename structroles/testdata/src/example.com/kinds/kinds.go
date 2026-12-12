// Package kinds declares a struct holding fields of each kind.
package kinds

import (
	"time"
	"unsafe"

	"other.org/thirdparty"
)

// Count is a named int.
type Count int

// Digits is a named array of value-safe elements.
type Digits [4]Count

// Ptrs is a named array of pointers.
type Ptrs [2]*int

// Ref is a named pointer.
type Ref *int

// Callback is a named func.
type Callback func()

// Names is a named slice.
type Names []string

// Index is a named map.
type Index map[string]int

// Shape is a sealed sum type.
type Shape interface{ isShape() }

// Port is an open interface, such as a port.
type Port interface{ Get() int }

// Value is a value struct.
type Value struct{ N int } // want "struct Value: value, parse function false" "field N: value-safe"

// Alias is another name for Value, and declares no struct of its own.
type Alias = Value

// Empty has no fields.
type Empty struct{} // want "struct Empty: empty, parse function false"

// Row is a record.
type Row struct { // want "struct Row: record, parse function false"
	ID int `db:"id"` // want "field ID: value-safe"
}

// Holder is a shell.
type Holder struct { // want "struct Holder: shell, parse function false"
	P *int // want "field P: shell marker"
}

// Safe holds only value-safe fields.
type Safe struct { // want "struct Safe: value, parse function false"
	A int      // want "field A: value-safe"
	B Count    // want "field B: value-safe"
	C Digits   // want "field C: value-safe"
	D [3]int   // want "field D: value-safe"
	E Value    // want "field E: value-safe"
	F Empty    // want "field F: value-safe"
	G Shape    // want "field G: value-safe"
	H struct { // want "field H: value-safe"
		I string // want "field I: value-safe"
	}
	J [2]Value // want "field J: value-safe"
}

// Markers holds only shell markers.
type Markers struct { // want "struct Markers: shell, parse function false"
	A *int               // want "field A: shell marker"
	B func()             // want "field B: shell marker"
	C chan int           // want "field C: shell marker"
	D unsafe.Pointer     // want "field D: shell marker"
	E error              // want "field E: shell marker"
	F any                // want "field F: shell marker"
	G interface{ isX() } // want "field G: shell marker"
	H Port               // want "field H: shell marker"
	I time.Time          // want "field I: shell marker"
	J time.Duration      // want "field J: shell marker"
	K thirdparty.Port    // want "field K: shell marker"
	L Holder             // want "field L: shell marker"
	M Row                // want "field M: shell marker"
	N Ref                // want "field N: shell marker"
	O Callback           // want "field O: shell marker"
	P [2]*int            // want "field P: shell marker"
	Q Ptrs               // want "field Q: shell marker"
	R struct {           // want "field R: shell marker"
		S int  // want "field S: value-safe"
		T *int // want "field T: shell marker"
	}
}

// Collections holds only collections.
type Collections struct { // want "struct Collections: shell, parse function false"
	A []int          // want "field A: collection"
	B map[string]int // want "field B: collection"
	C Names          // want "field C: collection"
	D Index          // want "field D: collection"
	E [2][]int       // want "field E: collection"
	F struct {       // want "field F: collection"
		G []int // want "field G: collection"
	}
}

// Generic holds a type parameter, which is value-safe.
type Generic[T any] struct { // want "struct Generic: value, parse function false"
	V T // want "field V: value-safe"
}
