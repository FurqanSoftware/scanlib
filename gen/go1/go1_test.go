package go1

import (
	"errors"
	"strings"
	"testing"

	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/gen/internal/errs"
)

func generate(t *testing.T, l ...string) ([]byte, error) {
	t.Helper()
	source, err := ast.ParseString("test", strings.Join(l, "\n")+"\n")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return Generate(source)
}

// hasLines reports whether code has the given lines in a row, ignoring their
// indentation.
func hasLines(code []byte, lines ...string) bool {
	var have []string
	for _, l := range strings.Split(string(code), "\n") {
		have = append(have, strings.TrimSpace(l))
	}
	return strings.Contains(strings.Join(have, "\n")+"\n", strings.Join(lines, "\n")+"\n")
}

func TestGenerateUnsupported(t *testing.T) {
	tests := []struct {
		name string
		spec []string
		want string
	}{
		{"function in a condition", []string{`var S string`, `scan S`, `if regexp.match(S, "a")`, `	eol`, `end`}, "unsupported function: regexp.match"},
		{"function in an array length", []string{`var S string`, `scan S`, `var A [toInt64(S)]int`}, "unsupported function: toInt64"},
		{"function in a line target", []string{`var W [3]string`, `scanln W[math.sum(1, 1)]`}, "unsupported function: math.sum"},
		{"function in a for scan target", []string{`var A [3]int`, `for scan A[math.sum(1, 1)]`, `	eol`, `end`}, "unsupported function: math.sum"},
		{"power of a constant expression", []string{`var N int`, `N = (1 + 1) ** 2`}, "unsupported operator: ** on constants"},
	}
	for _, tt := range tests {
		code, err := generate(t, tt.spec...)
		if code != nil || !errors.Is(err, errs.ErrUnsupported) || err.Error() != tt.want {
			t.Errorf("%s: got %q, %v, want %q wrapping errs.ErrUnsupported", tt.name, code, err, tt.want)
		}
	}
}

func TestGenerateConversions(t *testing.T) {
	code, err := generate(t,
		`var N, K int`, `var M int64`, `var F float32`, `var D float64`,
		`scan N, K, M, F, D`,
		`M = N + M`,
		`D = N * 0.5 + M`,
		`N = M`,
		`M = math.max(N, M)`,
		`N = math.max(N, K)`,
		`M = math.min(M, 1)`,
		`D = math.min(F, N)`,
		`M = N ** 2 + M ** K`,
		`D = F ** 2`,
		`for i := M ... 10 ** 3`,
		`	eol`,
		`end`,
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"M = int64(N) + M",
		"D = float64(N)*0.5 + float64(M)",
		"N = int(M)",
		"M = max(int64(N), M)",
		"N = max(N, K)",
		"M = min(M, 1)",
		"D = float64(min(F, float32(N)))",
		"M = int64(ipow(N, 2)) + ipow(M, int64(K))",
		"D = math.Pow(float64(F), 2)",
		"for i := int(M); i < 1000; i++ {",
	} {
		if !hasLines(code, want) {
			t.Errorf("code doesn't have the line %q:\n%s", want, code)
		}
	}
}

func TestGenerateUnusedVariables(t *testing.T) {
	// A variable that the rest of its block never uses, as the Go compiler
	// sees it, is assigned to the blank identifier.
	code, err := generate(t,
		`var read, onlySet, never int`,
		`var got int`,
		`var line, lineElems string`,
		`var W [2]string`,
		`var A, B [3]int`,
		`scan got`,
		`onlySet = read + 1`,
		`scanln line, W[0]`,
		`A[0] = 1`,
		`if got > 0`,
		`	var inner, innerRead int`,
		`	inner = innerRead`,
		`end`,
	)
	if err != nil {
		t.Fatal(err)
	}
	if !hasLines(code, "var read, onlySet, never int", "_ = onlySet", "_ = never", "var got int", "var line, lineElems string", "_ = line", "_ = lineElems", "W := make([]string, 2)", "A := make([]int, 3)", "B := make([]int, 3)", "_ = B") {
		t.Errorf("top-level declarations are not as wanted:\n%s", code)
	}
	if !hasLines(code, "var inner, innerRead int", "_ = inner", "inner = innerRead") {
		t.Errorf("declarations in the branch are not as wanted:\n%s", code)
	}
}

func TestGenerateArrays(t *testing.T) {
	// The loops that make the inner dimensions don't reuse a name that a
	// length reads.
	code, err := generate(t, `var i, k int`, `scan i, k`, `var C [i][k + 1][2]int64`, `scan C[0][0][0]`)
	if err != nil {
		t.Fatal(err)
	}
	if !hasLines(code,
		"C := make([][][]int64, i)",
		"for j := range C {",
		"C[j] = make([][]int64, k+1)",
		"for l := range C[j] {",
		"C[j][l] = make([]int64, 2)",
		"}",
		"}",
	) {
		t.Errorf("array is not made as wanted:\n%s", code)
	}
}

func TestGenerateNoInput(t *testing.T) {
	// A program that reads nothing has no reader, and no imports for one.
	code, err := generate(t, `var N int`, `N = 1`)
	if err != nil {
		t.Fatal(err)
	}
	want := "package main\n\nfunc main() {\n\tvar N int\n\t_ = N\n\tN = 1\n}\n"
	if string(code) != want {
		t.Errorf("got:\n%s\nwant:\n%s", code, want)
	}
}

func TestGenerateSpecError(t *testing.T) {
	code, err := generate(t, `var N int`, `scan N`, `check Q > 0`)
	if code != nil || err == nil || errors.Is(err, errs.ErrUnsupported) || err.Error() != "3:7: undefined: Q" {
		t.Errorf("got %q, %v, want the error of the spec", code, err)
	}
}
