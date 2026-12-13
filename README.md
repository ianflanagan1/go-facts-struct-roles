# go-facts-struct-roles

A Go analysis library that classifies the struct types a module declares, for the analyzers that check values: [go-analyzer-no-mixed-struct-roles](https://github.com/ianflanagan1/go-analyzer-no-mixed-struct-roles), [go-analyzer-no-value-construction-outside-parse-function](https://github.com/ianflanagan1/go-analyzer-no-value-construction-outside-parse-function) and [go-analyzer-no-value-mutation](https://github.com/ianflanagan1/go-analyzer-no-value-mutation). It reports nothing itself. Every classification comes from the code: nothing is opted in or out by comments, annotations or config.

## What it classifies

A project type is a named type declared in the module being analyzed. In the standard library's own packages no type is one.

A **parse function** of `T` is a package-level function, not a method, in `T`'s package and not in a `_test.go` file, named `Parse` or `parse`, alone or followed by an upper-case letter and more (`ParseTotal`, `parseServer`), with exactly two results: `T` and `error`. For a generic `T`, the first result is `T` instantiated with the function's own type parameters, in order: `func parsePair[A, B any](…) (Pair[A, B], error)`.

Each struct type the project declares has a **class**, decided in this order:

- **Empty**: no fields. No rule applies to it.
- **Record**: a field has a non-empty tag. It holds plain data an adapter builds or reads at a boundary.
- **Value**: it has a parse function. The parse function pins the class: a struct with one is a value whatever it holds, and no-mixed-struct-roles reports what it shouldn't hold. A value becomes a shell only by deleting its parse function and every call to it.
- **Shell**: it has a method with a pointer receiver, whatever its fields hold, or a field is a shell marker or a collection. A pointer receiver on a value (one with a parse function) is reported by no-value-mutation instead.
- **Value** otherwise: no tags, no pointer-receiver method, no shell marker, no collection. no-mixed-struct-roles asks it for a parse function.

An anonymous struct field's own fields count as if inline, for tags and kinds alike. A parse function or method in a `_test.go` file doesn't count. A generic struct is classified by its declaration, whatever it is instantiated with; no-mixed-struct-roles reports a type argument a value can't hold.

Each field's type has a **kind**:

- **value-safe**: a basic type other than `unsafe.Pointer`; a project named type whose underlying type is basic or an array of value-safe elements; a project value or empty struct; a project interface with an unexported method (a sealed sum type); a type parameter.
- **shell marker**: a pointer, func, chan or `unsafe.Pointer`; an interface with no unexported method (`error`, `any`, a port) and every unnamed interface; any named type that isn't a project type (`time.Time` and `time.Duration` included); a project shell or record struct; a project named type over a pointer, func, chan or such an interface.
- **collection**: a slice or map, unnamed or a project named type over one.

An unnamed array, named or not, has its element's kind. An unnamed struct has the strongest of its fields' kinds: a shell marker, then a collection.

A **value type** is a project value struct, or a project named type whose underlying type is basic or an array of value-safe elements. Construction and mutation rules apply to these. A type **holds a value** when it is a value type, an unnamed array, slice, map (key or element) or chan whose element holds one, an unnamed struct with a field that holds one, or a project named array, slice, map or chan whose underlying type holds one (`type Registry map[string]Config`); not through a pointer, or through a named struct that isn't a value type.

## Using it

`structroles.NewAnalyzer()` returns the analyzer. Each analyzer that needs it lists it in `Requires` and reads its result:

```go
func NewAnalyzer(structrolesAnalyzer *analysis.Analyzer) *analysis.Analyzer {
	return &analysis.Analyzer{
		Requires: []*analysis.Analyzer{structrolesAnalyzer},
		Run: func(pass *analysis.Pass) (any, error) {
			res, ok := pass.ResultOf[structrolesAnalyzer].(structroles.Result)
			…
		},
		…
	}
}
```

The `Result` answers for the package being analyzed:

- `Structs`: every struct type the package declares, in source order, with its class, whether it has a parse function, and its fields (anonymous struct fields with their own fields) with their tags and kinds.
- `IsProjectType(t)`, `ClassOf(t)`, `KindOf(t)`, `IsValueType(t)`, `HoldsValue(t)`: the terms above, for any type.
- `ParseTarget(fn)`: the type a function is a parse function of.

The analyzer exports a fact on each package-level struct type recording its class, so `ClassOf` knows the class of a struct another package declares even when that package's parse function is unexported, which export data leaves out.

Each analyzer that requires it takes the instance as an argument rather than calling `NewAnalyzer()` itself, so that a program running several of them gives them all one: the analysis framework lets only one analyzer in a program register a fact type. A program that runs one analyzer passes it `structroles.NewAnalyzer()`.

## Known gaps

- A shell struct pointed to (`*orchestrator`) that holds a value in an exported field can be written by reflection-based libraries.
- Generic code from another module instantiated with a value type may build one through `reflect`.
- Immutable collections: values may not hold slices or maps at all until a first-party immutable collection module exists and the classifier recognises it.

## Developing

Run `devbox run -- task setup` once after cloning: it turns on the git
pre-commit hook in `.githooks/`. Before each commit the hook runs `task
pre-commit`, which applies the fixers (formatting, imports, `go mod tidy`),
then runs vet, golangci-lint, the custom analyzers and the unit tests, as
[go-preset-ianf-strict-2](https://github.com/ianflanagan1/go-preset-ianf-strict-2)
gives them, and adds the fixers' changes to the commit. Stage everything
first (`git add -A`): the hook refuses a commit that leaves changes unstaged
or files untracked. `devbox run -- task check` is CI's version: it changes
nothing, and fails where a fixer would change a file. `devbox run --
task --list` lists the rest.

To run parallel Claude Code sessions, each in its own worktree, start each with
`task agent:start` from the repository root. That needs the agent-worktrees
repository checked out at `~/projects/go/agent-worktrees`; the other tasks work
without it.
