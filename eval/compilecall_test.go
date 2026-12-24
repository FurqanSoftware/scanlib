package eval

import (
	"testing"

	"github.com/alecthomas/participle/v2/lexer"
)

func TestCompileCall(t *testing.T) {
	tests := []struct {
		src  string
		typ  typ
		want any
	}{
		{`len(S)`, typInt, int64(3)},
		{`len("")`, typInt, int64(0)},
		{`len("abc def")`, typInt, int64(7)},
		{`len(W[1])`, typInt, int64(1)},
		{`len(A)`, typInt, int64(3)},
		{`len(L)`, typInt, int64(1)},
		{`len(P)`, typInt, int64(1)},
		{`len(Q)`, typInt, int64(1)},
		{`len(W)`, typInt, int64(2)},
		{`len(K)`, typInt, int64(2)},
		{`len(A) == N - 4`, typBool, true},
		{`A[len(A) - 1]`, typInt, int64(30)},

		{`toInt64(N)`, typInt64, int64(7)},
		{`toInt64(M)`, typInt64, int64(5000000000)},
		{`toInt64(5)`, typInt64, int64(5)},
		{`toInt64("123")`, typInt64, int64(123)},
		{`toInt64("-9223372036854775808")`, typInt64, int64(-9223372036854775808)},
		{`toInt64("ff", 16)`, typInt64, int64(255)},
		{`toInt64("101", N - 5)`, typInt64, int64(5)},
		{`toInt64("50000000000") <= 2147483647`, typBool, false},
		{`toInt64(W[0] == "x" || B)`, typ{}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			env := newExprEnv(t)
			o, err := env.compile(t, tt.src)
			if tt.want == nil {
				if _, ok := err.(ErrInvalidArgument); !ok {
					t.Fatalf("err = %#v, want ErrInvalidArgument", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("compile: %v", err)
			}
			if o.typ != tt.typ {
				t.Errorf("type = %s, want %s", o.typ, tt.typ)
			}
			got, err := env.value(o)
			if err != nil {
				t.Fatalf("evaluate: %v", err)
			}
			if got != tt.want {
				t.Errorf("value = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestCompileCallErrors(t *testing.T) {
	at := func(col int) lexer.Position {
		return lexer.Position{Filename: "test", Offset: col - 1, Line: 1, Column: col}
	}

	tests := []struct {
		src  string
		want error
	}{
		{`nosuch(S)`, ErrUndefinedFunction{Pos: at(7), Name: "nosuch"}},
		{`nosuch.fn(S)`, ErrUndefinedFunction{Pos: at(7), Name: "nosuch.fn"}},
		{`N > 0 && nosuch.fn() > 0`, ErrUndefinedFunction{Pos: at(16), Name: "nosuch.fn"}},

		// An undefined function is reported before its arguments.
		{`nosuch(r)`, ErrUndefinedFunction{Pos: at(7), Name: "nosuch"}},
		{`len(r)`, ErrUndefined{Pos: at(11), Name: "r"}},

		{`len()`, ErrInvalidArgument{Pos: at(7)}},
		{`len(N)`, ErrInvalidArgument{Pos: at(7)}},
		{`len(5)`, ErrInvalidArgument{Pos: at(7)}},
		{`len(B)`, ErrInvalidArgument{Pos: at(7)}},
		{`len(S, S)`, ErrInvalidArgument{Pos: at(7)}},
		{`1 + len(A[0])`, ErrInvalidArgument{Pos: at(11)}},

		{`toInt64()`, ErrInvalidArgument{Pos: at(7)}},
		{`toInt64(F)`, ErrInvalidArgument{Pos: at(7)}},
		{`toInt64(1.5)`, ErrInvalidArgument{Pos: at(7)}},
		{`toInt64(A)`, ErrInvalidArgument{Pos: at(7)}},
		{`toInt64("1", "2")`, ErrInvalidArgument{Pos: at(7)}},
		{`toInt64(N, 10)`, ErrInvalidArgument{Pos: at(7)}},
		{`toInt64("1", 10, 2)`, ErrInvalidArgument{Pos: at(7)}},

		// The result type is checked by the surrounding expression.
		{`len(S) == S`, ErrInvalidOperation{Pos: at(14)}},
		{`A[toInt64("1") / 2.0]`, ErrNonIntegerIndex{Pos: at(9)}},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			env := newExprEnv(t)
			_, err := env.compile(t, tt.src)
			if err != tt.want {
				t.Errorf("err = %#v, want %#v", err, tt.want)
			}
		})
	}

	if got, want := (ErrInvalidArgument{Pos: at(7)}).Error(), "1:7: invalid argument"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestCompileCallRuntimeErrors(t *testing.T) {
	for src, want := range map[string]string{
		`toInt64(S)`:                      `strconv.ParseInt: parsing "abc": invalid syntax`,
		`toInt64("zz", 16)`:               `strconv.ParseInt: parsing "zz": invalid syntax`,
		`toInt64("99999999999999999999")`: `strconv.ParseInt: parsing "99999999999999999999": value out of range`,
		`toInt64("1", N * 9)`:             `strconv.ParseInt: parsing "1": invalid base 63`,
	} {
		t.Run(src, func(t *testing.T) {
			env := newExprEnv(t)
			o, err := env.compile(t, src)
			if err != nil {
				t.Fatalf("compile: %v", err)
			}
			_, err = env.value(o)
			if err == nil || err.Error() != want {
				t.Errorf("err = %v, want %q", err, want)
			}
		})
	}
}
