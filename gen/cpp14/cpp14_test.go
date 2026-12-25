package cpp14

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

func TestGenerateUnsupported(t *testing.T) {
	tests := []struct {
		name string
		spec []string
		want string
	}{
		{"scan bool", []string{`var B bool`, `scan B`}, "unsupported type: bool"},
		{"scan bool element", []string{`var K [2]bool`, `scan K[0]`}, "unsupported type: bool"},
		{"for scan bool", []string{`var N int`, `var B bool`, `for scan N, B`, `	eol`, `end`}, "unsupported type: bool"},
		{"function in a condition", []string{`var S string`, `scan S`, `if regexp.match(S, "a")`, `	eol`, `end`}, "unsupported function: regexp.match"},
		{"function in an array length", []string{`var S string`, `scan S`, `var A [toInt64(S)]int`}, "unsupported function: toInt64"},
		{"function in a line target", []string{`var W [3]string`, `scanln W[math.sum(1, 1)]`}, "unsupported function: math.sum"},
		{"function in a for scanln target", []string{`var W [3]string`, `for scanln W[math.sum(1, 1)]`, `	eol`, `end`}, "unsupported function: math.sum"},
	}
	for _, tt := range tests {
		code, err := generate(t, tt.spec...)
		if code != nil || !errors.Is(err, errs.ErrUnsupported) || err.Error() != tt.want {
			t.Errorf("%s: got %q, %v, want %q wrapping errs.ErrUnsupported", tt.name, code, err, tt.want)
		}
	}
}

func TestGenerateMinMax(t *testing.T) {
	// The template argument is written only when the compiler couldn't
	// deduce it, and one call doesn't affect how the next is written.
	code, err := generate(t,
		`var N, K int`, `var M int64`, `var D float64`,
		`M = math.max(N, M)`,
		`N = math.max(N, K)`,
		`M = math.min(M, 1)`,
		`D = math.min(D, 0.5)`,
		`D = math.min(D, N)`,
		`N = math.min(N, 1)`,
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"M = max<long long>(N, M);",
		"N = max(N, K);",
		"M = min<long long>(M, 1);",
		"D = min<double>(D, 0.5);",
		"D = min<double>(D, N);",
		"N = min<int>(N, 1);",
	} {
		if !strings.Contains(string(code), "\t"+want+"\n") {
			t.Errorf("code doesn't have %q:\n%s", want, code)
		}
	}
}

func TestGenerateEOL(t *testing.T) {
	// The rest of a line is skipped at eol only in a program that reads
	// whole lines somewhere.
	tokens, err := generate(t, `var N int`, `scan N`, `eol`)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(tokens), "ignore") {
		t.Errorf("code skips a line without reading lines:\n%s", tokens)
	}

	lines, err := generate(t, `var N int`, `scan N`, `eol`, `if N > 0`, `	var S string`, `	scanln S`, `end`)
	if err != nil {
		t.Fatal(err)
	}
	want := "\tcin >> N;\n\tcin.ignore(numeric_limits<streamsize>::max(), '\\n');\n"
	if !strings.Contains(string(lines), want) || !strings.Contains(string(lines), "#include <limits>\n") {
		t.Errorf("code doesn't skip the line after reading N:\n%s", lines)
	}
}

func TestGenerateSpecError(t *testing.T) {
	code, err := generate(t, `var N int`, `scan N`, `check Q > 0`)
	if code != nil || err == nil || errors.Is(err, errs.ErrUnsupported) || err.Error() != "3:7: undefined: Q" {
		t.Errorf("got %q, %v, want the error of the spec", code, err)
	}
}
