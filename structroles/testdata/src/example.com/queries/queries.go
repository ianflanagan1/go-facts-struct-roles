// Package queries declares variables of types the result answers questions
// about.
package queries

import (
	"example.com/lib"
	"other.org/thirdparty"
)

var (
	a lib.Config               // want "a: project true, class value, kind value-safe, value type true, holds value true"
	b lib.Handler              // want "b: project true, class shell, kind shell marker, value type false, holds value false"
	c lib.Port                 // want "c: project true, class -, kind value-safe, value type true, holds value true"
	d []lib.Config             // want "d: project false, class -, kind collection, value type false, holds value true"
	e map[lib.Port]int         // want "e: project false, class -, kind collection, value type false, holds value true"
	f map[int]lib.Config       // want "f: project false, class -, kind collection, value type false, holds value true"
	g chan lib.Config          // want "g: project false, class -, kind shell marker, value type false, holds value true"
	h [2]lib.Config            // want "h: project false, class -, kind value-safe, value type false, holds value true"
	i struct{ C lib.Config }   // want "i: project false, class -, kind value-safe, value type false, holds value true"
	j *lib.Config              // want "j: project false, class -, kind shell marker, value type false, holds value false"
	k thirdparty.Server        // want "k: project false, class -, kind shell marker, value type false, holds value false"
	l lib.Digits               // want "l: project true, class -, kind value-safe, value type true, holds value true"
	m lib.Ptrs                 // want "m: project true, class -, kind shell marker, value type false, holds value false"
	n lib.Sealed               // want "n: project true, class -, kind value-safe, value type false, holds value false"
	o lib.Pair[*int, int]      // want "o: project true, class value, kind value-safe, value type true, holds value true"
	p lib.Box[lib.Config]      // want "p: project true, class shell, kind shell marker, value type false, holds value false"
	q lib.Pinned               // want "q: project true, class value, kind value-safe, value type true, holds value true"
	r int                      // want "r: project false, class -, kind value-safe, value type false, holds value false"
	s lib.Ref                  // want "s: project true, class -, kind shell marker, value type false, holds value false"
	t []int                    // want "t: project false, class -, kind collection, value type false, holds value false"
	u thirdparty.Port          // want "u: project false, class -, kind shell marker, value type false, holds value false"
	v struct{ H lib.Handler }  // want "v: project false, class -, kind shell marker, value type false, holds value false"
	w [2][]map[string]lib.Port // want "w: project false, class -, kind collection, value type false, holds value true"
	x lib.Registry             // want "x: project true, class -, kind collection, value type false, holds value true"
	y lib.Ports                // want "y: project true, class -, kind collection, value type false, holds value true"
	z lib.Names                // want "z: project true, class -, kind collection, value type false, holds value false"
)
