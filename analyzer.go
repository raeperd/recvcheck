package recvcheck

import (
	"cmp"
	"fmt"
	"go/ast"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// NewAnalyzer returns a new analyzer to check for receiver type consistency.
func NewAnalyzer(s Settings) *analysis.Analyzer {
	a := &analyzer{
		excluded: map[string]struct{}{},
	}

	if !s.DisableBuiltin {
		// Default excludes for Unmarshal/Decode methods https://github.com/raeperd/recvcheck/issues/17
		a.excluded = map[string]struct{}{
			"*.UnmarshalText":     {},
			"*.UnmarshalJSON":     {},
			"*.UnmarshalJSONFrom": {},
			"*.UnmarshalYAML":     {},
			"*.UnmarshalXML":      {},
			"*.UnmarshalBinary":   {},
			"*.GobDecode":         {},
			"*.Scan":              {},
		}
	}

	for _, exclusion := range s.Exclusions {
		a.excluded[exclusion] = struct{}{}
	}

	return &analysis.Analyzer{
		Name:     "recvcheck",
		Doc:      "checks for receiver type consistency",
		Run:      a.run,
		Requires: []*analysis.Analyzer{inspect.Analyzer},
	}
}

// Settings is the configuration for the analyzer.
type Settings struct {
	// DisableBuiltin if true, disables the built-in method excludes.
	// Built-in excluded methods:
	//   - "UnmarshalText"
	//   - "UnmarshalJSON"
	//   - "UnmarshalJSONFrom"
	//   - "UnmarshalYAML"
	//   - "UnmarshalXML"
	//   - "UnmarshalBinary"
	//   - "GobDecode"
	//   - "Scan"
	DisableBuiltin bool

	// Exclusions format is `struct_name.method_name` (ex: `Foo.MethodName`).
	// A wildcard `*` can use as a struct name (ex: `*.MethodName`).
	Exclusions []string
}

type analyzer struct {
	excluded map[string]struct{}
}

func (r *analyzer) run(pass *analysis.Pass) (any, error) {
	inspector := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	structs := map[string]*structType{}
	inspector.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(n ast.Node) {
		funcDecl, ok := n.(*ast.FuncDecl)
		if !ok || funcDecl.Recv == nil || len(funcDecl.Recv.List) != 1 {
			return
		}

		recv, isStar := recvTypeIdent(funcDecl.Recv.List[0].Type)
		if recv == nil {
			return
		}

		if r.isExcluded(recv, funcDecl) {
			return
		}

		st, ok := structs[recv.Name]
		if !ok {
			structs[recv.Name] = &structType{}
			st = structs[recv.Name]
		}

		if isStar {
			st.starMethods = append(st.starMethods, funcDecl.Name.Name)
		} else {
			st.valueMethods = append(st.valueMethods, funcDecl.Name.Name)
		}
	})

	var diagnostics []analysis.Diagnostic
	for recv, st := range structs {
		if len(st.starMethods) > 0 && len(st.valueMethods) > 0 {
			// Name up to three methods of the less used kind, or the value receivers on a tie.
			kind, names, more := "Value", st.valueMethods, ""
			if len(st.starMethods) < len(st.valueMethods) {
				kind, names = "Pointer", st.starMethods
			}
			if len(names) > 3 {
				names, more = names[:3], fmt.Sprintf(" and %d more", len(names)-3)
			}
			diagnostics = append(diagnostics, analysis.Diagnostic{
				Pos: pass.Pkg.Scope().Lookup(recv).Pos(),
				// golangci-lint users match the first sentence in exclusion rules, so only append to it.
				Message: fmt.Sprintf("the methods of %q use pointer receiver and non-pointer receiver. %s receiver on %s%s", recv, kind, strings.Join(names, ", "), more),
			})
		}
	}

	// Compare filenames, not raw positions: files are parsed in parallel, so their Pos order varies between runs.
	slices.SortFunc(diagnostics, func(a, b analysis.Diagnostic) int {
		x, y := pass.Fset.Position(a.Pos), pass.Fset.Position(b.Pos)
		return cmp.Or(cmp.Compare(x.Filename, y.Filename), cmp.Compare(x.Offset, y.Offset))
	})
	for _, d := range diagnostics {
		pass.Report(d)
	}

	return nil, nil
}

func (r *analyzer) isExcluded(recv *ast.Ident, f *ast.FuncDecl) bool {
	if f.Name == nil || f.Name.Name == "" {
		return true
	}

	_, found := r.excluded[recv.Name+"."+f.Name.Name]
	if found {
		return true
	}

	_, found = r.excluded["*."+f.Name.Name]

	return found
}

type structType struct {
	starMethods  []string
	valueMethods []string
}

func recvTypeIdent(r ast.Expr) (*ast.Ident, bool) {
	switch n := r.(type) {
	case *ast.StarExpr:
		i, _ := recvTypeIdent(n.X)
		return i, true

	case *ast.ParenExpr:
		return recvTypeIdent(n.X)

	case *ast.IndexExpr:
		return recvTypeIdent(n.X)

	case *ast.IndexListExpr:
		return recvTypeIdent(n.X)

	case *ast.Ident:
		return n, false
	}

	return nil, false
}
