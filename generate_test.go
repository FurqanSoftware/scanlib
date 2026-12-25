package scanlib

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/check"
	"git.furqansoftware.net/toph/scanlib/gen"
	"github.com/google/go-cmp/cmp"
)

var update = flag.Bool("update", false, "rewrite the golden files of the generators")

type language struct {
	key string
	ext string

	// tool is the program that build needs, and build returns the command
	// that runs the code in the file src, compiling it into dir first if
	// the language needs that.
	tool  string
	build func(t *testing.T, src, dir string) []string
}

var (
	langs = []language{
		{
			key:   "c99",
			ext:   ".c",
			tool:  "gcc",
			build: buildC99,
		},
		{
			key:   "cpp14",
			ext:   ".cpp",
			tool:  "g++",
			build: buildCPP14,
		},
		{
			key:   "d8",
			ext:   ".js",
			tool:  "d8",
			build: buildD8,
		},
		{
			key:   "go1",
			ext:   ".go",
			tool:  "go",
			build: buildGo1,
		},
		{
			key:   "java8",
			ext:   ".java",
			tool:  "javac",
			build: buildJava8,
		},
		{
			key:   "nodejs10",
			ext:   ".js",
			tool:  "node",
			build: buildNodeJS10,
		},
		{
			key:   "py3",
			ext:   ".py",
			tool:  "python3",
			build: buildPy3,
		},
	}
)

// TestLanguages checks that the tests cover every language that package gen
// generates code in.
func TestLanguages(t *testing.T) {
	var keys []string
	for _, l := range langs {
		keys = append(keys, l.key)
	}
	sort.Strings(keys)
	if got := gen.Languages(); !slices.Equal(got, keys) {
		t.Errorf("gen.Languages() = %v, tests cover %v", got, keys)
	}
}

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
				if check.Check(n) != nil {
					continue
				}

				t.Run(fi.Name(), func(t *testing.T) {
					golden := filepath.Join("./testdata", fi.Name(), l.key+l.ext)

					code, err := gen.Generate(l.key, n)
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

// sanitizers returns the compiler flags that make a C or C++ program stop on
// a memory error, undefined behaviour or a leak, or nil if a program built
// with them doesn't run reliably here.
var sanitizers = sync.OnceValue(func() []string {
	dir, err := os.MkdirTemp("", "scanlib")
	if err != nil {
		return nil
	}
	defer os.RemoveAll(dir)
	src := filepath.Join(dir, "main.c")
	err = os.WriteFile(src, []byte("int main() { return 0; }\n"), 0o644)
	if err != nil {
		return nil
	}
	flags := []string{"-fsanitize=address,undefined", "-fno-sanitize-recover=all"}
	bin := filepath.Join(dir, "main")
	err = exec.Command("gcc", append(flags, "-o", bin, src)...).Run()
	if err != nil {
		return nil
	}
	// The sanitizer runtime fails to start under some address space
	// layouts, at random from one run to the next, so one clean run doesn't
	// show that it works.
	for i := 0; i < 50; i++ {
		if exec.Command(bin).Run() != nil {
			return nil
		}
	}
	return flags
})

func buildC99(t *testing.T, src, dir string) []string {
	return buildGCC(t, "gcc", "-std=c99", src, dir)
}

func buildCPP14(t *testing.T, src, dir string) []string {
	return buildGCC(t, "g++", "-std=c++14", src, dir)
}

// buildGCC compiles src into dir with the given compiler and standard, and
// returns the command that runs the result.
func buildGCC(t *testing.T, compiler, std, src, dir string) []string {
	bin := filepath.Join(dir, "main")
	args := append([]string{std, "-Wall"}, sanitizers()...)
	args = append(args, "-o", bin, src, "-lm")
	out, err := exec.Command(compiler, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v\n%s", compiler, err, out)
	}
	return []string{bin}
}

func buildGo1(t *testing.T, src, dir string) []string {
	bin := filepath.Join(dir, "main")
	out, err := exec.Command("go", "build", "-o", bin, src).CombinedOutput()
	if err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return []string{bin}
}

// buildJava8 compiles src into dir as the class Solution, and returns the command
// that runs it.
func buildJava8(t *testing.T, src, dir string) []string {
	code, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	main := filepath.Join(dir, "Solution.java")
	err = os.WriteFile(main, code, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("javac", "-source", "8", "-target", "8", "-Xlint:-options", "-d", dir, main).CombinedOutput()
	if err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}
	return []string{"java", "-cp", dir, "Solution"}
}

func buildD8(t *testing.T, src, dir string) []string {
	return []string{"d8", src}
}

func buildNodeJS10(t *testing.T, src, dir string) []string {
	return []string{"node", src}
}

func buildPy3(t *testing.T, src, dir string) []string {
	return []string{"python3", src}
}

// TestGeneratedCode builds the golden file of every spec and runs it against
// each input that the spec accepts. The program must read the input and exit
// cleanly. A language is skipped if its toolchain is not installed.
func TestGeneratedCode(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs generated code")
	}
	for _, l := range langs {
		t.Run(l.key, func(t *testing.T) {
			_, err := exec.LookPath(l.tool)
			if err != nil {
				t.Skipf("%s is not installed", l.tool)
			}
			goldens, err := filepath.Glob(filepath.Join("./testdata", "*", l.key+l.ext))
			if err != nil {
				t.Fatal(err)
			}
			if len(goldens) == 0 {
				t.Fatal("no golden files")
			}
			for _, golden := range goldens {
				specdir := filepath.Dir(golden)
				t.Run(filepath.Base(specdir), func(t *testing.T) {
					t.Parallel()

					cmd := l.build(t, golden, t.TempDir())

					inputs, err := filepath.Glob(filepath.Join(specdir, "inputs", "*.in"))
					if err != nil {
						t.Fatal(err)
					}
					for _, input := range inputs {
						_, err := os.Stat(strings.TrimSuffix(input, ".in") + ".err")
						if err == nil {
							continue
						}
						runGenerated(t, cmd, input)
					}
				})
			}
		})
	}
}

// runGenerated runs cmd with the file input as its standard input, and fails
// the test if it doesn't exit cleanly in time.
func runGenerated(t *testing.T, cmd []string, input string) {
	t.Helper()
	in, err := os.Open(input)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, cmd[0], cmd[1:]...)
	c.Stdin = in
	stderr := bytes.Buffer{}
	c.Stderr = &stderr
	err = c.Run()
	if ctx.Err() != nil {
		t.Errorf("%s: timed out", input)
		return
	}
	if err != nil {
		t.Errorf("%s: %v\n%s", input, err, stderr.Bytes())
	}
}
