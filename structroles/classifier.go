package structroles

import (
	"go/token"
	"go/types"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
)

// classifier holds what classifying a package's types needs.
type classifier struct {
	Pass *analysis.Pass
	// Standard is whether the package is the standard library's, where no
	// type is a project type.
	Standard bool
	// Local holds the class of each struct type the package declares, once
	// decided.
	Local map[*types.TypeName]Class
	// Parsed holds true for each type the package declares a parse
	// function of.
	Parsed map[*types.TypeName]bool
}

// findParseFunctions records the types the package's functions parse.
func (c classifier) findParseFunctions() {
	scope := c.Pass.Pkg.Scope()
	for _, name := range scope.Names() {
		fn, ok := scope.Lookup(name).(*types.Func)
		if !ok {
			continue
		}
		if tn, ok := c.parseTarget(fn); ok {
			c.Parsed[tn] = true
		}
	}
}

// isProject reports whether named is declared in the analyzed package's
// module, or, when that has no path, in a package whose import path shares
// its first element.
func (c classifier) isProject(named *types.Named) bool {
	pkg := named.Obj().Pkg()
	if c.Standard || pkg == nil {
		return false
	}
	path := pkg.Path()
	if m := c.Pass.Module; m != nil && m.Path != "" {
		return path == m.Path || strings.HasPrefix(path, m.Path+"/")
	}
	return firstElement(path) == firstElement(c.Pass.Pkg.Path())
}

func firstElement(path string) string {
	first, _, _ := strings.Cut(path, "/")
	return first
}

// class returns the class of t when it is a project struct type.
func (c classifier) class(t types.Type) (Class, bool) {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || !c.isProject(named) {
		return "", false
	}
	origin := named.Origin()
	st, ok := origin.Underlying().(*types.Struct)
	if !ok {
		return "", false
	}
	tn := origin.Obj()
	if tn.Pkg() == c.Pass.Pkg {
		return c.localClass(tn, st), true
	}
	fact := &classFact{Class: ClassEmpty}
	if !c.Pass.ImportObjectFact(tn, fact) {
		return "", false
	}
	return fact.Class, true
}

// localClass returns the class of tn, a struct type the package declares
// with underlying type st, deciding it the first time.
func (c classifier) localClass(tn *types.TypeName, st *types.Struct) Class {
	if class, ok := c.Local[tn]; ok {
		return class
	}
	class := c.decide(st, c.Parsed[tn], c.hasPointerMethod(tn))
	c.Local[tn] = class
	return class
}

// decide returns the class of a struct of type st that has a parse
// function when parsed is true, and a method with a pointer receiver when
// pointerMethod is true.
func (c classifier) decide(st *types.Struct, parsed bool, pointerMethod bool) Class {
	switch {
	case st.NumFields() == 0:
		return ClassEmpty
	case hasTag(st):
		return ClassRecord
	case parsed:
		return ClassValue
	case pointerMethod:
		return ClassShell
	case c.structKind(st) != KindValueSafe:
		return ClassShell
	}
	return ClassValue
}

// hasTag reports whether a field of st, or of an anonymous struct field in
// it, has a non-empty tag.
func hasTag(st *types.Struct) bool {
	for i := range st.NumFields() {
		if st.Tag(i) != "" {
			return true
		}
		if inner, ok := types.Unalias(st.Field(i).Type()).(*types.Struct); ok && hasTag(inner) {
			return true
		}
	}
	return false
}

// fields returns the fields of st with their kinds, and the fields of each
// anonymous struct field in it.
func (c classifier) fields(st *types.Struct) []Field {
	out := make([]Field, 0, st.NumFields())
	for i := range st.NumFields() {
		v := st.Field(i)
		var inner []Field
		if s, ok := types.Unalias(v.Type()).(*types.Struct); ok {
			inner = c.fields(s)
		}
		out = append(out, Field{Var: v, Tag: st.Tag(i), Kind: c.kind(v.Type()), Fields: inner})
	}
	return out
}

// kind returns the kind of t as the type of a field.
func (c classifier) kind(t types.Type) Kind {
	switch u := types.Unalias(t).(type) {
	case *types.TypeParam:
		return KindValueSafe
	case *types.Named:
		return c.namedKind(u)
	case *types.Basic:
		if u.Kind() == types.UnsafePointer {
			return KindShellMarker
		}
		return KindValueSafe
	case *types.Array:
		return c.kind(u.Elem())
	case *types.Slice, *types.Map:
		return KindCollection
	case *types.Struct:
		return c.structKind(u)
	}
	// A pointer, func, chan or unnamed interface.
	return KindShellMarker
}

// namedKind returns the kind of named as the type of a field.
func (c classifier) namedKind(named *types.Named) Kind {
	if !c.isProject(named) {
		return KindShellMarker
	}
	switch u := named.Underlying().(type) {
	case *types.Struct:
		return c.structClassKind(named)
	case *types.Interface:
		if sealed(u) {
			return KindValueSafe
		}
		return KindShellMarker
	default:
		return c.kind(u)
	}
}

// structClassKind returns the kind of named, a project struct type, as the
// type of a field, from its class.
func (c classifier) structClassKind(named *types.Named) Kind {
	class, ok := c.class(named)
	if !ok {
		return KindShellMarker
	}
	switch class {
	case ClassValue, ClassEmpty:
		return KindValueSafe
	case ClassRecord, ClassShell:
		return KindShellMarker
	}
	return KindShellMarker
}

