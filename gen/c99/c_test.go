package c99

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
		{"string variable", []string{`var S string`}, "unsupported type: string"},
		{"string array", []string{`var W [3]string`}, "unsupported type: string"},
		{"string declared in a branch", []string{`var N int`, `scan N`, `if N > 1`, `	var S string`, `	eol`, `end`}, "unsupported type: string"},
		{"string comparison", []string{`var B bool`, `B = "a" == "b"`}, "unsupported type: string"},
		{"scan bool", []string{`var B bool`, `scan B`}, "unsupported type: bool"},
		{"scan bool element", []string{`var K [2]bool`, `scan K[0]`}, "unsupported type: bool"},
		{"for scan bool", []string{`var B bool`, `for scan B`, `	eol`, `end`}, "unsupported type: bool"},
		{"function in a condition", []string{`var A [3]int`, `if len(A) > 2`, `	eol`, `end`}, "unsupported function: len"},
		{"function in an array length", []string{`var N int`, `scan N`, `var A [math.max(N, 1)]int`}, "unsupported function: math.max"},
		{"function in a loop bound", []string{`var N int`, `scan N`, `for i := 0 ... math.min(N, 5)`, `	eol`, `end`}, "unsupported function: math.min"},
		{"function in an index", []string{`var A [3]int`, `scan A[len(A) - 1]`}, "unsupported function: len"},
	}
	for _, tt := range tests {
		code, err := generate(t, tt.spec...)
		if code != nil || !errors.Is(err, errs.ErrUnsupported) || err.Error() != tt.want {
			t.Errorf("%s: got %q, %v, want %q wrapping errs.ErrUnsupported", tt.name, code, err, tt.want)
		}
	}
}

func TestGenerateIgnoresChecks(t *testing.T) {
	// A function or a string that only a check uses doesn't make the spec
	// unsupported, since checks are not part of the generated code.
	code, err := generate(t, `var N int`, `scan N`, `check math.max(N, 1) <= 5, toInt64("7") == 7`, `eol`)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(code), "max") || strings.Contains(string(code), "7") {
		t.Errorf("code has part of a check:\n%s", code)
	}
}

func TestGenerateSpecError(t *testing.T) {
	code, err := generate(t, `var N int`, `scan N`, `check Q > 0`)
	if code != nil || err == nil || errors.Is(err, errs.ErrUnsupported) || err.Error() != "3:7: undefined: Q" {
		t.Errorf("got %q, %v, want the error of the spec", code, err)
	}
}
