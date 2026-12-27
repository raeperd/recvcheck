package recvcheck_test

import (
	"cmp"
	"slices"
	"testing"

	"github.com/raeperd/recvcheck"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	testCases := []struct {
		desc     string
		settings recvcheck.Settings
	}{
		{
			desc:     "basic",
			settings: recvcheck.Settings{},
		},
		{
			desc:     "builtinmethods",
			settings: recvcheck.Settings{},
		},
		{
			desc:     "disablebuiltin",
			settings: recvcheck.Settings{DisableBuiltin: true},
		},
		{
			desc:     "exclusions",
			settings: recvcheck.Settings{DisableBuiltin: true, Exclusions: []string{"SQL.Value"}},
		},
		{
			desc:     "exclusionswildcard",
			settings: recvcheck.Settings{DisableBuiltin: true, Exclusions: []string{"*.Value"}},
		},
		{
			desc:     "generics",
			settings: recvcheck.Settings{Exclusions: []string{"Stack.Push"}},
		},
		{
			desc:     "methodnames",
			settings: recvcheck.Settings{},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			a := recvcheck.NewAnalyzer(test.settings)

			for _, result := range analysistest.Run(t, analysistest.TestData(), a, test.desc) {
				for _, diagnostic := range result.Diagnostics {
					// Making a receiver a pointer can change behavior without a compile error: json.Marshal(T{}) ignores a MarshalJSON on *T.
					if len(diagnostic.SuggestedFixes) > 0 {
						t.Errorf("%q must not suggest a fix", diagnostic.Message)
					}
				}
			}
		})
	}
}

func TestAnalyzerOrder(t *testing.T) {
	result := analysistest.Run(t, analysistest.TestData(), recvcheck.NewAnalyzer(recvcheck.Settings{}), "methodnames")[0]

	if !slices.IsSortedFunc(result.Diagnostics, func(a, b analysis.Diagnostic) int {
		x, y := result.Pass.Fset.Position(a.Pos), result.Pass.Fset.Position(b.Pos)
		return cmp.Or(cmp.Compare(x.Filename, y.Filename), cmp.Compare(x.Offset, y.Offset))
	}) {
		t.Error("diagnostics are not ordered by filename and offset")
	}
}
