package eval

import (
	"math"
	"testing"

	"github.com/alecthomas/participle/v2/lexer"
)

func TestMathBuiltins(t *testing.T) {
	g := float32(0.1)

	tests := []struct {
		src  string
		typ  typ
		want any
	}{
		// The result of abs has the type of its argument.
		{`math.abs(N)`, typInt, int64(7)},
		{`math.abs(Z - N)`, typInt, int64(7)},
		{`math.abs(Z)`, typInt, int64(0)},
		{`math.abs(0 - M)`, typInt64, int64(5000000000)},
		{`math.abs(-5)`, typInt, int64(5)},
		{`math.abs(-5000000000)`, typInt64, int64(5000000000)},
		{`math.abs(-F)`, typFloat64, 2.5},
		{`math.abs(-G)`, typFloat32, float64(g)},
		{`math.abs(-3.14)`, typFloat64, 3.14},

		// min and max widen their arguments, whatever the order.
		{`math.min(N, 3)`, typInt, int64(3)},
		{`math.min(3, N)`, typInt, int64(3)},
		{`math.min(3, 5)`, typInt, int64(3)},
		{`math.min(N, M)`, typInt64, int64(7)},
		{`math.min(M, N)`, typInt64, int64(7)},
		{`math.min(3, 5000000000)`, typInt64, int64(3)},
		{`math.min(F, N)`, typFloat64, 2.5},
		{`math.min(N, F)`, typFloat64, 2.5},
		{`math.min(3.5, 2.5)`, typFloat64, 2.5},
		{`math.min(3, 2.5)`, typFloat64, 2.5},
		{`math.min(G, 1)`, typFloat32, float64(g)},
		{`math.min(G, F)`, typFloat64, float64(g)},
		{`math.max(N, 3)`, typInt, int64(7)},
		{`math.max(3, N)`, typInt, int64(7)},
		{`math.max(N, M)`, typInt64, int64(5000000000)},
		{`math.max(M, N)`, typInt64, int64(5000000000)},
		{`math.max(F, N)`, typFloat64, 7.0},
		{`math.max(N, F)`, typFloat64, 7.0},
		{`math.max(3.5, 2.5)`, typFloat64, 3.5},
		{`math.max(G, 0)`, typFloat32, float64(g)},
		{`math.min(A[0], A[1]) <= math.max(A[0], A[1])`, typBool, true},

		{`math.sqrt(16.0)`, typFloat64, 4.0},
		{`math.sqrt(2)`, typFloat64, math.Sqrt2},
		{`math.sqrt(N)`, typFloat64, math.Sqrt(7)},
		{`math.log2(8.0)`, typFloat64, 3.0},
		{`math.log2(A[0] + 6)`, typFloat64, 4.0},
		{`math.ceil(2.3)`, typFloat64, 3.0},
		{`math.ceil(F)`, typFloat64, 3.0},
		{`math.ceil(N)`, typFloat64, 7.0},
		{`math.floor(2.7)`, typFloat64, 2.0},
		{`math.floor(F)`, typFloat64, 2.0},
		{`math.floor(-F)`, typFloat64, -3.0},

		// pow follows the rules of the ** operator.
		{`math.pow(2, 10)`, typUntypedInt, int64(1024)},
		{`math.pow(2.0, 3.0)`, typUntypedFloat, 8.0},
		{`math.pow(N, 2)`, typInt, int64(49)},
		{`math.pow(2, N)`, typInt, int64(128)},
		{`math.pow(5, Z)`, typInt, int64(1)},
		{`math.pow(M / 100000, 2)`, typInt64, int64(2500000000)},
		{`math.pow(F, 2)`, typFloat64, 6.25},
		{`math.pow(N, 0.5)`, typFloat64, math.Sqrt(7)},
		{`math.pow(G, 2)`, typFloat64, math.Pow(float64(g), 2)},
		{`N < math.pow(10, 6)`, typBool, true},
		{`M < math.pow(10, 6)`, typBool, false},

		// sum is an int unless an argument is an int64.
		{`math.sum()`, typInt, int64(0)},
		{`math.sum(1, 2, 3)`, typInt, int64(6)},
		{`math.sum(N)`, typInt, int64(7)},
		{`math.sum(N, M)`, typInt64, int64(5000000007)},
		{`math.sum(5000000000, 1)`, typInt64, int64(5000000001)},
		{`math.sum(A)`, typInt, int64(60)},
		{`math.sum(L)`, typInt64, int64(1 << 40)},
		{`math.sum(A, N, 1)`, typInt, int64(68)},
		{`math.sum(A, L, A)`, typInt64, int64(1<<40 + 120)},
		{`math.sum(A) > 0 && math.sum(A) < 61`, typBool, true},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			env := newExprEnv(t)
			o, err := env.compile(t, tt.src)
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

func TestMathBuiltinsErrors(t *testing.T) {
	pos := lexer.Position{Filename: "test", Offset: 6, Line: 1, Column: 7}

	tests := []struct {
		src  string
		want error
	}{
		{`math.abs()`, ErrInvalidArgument{Pos: pos}},
		{`math.abs(S)`, ErrInvalidArgument{Pos: pos}},
		{`math.abs(A)`, ErrInvalidArgument{Pos: pos}},
		{`math.abs(1, 2)`, ErrInvalidArgument{Pos: pos}},
		{`math.min(N)`, ErrInvalidArgument{Pos: pos}},
		{`math.min(N, S)`, ErrInvalidArgument{Pos: pos}},
		{`math.min(S, S)`, ErrInvalidArgument{Pos: pos}},
		{`math.min(B, B)`, ErrInvalidArgument{Pos: pos}},
		{`math.min(1, 2, 3)`, ErrInvalidArgument{Pos: pos}},
		{`math.max(N)`, ErrInvalidArgument{Pos: pos}},
		{`math.max(A, N)`, ErrInvalidArgument{Pos: pos}},
		{`math.sqrt()`, ErrInvalidArgument{Pos: pos}},
		{`math.sqrt(S)`, ErrInvalidArgument{Pos: pos}},
		{`math.log2(B)`, ErrInvalidArgument{Pos: pos}},
		{`math.ceil(1, 2)`, ErrInvalidArgument{Pos: pos}},
		{`math.floor(A)`, ErrInvalidArgument{Pos: pos}},
		{`math.pow(2)`, ErrInvalidArgument{Pos: pos}},
		{`math.pow(S, 2)`, ErrInvalidArgument{Pos: pos}},
		{`math.pow(2, B)`, ErrInvalidArgument{Pos: pos}},
		{`math.pow(2, 3, 4)`, ErrInvalidArgument{Pos: pos}},
		{`math.sum(F)`, ErrInvalidArgument{Pos: pos}},
		{`math.sum(1, 2.5)`, ErrInvalidArgument{Pos: pos}},
		{`math.sum(S)`, ErrInvalidArgument{Pos: pos}},
		{`math.sum(W)`, ErrInvalidArgument{Pos: pos}},
		{`math.sum(A, Q)`, ErrInvalidArgument{Pos: pos}},

		// A constant negative exponent is rejected when compiling.
		{`math.pow(2, 0 - 1)`, ErrNegativeExponent{Pos: pos}},
		{`math.pow(N, 0 - 1)`, ErrNegativeExponent{Pos: pos}},
	}
	for _, tt := range tests {
		_, err := newExprEnv(t).compile(t, tt.src)
		if err != tt.want {
			t.Errorf("%s: err = %#v, want %#v", tt.src, err, tt.want)
		}
	}

	env := newExprEnv(t)
	o, err := env.compile(t, `math.pow(2, Z - 1)`)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	_, err = env.value(o)
	if err != (ErrNegativeExponent{Pos: pos}) {
		t.Errorf("math.pow(2, Z - 1): err = %#v, want ErrNegativeExponent", err)
	}
}
