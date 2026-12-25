package recvcheck_test

import (
	"testing"

	"github.com/raeperd/recvcheck"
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
