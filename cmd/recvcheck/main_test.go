package main_test

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
)

func TestFlags(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "recvcheck.exe") // Windows runs only files with a known extension
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}

	testCases := []struct {
		desc  string
		flags []string
		want  []string
	}{
		{
			desc: "default",
		},
		{
			desc:  "no builtin",
			flags: []string{"-no-builtin-exclude-method"},
			want:  []string{"binary.go", "gob.go", "json.go", "sql.go", "text.go", "xml.go", "yaml.go"},
		},
		{
			desc:  "exclusions",
			flags: []string{"-no-builtin-exclude-method", "-exclusions=SQL.Value,*.MarshalText"},
			want:  []string{"binary.go", "gob.go", "json.go", "xml.go", "yaml.go"},
		},
	}

	for _, test := range testCases {
		for driver, command := range map[string][]string{
			"standalone": {bin},
			"go vet":     {"go", "vet", "-vettool=" + bin},
		} {
			t.Run(test.desc+"/"+driver, func(t *testing.T) {
				args := slices.Concat(command[1:], test.flags, []string{"../../testdata/src/disablebuiltin"})
				out, err := exec.Command(command[0], args...).CombinedOutput()
				if (err != nil) != (len(test.want) > 0) {
					t.Errorf("unexpected exit: %v", err)
				}

				got := regexp.MustCompile(`\w+\.go\b`).FindAllString(string(out), -1)
				slices.Sort(got)
				if got = slices.Compact(got); !slices.Equal(got, test.want) {
					t.Errorf("got findings in %q, want %q\n%s", got, test.want, out)
				}
			})
		}
	}
}
