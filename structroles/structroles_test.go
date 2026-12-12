package structroles_test

import (
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/types"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/ianflanagan1/go-facts-struct-roles/structroles"
)

// Fixtures live under testdata/src at dotted import paths, such as
// example.com/classes, so that they don't count as the standard library's.
// The fixtures under example.com are the project's own; other.org/thirdparty
// stands for another module.
//
// The analyzer reports nothing, so its facts are tested with fact
// expectations, `// want Name:"fact"`, and its result with probe, a
// test-only analyzer that reports what the result says.

func runFacts(t *testing.T, pkg string) {
	t.Helper()
	analysistest.Run(t, analysistest.TestData(), structroles.NewAnalyzer(), pkg)
}

func runProbe(t *testing.T, pkg string) {
	t.Helper()
	analysistest.Run(t, analysistest.TestData(), newProbe(), pkg)
}

// newProbe returns an analyzer that reports, from the structroles result,
// each struct the package declares with its class and each of its fields
// with its kind, each parse function with its type, and each variable with
// what every query says about its type.
func newProbe() *analysis.Analyzer {
	structrolesAnalyzer := structroles.NewAnalyzer()
	return &analysis.Analyzer{
		Name:             "probe",
		Doc:              "reports what the structroles result says",
		Requires:         []*analysis.Analyzer{structrolesAnalyzer},
		URL:              "",
		Flags:            *flag.NewFlagSet("probe", flag.ContinueOnError),
		RunDespiteErrors: false,
		ResultType:       nil,
		FactTypes:        nil,
		Run: func(pass *analysis.Pass) (any, error) {
			res, ok := pass.ResultOf[structrolesAnalyzer].(structroles.Result)
			if !ok {
				return nil, errors.New("no structroles result")
			}
			for _, s := range res.Structs {
				pass.Reportf(s.Type.Pos(), "struct %s: %s, parse function %t", s.Type.Name(), s.Class, s.HasParse)
				reportFields(pass, s.Fields)
			}
			for _, f := range pass.Files {
				ast.Inspect(f, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.FuncDecl:
						reportParse(pass, res, n)
					case *ast.ValueSpec:
						reportVars(pass, res, n)
					}
					return true
				})
			}
			return nil, nil
		},
	}
}

func reportFields(pass *analysis.Pass, fields []structroles.Field) {
	for _, f := range fields {
		pass.Reportf(f.Var.Pos(), "field %s: %s", f.Var.Name(), f.Kind)
		reportFields(pass, f.Fields)
	}
}

func reportParse(pass *analysis.Pass, res structroles.Result, decl *ast.FuncDecl) {
	fn, ok := pass.TypesInfo.Defs[decl.Name].(*types.Func)
	if !ok {
		return
	}
	if tn, ok := res.ParseTarget(fn); ok {
		pass.Reportf(decl.Name.Pos(), "%s: parse function of %s", fn.Name(), tn.Name())
	}
}

func reportVars(pass *analysis.Pass, res structroles.Result, spec *ast.ValueSpec) {
	for _, name := range spec.Names {
		t := pass.TypesInfo.TypeOf(name)
		class := "-"
		if c, ok := res.ClassOf(t); ok {
			class = string(c)
		}
		pass.Reportf(name.Pos(), "%s",
			fmt.Sprintf("%s: project %t, class %s, kind %s, value type %t, holds value %t",
				name.Name, res.IsProjectType(t), class, res.KindOf(t), res.IsValueType(t), res.HoldsValue(t)))
	}
}

func TestEachStructIsClassifiedAndItsClassExportedAsAFact(t *testing.T) {
	runFacts(t, "example.com/classes")
}

func TestAGenericStructIsClassifiedByItsDeclaration(t *testing.T) {
	runFacts(t, "example.com/generics")
}

func TestAParseFunctionOrPointerMethodInATestFileCountsOnlyForATypeDeclaredInOne(t *testing.T) {
	runFacts(t, "example.com/testparse")
}

func TestAnImportedStructsClassComesFromItsPackagesFact(t *testing.T) {
	runFacts(t, "example.com/crossing")
}

func TestEachFieldHasTheKindItsTypeGives(t *testing.T) {
	runProbe(t, "example.com/kinds")
}

func TestTheResultAnswersForLocalImportedAndForeignTypes(t *testing.T) {
	runProbe(t, "example.com/queries")
}

func TestOnlyAFunctionOfTheParseShapeIsAParseFunction(t *testing.T) {
	runProbe(t, "example.com/parsefuncs")
}

// The standard library's packages here have no comment that analysistest
// would read as a want expectation, as runtime's and time's do.
func TestTheStandardLibraryGetsNoFacts(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), structroles.NewAnalyzer(), "flag", "strconv")
}
