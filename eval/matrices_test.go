package eval

import (
	"testing"

	"github.com/alecthomas/participle/v2/lexer"
)

func TestMatricesDimensions(t *testing.T) {
	tests := []struct {
		name string
		g    []string
		r, c int64
		want bool
	}{
		{"valid 2x3", []string{"abc", "def"}, 2, 3, true},
		{"wrong rows", []string{"abc"}, 2, 3, false},
		{"wrong cols", []string{"ab", "cd"}, 2, 3, false},
		{"mixed cols", []string{"abc", "de"}, 2, 3, false},
		{"empty", []string{}, 0, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := matricesDimensions(tt.g, tt.r, tt.c)
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMatricesBuiltin(t *testing.T) {
	// W is {"x", "y"}, N is 7 and M is 5000000000.
	for src, want := range map[string]bool{
		`matrices.dimensions(W, 2, 1)`:             true,
		`matrices.dimensions(W, N - 5, len(W[0]))`: true,
		`matrices.dimensions(W, 2, 2)`:             false,
		`matrices.dimensions(W, M, 1)`:             false,
		`matrices.dimensions(W, 1, 1)`:             false,
	} {
		env := newExprEnv(t)
		o, err := env.compile(t, src)
		if err != nil {
			t.Errorf("%s: %v", src, err)
			continue
		}
		got, err := env.value(o)
		if err != nil || o.typ != typBool || got != want {
			t.Errorf("%s = %s %v, %v, want bool %v", src, o.typ, got, err, want)
		}
	}

	pos := lexer.Position{Filename: "test", Offset: 6, Line: 1, Column: 7}
	for _, src := range []string{
		`matrices.dimensions(W)`, `matrices.dimensions(W, 2)`, `matrices.dimensions(A, 2, 1)`,
		`matrices.dimensions(S, 2, 1)`, `matrices.dimensions(W, F, 1)`, `matrices.dimensions(W, 2, "1")`,
		`matrices.dimensions(W, 2, 1, 1)`,
	} {
		_, err := newExprEnv(t).compile(t, src)
		if err != (ErrInvalidArgument{Pos: pos}) {
			t.Errorf("%s: err = %#v, want ErrInvalidArgument", src, err)
		}
	}
}
