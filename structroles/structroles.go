// Package structroles classifies the struct types a Go module declares, for
// the analyzers that check values: no-mixed-struct-roles,
// no-value-construction-outside-parse-function and no-value-mutation. It reports
// nothing itself.
//
// A project type is a named type declared in the module of the package
// being analyzed: one whose package path is the module path, or starts with
// it and a slash. A package in no module with a path, as analysistest gives
// every package, has none to compare with, so there a project type is one
// whose package path has the same first element as the analyzed package's.
// In the standard library's own packages no type is a project type.
//
// A parse function of T is a package-level function, not a method, declared
// in T's package, named Parse or parse, alone or
// followed by an upper-case letter and more (ParseTotal, parseServer), with
// two results: T and error. For a generic T, the first result is T
// instantiated with the function's own type parameters, in order.
// One in a _test.go file counts only for a T declared in a _test.go file.
//
// Each struct type the project declares has a class, decided in this
// order: empty when it has no fields; a record when a field has a non-empty
// tag; a value when it has a parse function; a shell when it has a method
// with a pointer receiver, or a field is a shell marker or a collection;
// otherwise a value. A method or parse function in a _test.go file counts
// only for a type declared in a _test.go file, so that code outside tests
// never leans on what only tests declare. The fields of an
// anonymous struct field count as if they were inline. A generic struct is
// classified by its declaration, whatever it is instantiated with.
//
// Each field type has a kind: a shell marker, a collection or value-safe.
// See [Kind].
//
// The analyzer exports a fact on each package-level struct type recording
// its class, since export data leaves out the unexported parse functions
// that may decide it, and gives the requiring analyzers a [Result].
package structroles

import (
	"errors"
	"flag"
	"go/ast"
	"go/types"
	"reflect"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Class is the role a struct type the project declares plays.
type Class string

const (
	// ClassEmpty is a struct with no fields. No rule applies to it.
	ClassEmpty Class = "empty"
	// ClassRecord is a struct with at least one field that has a non-empty
	// tag: plain data an adapter builds or reads at a boundary.
	ClassRecord Class = "record"
	// ClassValue is a struct with no tags that has a parse function, or
	// that has no method with a pointer receiver and holds no shell marker
	// and no collection.
	ClassValue Class = "value"
	// ClassShell is a struct with no tags and no parse function that has a
	// method with a pointer receiver or holds a shell marker or a
	// collection.
	ClassShell Class = "shell"
)

// Kind is what a field's type makes of the struct that holds it.
type Kind string

const (
	// KindValueSafe is a type a value may hold: a basic type other than
	// unsafe.Pointer; a project named type whose underlying type is basic
	// or an array of value-safe elements; a project value or empty struct;
	// a project interface with an unexported method (a sealed sum type); a
	// type parameter; and an unnamed array or struct of these.
	KindValueSafe Kind = "value-safe"
	// KindShellMarker is a type that makes a struct without a parse
	// function a shell: a pointer, func, chan or unsafe.Pointer; an
	// interface with no unexported method, and every unnamed interface;
	// a named type that isn't a project type; a project shell or record
	// struct; a project named type over a pointer, func, chan or such an
	// interface; and an unnamed array or struct holding one of these.
	KindShellMarker Kind = "shell marker"
	// KindCollection is a slice or map, unnamed or a project named type
	// over one, or an unnamed array or struct holding one and no shell
	// marker.
	KindCollection Kind = "collection"
)

// Struct is a struct type the package declares, at package level or inside
// a function.
type Struct struct {
	// Type is the struct's declared name.
	Type *types.TypeName
	// Class is its class.
	Class Class
	// HasParse is whether it has a parse function.
	HasParse bool
	// Fields are its fields, in order.
	Fields []Field
}

// Field is a field of a struct the package declares.
type Field struct {
	// Var is the field.
	Var *types.Var
	// Tag is its tag, empty when it has none.
	Tag string
	// Kind is its kind. For an anonymous struct field it is the strongest
	// of its own fields' kinds: a shell marker, then a collection.
	Kind Kind
	// Fields are an anonymous struct field's own fields, in order, and
	// empty for any other field.
	Fields []Field
}

// Result is what the analyzer gives the analyzers that require it, about
// the package being analyzed.
type Result struct {
	// Structs are the struct types the package declares, in source order.
	Structs []Struct
	c       classifier
}

// classFact records the class of a package-level struct type.
type classFact struct {
	Class Class
}

// AFact marks classFact as a fact.
func (*classFact) AFact() {}

// NewAnalyzer returns the analyzer. Its result is a [Result].
func NewAnalyzer() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:             "structroles",
		Doc:              `classifies the struct types the module declares as empty, records, values or shells; reports nothing`,
		Requires:         []*analysis.Analyzer{inspect.Analyzer},
		URL:              "",
		Flags:            *flag.NewFlagSet("structroles", flag.ContinueOnError),
		RunDespiteErrors: false,
		ResultType:       reflect.TypeFor[Result](),
		FactTypes:        []analysis.Fact{&classFact{Class: ClassEmpty}},
		Run:              run,
	}
}

