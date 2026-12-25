package main

import (
	"flag"
	"strings"

	"github.com/raeperd/recvcheck"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	var settings recvcheck.Settings

	flag.BoolVar(&settings.DisableBuiltin, "no-builtin-exclude-method", false,
		`disables the default exclude methods such as "UnmarshalJSON"`)
	flag.Func("exclusions", "comma-separated methods to exclude, such as `Server.Shutdown,*.String`", func(s string) error {
		settings.Exclusions = strings.Split(s, ",")
		return nil
	})

	analyzer := recvcheck.NewAnalyzer(settings)
	// singlechecker.Main parses the flags, so settings are complete only once Run is called.
	analyzer.Run = func(pass *analysis.Pass) (any, error) {
		return recvcheck.NewAnalyzer(settings).Run(pass)
	}

	singlechecker.Main(analyzer)
}
