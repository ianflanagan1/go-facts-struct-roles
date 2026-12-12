// Package thirdparty declares types in another module, which are never project types.
package thirdparty

// Port is a named int.
type Port int

// Server is a struct.
type Server struct{ Port Port }
