package eval

import (
	"errors"
	"regexp/syntax"
	"strconv"
	"testing"

	"github.com/alecthomas/participle/v2/lexer"
)

// evalRegexp evaluates a call to the regexp function fn on s and pattern,
// with the pattern given as a constant or read from a variable.
func evalRegexp(t *testing.T, fn, s, pattern string, constant bool) (any, error) {
	t.Helper()
	env := newExprEnv(t)
	env.state.strings[env.scope.lookup("S").slot] = s
	arg := strconv.Quote(pattern)
	if !constant {
		env.state.arrays[env.scope.lookup("W").slot].strings[0] = pattern
		arg = "W[0]"
	}
	o, err := env.compile(t, fn+"(S, "+arg+")")
	if err != nil {
		return nil, err
	}
	return env.value(o)
}

func TestRegexp(t *testing.T) {
	tests := []struct {
		fn         string
		s, pattern string
		want       any
	}{
		{"regexp.match", "hello world", "world", true},
		{"regexp.match", "hello world", "^hello", true},
		{"regexp.match", "hello world", "^world", false},
		{"regexp.match", "abc123", `\d+`, true},
		{"regexp.match", "abc", `\d+`, false},
		{"regexp.match", "**..", `^[*.]+$`, true},

		{"regexp.fullmatch", "hello", "hello", true},
		{"regexp.fullmatch", "hello world", "hello", false},
		{"regexp.fullmatch", "abc123", `[a-z]+\d+`, true},
		{"regexp.fullmatch", "abc123!", `[a-z]+\d+`, false},
		{"regexp.fullmatch", "abc123", `\d+`, false},
		{"regexp.fullmatch", "ab", "a|ab", true},

		{"regexp.count", "aaa", "a", int64(3)},
		{"regexp.count", "abab", "ab", int64(2)},
		{"regexp.count", "hello", "xyz", int64(0)},
		{"regexp.count", "a1b2c3", `\d`, int64(3)},
	}
	for _, tt := range tests {
		for _, constant := range []bool{true, false} {
			// Evaluate twice, so that a pattern is also used from the cache.
			for i := 0; i < 2; i++ {
				got, err := evalRegexp(t, tt.fn, tt.s, tt.pattern, constant)
				if err != nil {
					t.Errorf("%s(%q, %q), constant %v: unexpected error: %v", tt.fn, tt.s, tt.pattern, constant, err)
					continue
				}
				if got != tt.want {
					t.Errorf("%s(%q, %q), constant %v = %v, want %v", tt.fn, tt.s, tt.pattern, constant, got, tt.want)
				}
			}
		}
	}
}

func TestRegexpTypes(t *testing.T) {
	for src, want := range map[string]typ{
		`regexp.match(S, "a")`:     typBool,
		`regexp.fullmatch(S, "a")`: typBool,
		`regexp.count(S, "a")`:     typInt,
	} {
		o, err := newExprEnv(t).compile(t, src)
		if err != nil {
			t.Errorf("%s: %v", src, err)
			continue
		}
		if o.typ != want {
			t.Errorf("%s: type = %s, want %s", src, o.typ, want)
		}
	}
}

func TestRegexpInvalidPattern(t *testing.T) {
	pos := lexer.Position{Filename: "test", Offset: 6, Line: 1, Column: 7}

	for _, fn := range []string{"regexp.match", "regexp.fullmatch", "regexp.count"} {
		// A constant pattern is rejected when the call is compiled, and a
		// computed one when it is evaluated.
		for _, constant := range []bool{true, false} {
			_, err := evalRegexp(t, fn, "test", "[invalid", constant)
			var perr ErrInvalidPattern
			if !errors.As(err, &perr) {
				t.Errorf("%s, constant %v: err = %v, want ErrInvalidPattern", fn, constant, err)
				continue
			}
			if perr.Pos != pos {
				t.Errorf("%s, constant %v: Pos = %v, want %v", fn, constant, perr.Pos, pos)
			}
			var serr *syntax.Error
			if !errors.As(err, &serr) || serr.Code != syntax.ErrMissingBracket {
				t.Errorf("%s, constant %v: err = %v, want a missing bracket syntax error", fn, constant, err)
			}
		}
	}

	env := newExprEnv(t)
	_, err := env.compile(t, `regexp.match(S, "[invalid")`)
	if got, want := err.Error(), "1:7: error parsing regexp: missing closing ]: `[invalid`"; got != want {
		t.Errorf("err.Error() = %q, want %q", got, want)
	}
}

func TestRegexpInvalidArguments(t *testing.T) {
	pos := lexer.Position{Filename: "test", Offset: 6, Line: 1, Column: 7}

	for _, fn := range []string{"regexp.match", "regexp.fullmatch", "regexp.count"} {
		for _, args := range []string{``, `S`, `S, "a", "b"`, `N, "a"`, `S, N`, `W, "a"`, `S, 1`} {
			src := fn + "(" + args + ")"
			_, err := newExprEnv(t).compile(t, src)
			if err != (ErrInvalidArgument{Pos: pos}) {
				t.Errorf("%s: err = %#v, want ErrInvalidArgument", src, err)
			}
		}
	}
}
