package check

import (
	"errors"
	"strings"
	"testing"

	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/eval"
)

func TestCheck(t *testing.T) {
	check := func(t *testing.T, spec string) error {
		t.Helper()
		source, err := ast.ParseString("test", spec)
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		return Check(source)
	}

	// A valid spec passes without any input, even though evaluating it
	// would need some.
	valid := lines(
		`var R, C int`,
		`scan R, C`,
		`check R >= 1, R < 25, C >= 1, C < 25`,
		`eol`,
		`var G [R]string`,
		`for i := 0 ... R`,
		`	scan G[i]`,
		`	check len(G[i]) == C, regexp.match(G[i], "^[*.]+$")`,
		`	eol`,
		`end`,
		`eof`,
	)
	if err := check(t, valid); err != nil {
		t.Errorf("valid spec: err = %v", err)
	}

	// Errors keep their types, so callers can tell them apart.
	var (
		undefined   eval.ErrUndefined
		undefinedFn eval.ErrUndefinedFunction
		redeclared  eval.ErrRedeclared
		operation   eval.ErrInvalidOperation
		argument    eval.ErrInvalidArgument
		pattern     eval.ErrInvalidPattern
	)
	tests := []struct {
		spec   string
		target any
		want   string
	}{
		{lines(`var R int`, `scan R`, `check r > 0`), &undefined, "3:7: undefined: r"},
		{lines(`var R int`, `check numbers.even(R)`), &undefinedFn, "2:7: undefined function: numbers.even"},
		{lines(`var R int`, `var R int`), &redeclared, "2:1: redeclared: R"},
		{lines(`var R int`, `var S string`, `if R > 0`, `	R = S`, `end`), &operation, "4:2: invalid operation"},
		{lines(`var R int`, `check strings.alpha(R)`), &argument, "2:7: invalid argument"},
		{lines(`var S string`, `check regexp.match(S, "[a-z")`), &pattern, "2:7: error parsing regexp: missing closing ]: `[a-z`"},
	}
	for _, tt := range tests {
		err := check(t, tt.spec)
		if err == nil {
			t.Errorf("%q: err = nil, want %q", tt.spec, tt.want)
			continue
		}
		if !errors.As(err, tt.target) {
			t.Errorf("%q: err is a %T, want %T", tt.spec, err, tt.target)
		}
		if err.Error() != tt.want {
			t.Errorf("%q: err = %q, want %q", tt.spec, err, tt.want)
		}
	}
}

// lines joins l into the source of a spec, one statement per line.
func lines(l ...string) string {
	return strings.Join(l, "\n") + "\n"
}
