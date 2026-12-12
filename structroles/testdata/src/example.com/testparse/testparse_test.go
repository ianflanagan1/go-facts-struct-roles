package testparse

func parseConn(next *int) (Conn, error) {
	return Conn{Next: next}, nil
}

func (c *Count) bump() { c.N++ }

var _ = (*Count).bump

// testConn is declared in a test file, so its parse function there counts:
// it holds a pointer, and is a value only because the parse function does.
type testConn struct { // want testConn:`&\{value\}`
	Next *int
}

func parseTestConn(next *int) (testConn, error) {
	return testConn{Next: next}, nil
}

// testCounter is declared in a test file, so its method with a pointer
// receiver there counts, and makes it a shell.
type testCounter struct { // want testCounter:`&\{shell\}`
	N int
}

func (c *testCounter) bump() { c.N++ }

var _ = (*testCounter).bump