func run(pass *analysis.Pass) (any, error) {
	c := classifier{
		Pass:     pass,
		Standard: isStandard(pass),
		Local:    map[*types.TypeName]Class{},
		Parsed:   map[*types.TypeName]bool{},
	}
	if c.Standard {
		return Result{Structs: nil, c: c}, nil
	}
	in, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return nil, errors.New("structroles: no inspector result")
	}
	c.findParseFunctions()
	var structs []Struct
	for cur := range in.Root().Preorder((*ast.TypeSpec)(nil)) {
		spec, ok := cur.Node().(*ast.TypeSpec)
		if !ok {
			continue
		}
		tn, st, ok := declaredStruct(pass.TypesInfo, spec)
		if !ok {
			continue
		}
		class := c.localClass(tn, st)
		structs = append(structs, Struct{Type: tn, Class: class, HasParse: c.Parsed[tn], Fields: c.fields(st)})
		if tn.Parent() == pass.Pkg.Scope() {
			pass.ExportObjectFact(tn, &classFact{Class: class})
		}
	}
	return Result{Structs: structs, c: c}, nil
}

// declaredStruct returns the name of the type spec declares and its
// underlying type, and reports false when that isn't a struct type or spec
// declares an alias.
func declaredStruct(info *types.Info, spec *ast.TypeSpec) (*types.TypeName, *types.Struct, bool) {
	tn, ok := info.Defs[spec.Name].(*types.TypeName)
	if !ok || tn.IsAlias() {
		return nil, nil, false
	}
	st, ok := tn.Type().Underlying().(*types.Struct)
	if !ok {
		return nil, nil, false
	}
	return tn, st, true
}

// isStandard reports whether the package being analyzed is the standard
// library's, or one of its tests: one in no module with a path, whose
// import path's first element has no dot, once the .test that names a
// generated test main is set aside. A driver gives a standard-library
// package no module, or one with no path: analysistest gives every package
// a module with no path, so a test for nil alone would classify the
// standard library. A package in a module, even one whose path has no dot,
// is classified, and so is one in no module whose path has a dot.
func isStandard(pass *analysis.Pass) bool {
	first, _, _ := strings.Cut(strings.TrimSuffix(pass.Pkg.Path(), ".test"), "/")
	inModule := pass.Module != nil && pass.Module.Path != ""
	return !inModule && !strings.Contains(first, ".")
}

// IsProjectType reports whether t, through any aliases, is a named type the
// module declares.
func (r Result) IsProjectType(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	return ok && r.c.isProject(named)
}

// ClassOf returns the class of t, through any aliases, when it is a struct
// type the project declares, or an instantiation of a generic one, and
// reports false for any other type. The class of a struct declared in
// another package comes from that package's fact.
func (r Result) ClassOf(t types.Type) (Class, bool) {
	class, ok := r.c.class(t)
	if !ok {
		return "", false
	}
	return class, true
}

// KindOf returns the kind t has as the type of a field: value-safe, a shell
// marker or a collection.
func (r Result) KindOf(t types.Type) Kind {
	return r.c.kind(t)
}

// IsValueType reports whether t, through any aliases, is a value type: a
// project value struct, or an instantiation of a generic one, or a project
// named type whose underlying type is basic, other than unsafe.Pointer, or
// an array of value-safe elements. Construction and mutation rules apply to
// these.
func (r Result) IsValueType(t types.Type) bool {
	return r.c.isValueType(t)
}

// HoldsValue reports whether t holds a value: it is a value type, or an
// unnamed array, slice, map (key or element) or chan whose element holds
// one, an unnamed struct with a field that holds one, or a project named
// array, slice, map or chan whose underlying type holds one
// (type Registry map[string]Config). It doesn't look through pointers or
// through a named struct that isn't a value type, so a shell struct with a
// value field doesn't hold one.
func (r Result) HoldsValue(t types.Type) bool {
	return r.c.holdsValue(t)
}

// ParseTarget returns the type fn is a parse function of, as declared (the
// origin of a generic type), and reports false when fn is no parse
// function.
func (r Result) ParseTarget(fn *types.Func) (*types.TypeName, bool) {
	tn, ok := r.c.parseTarget(fn)
	if !ok {
		return nil, false
	}
	return tn, true
}