// structKind returns the strongest kind of st's fields: a shell marker,
// then a collection, else value-safe.
func (c classifier) structKind(st *types.Struct) Kind {
	result := KindValueSafe
	for f := range st.Fields() {
		switch c.kind(f.Type()) {
		case KindShellMarker:
			return KindShellMarker
		case KindCollection:
			result = KindCollection
		case KindValueSafe:
		}
	}
	return result
}

// sealed reports whether iface has an unexported method, so only its own
// package can implement it.
func sealed(iface *types.Interface) bool {
	for m := range iface.Methods() {
		if !m.Exported() {
			return true
		}
	}
	return false
}

// isValueType reports whether t is a value type.
func (c classifier) isValueType(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || !c.isProject(named) {
		return false
	}
	switch u := named.Underlying().(type) {
	case *types.Struct:
		class, ok := c.class(named)
		return ok && class == ClassValue
	case *types.Basic:
		return u.Kind() != types.UnsafePointer
	case *types.Array:
		return c.kind(u.Elem()) == KindValueSafe
	}
	return false
}

// holdsValue reports whether t holds a value.
func (c classifier) holdsValue(t types.Type) bool {
	if c.isValueType(t) {
		return true
	}
	if named, ok := types.Unalias(t).(*types.Named); ok && c.isProject(named) {
		// A project named collection holds what its elements hold. A named
		// struct that isn't a value doesn't: its fields are a shell's.
		switch u := named.Underlying().(type) {
		case *types.Array, *types.Slice, *types.Map, *types.Chan:
			return c.holdsValue(u)
		}
		return false
	}
	switch u := types.Unalias(t).(type) {
	case *types.Array:
		return c.holdsValue(u.Elem())
	case *types.Slice:
		return c.holdsValue(u.Elem())
	case *types.Chan:
		return c.holdsValue(u.Elem())
	case *types.Map:
		return c.holdsValue(u.Key()) || c.holdsValue(u.Elem())
	case *types.Struct:
		return c.structHoldsValue(u)
	}
	return false
}

// structHoldsValue reports whether a field of st, an unnamed struct, holds a
// value.
func (c classifier) structHoldsValue(st *types.Struct) bool {
	for f := range st.Fields() {
		if c.holdsValue(f.Type()) {
			return true
		}
	}
	return false
}

// parseTarget returns the type fn is a parse function of.
func (c classifier) parseTarget(fn *types.Func) (*types.TypeName, bool) {
	sig := fn.Signature()
	if sig.Recv() != nil || fn.Pkg() == nil || !isParseName(fn.Name()) {
		return nil, false
	}
	res := sig.Results()
	if res.Len() != 2 || !types.Identical(res.At(1).Type(), types.Universe.Lookup("error").Type()) {
		return nil, false
	}
	named, ok := types.Unalias(res.At(0).Type()).(*types.Named)
	if !ok || named.Obj().Pkg() != fn.Pkg() || !instantiatedWith(named, sig.TypeParams()) {
		return nil, false
	}
	target := named.Origin().Obj()
	if !c.counts(fn.Pos(), target) {
		return nil, false
	}
	return target, true
}

// isParseName reports whether name is Parse or parse, alone or followed by
// an upper-case letter and more.
func isParseName(name string) bool {
	rest, ok := strings.CutPrefix(name, "Parse")
	if !ok {
		rest, ok = strings.CutPrefix(name, "parse")
	}
	if !ok {
		return false
	}
	if rest == "" {
		return true
	}
	r, _ := utf8.DecodeRuneInString(rest)
	return unicode.IsUpper(r)
}

// instantiatedWith reports whether each type argument of named is the
// type parameter of tparams in the same position, so a generic type's
// origin is instantiated with a function's own type parameters.
func instantiatedWith(named *types.Named, tparams *types.TypeParamList) bool {
	args := named.TypeArgs()
	if args.Len() > tparams.Len() {
		return false
	}
	for i := range args.Len() {
		tp, ok := args.At(i).(*types.TypeParam)
		if !ok || tp != tparams.At(i) {
			return false
		}
	}
	return true
}

// counts reports whether a parse function or method at pos counts for tn:
// one outside a _test.go file always does, and one in a _test.go file only
// for a type declared in a _test.go file, so that code outside tests never
// leans on what only tests declare.
func (c classifier) counts(pos token.Pos, tn *types.TypeName) bool {
	return !c.inTestFile(pos) || c.inTestFile(tn.Pos())
}

// inTestFile reports whether pos is in a _test.go file.
func (c classifier) inTestFile(pos token.Pos) bool {
	return strings.HasSuffix(c.Pass.Fset.PositionFor(pos, false).Filename, "_test.go")
}

// hasPointerMethod reports whether tn, a named type, declares a method with
// a pointer receiver that counts for it.
func (c classifier) hasPointerMethod(tn *types.TypeName) bool {
	named, ok := tn.Type().(*types.Named)
	if !ok {
		return false
	}
	for m := range named.Methods() {
		recv := m.Signature().Recv()
		if recv == nil || !c.counts(m.Pos(), tn) {
			continue
		}
		if _, ok := types.Unalias(recv.Type()).(*types.Pointer); ok {
			return true
		}
	}
	return false
}
