package scanlib

import (
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/eval"
	"git.furqansoftware.net/toph/scanlib/gen"
	"git.furqansoftware.net/toph/scanlib/gen/c99"
	"git.furqansoftware.net/toph/scanlib/gen/cpp14"
	"git.furqansoftware.net/toph/scanlib/gen/go1"
	"git.furqansoftware.net/toph/scanlib/gen/py3"
	"github.com/google/go-cmp/cmp"
)

var update = flag.Bool("update", false, "rewrite the golden files of the generators")

type language struct {
	key   string
	ext   string
	genFn func(*ast.Source) ([]byte, error)
}

var (
	langs = []language{
		{
			key:   "c99",
			ext:   ".c",
			genFn: c99.Generate,
		},
		{
			key:   "cpp14",
			ext:   ".cpp",
			genFn: cpp14.Generate,
		},
		{
			key:   "go1",
			ext:   ".go",
			genFn: go1.Generate,
		},
		{
			key:   "py3",
			ext:   ".py",
			genFn: py3.Generate,
		},
	}
)

// TestGenerate generates code in every language for every spec in testdata
// that type-checks. The code must match the spec's golden file for the
// language, and a spec that a generator doesn't support must not have one.
func TestGenerate(t *testing.T) {
	fis, err := os.ReadDir("./testdata")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range langs {
		t.Run(l.key, func(t *testing.T) {
			for _, fi := range fis {
				if strings.HasPrefix(fi.Name(), ".") {
					continue
				}
				specsrc, err := os.ReadFile(filepath.Join("./testdata", fi.Name(), "scanspec"))
				if err != nil {
					t.Fatal(err)
				}
				n, err := ast.ParseString("inputspec", string(specsrc))
				if err != nil {
					t.Fatal(err)
				}
				if eval.Check(n) != nil {
					continue
				}

				t.Run(fi.Name(), func(t *testing.T) {
					golden := filepath.Join("./testdata", fi.Name(), l.key+l.ext)

					code, err := l.genFn(n)
					if errors.Is(err, gen.ErrUnsupported) {
						if *update {
							err := os.Remove(golden)
							if err != nil && !os.IsNotExist(err) {
								t.Fatal(err)
							}
							return
						}
						_, serr := os.Stat(golden)
						if serr == nil {
							t.Errorf("%s exists, but got err == %q", golden, err)
						}
						return
					}
					if err != nil {
						t.Fatal(err)
					}

					if *update {
						err := os.WriteFile(golden, code, 0o644)
						if err != nil {
							t.Fatal(err)
						}
						return
					}

					codesrc, err := os.ReadFile(golden)
					if os.IsNotExist(err) {
						t.Fatalf("%s does not exist; run the test with -update to create it", golden)
					}
					if err != nil {
						t.Fatal(err)
					}
					diff := cmp.Diff(string(codesrc), string(code))
					if diff != "" {
						t.Errorf("want:\n\n%s\n\ngot:\n\n%s\n\ndiff:\n\n%s", codesrc, code, diff)
					}
				})
			}
		})
	}
}
