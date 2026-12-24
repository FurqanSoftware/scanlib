package eval

import (
	"math"
	"testing"

	"git.furqansoftware.net/toph/scanlib/ast"
	"github.com/alecthomas/participle/v2/lexer"
)

// exprEnv is a scope and a state holding the variables that the expression
// tests refer to.
type exprEnv struct {
	scope *scope
	state *state
}

// newExprEnv declares these variables:
//
//	N int = 7, Z int = 0, M int64 = 5000000000
//	F float64 = 2.5, G float32 = 0.1
//	S string = "abc", B bool = true
//	A []int = {10, 20, 30}, L []int64 = {1 << 40}
//	P []float32 = {0.1}, Q []float64 = {0.5}
//	W []string = {"x", "y"}, K []bool = {true, false}
func newExprEnv(t *testing.T) *exprEnv {
	t.Helper()
	sc := newScope()
	syms := map[string]*symbol{}
	for _, d := range []struct {
		name string
		typ  typ
	}{
		{"N", typInt}, {"Z", typInt}, {"M", typInt64},
		{"F", typFloat64}, {"G", typFloat32},
		{"S", typString}, {"B", typBool},
		{"A", arrayOf(typInt)}, {"L", arrayOf(typInt64)},
		{"P", arrayOf(typFloat32)}, {"Q", arrayOf(typFloat64)},
		{"W", arrayOf(typString)}, {"K", arrayOf(typBool)},
	} {
		syms[d.name] = mustDeclare(t, sc, d.name, d.typ)
	}

	st := newState(sc.layout)
	st.ints[syms["N"].slot] = 7
	st.ints[syms["Z"].slot] = 0
	st.ints[syms["M"].slot] = 5000000000
	st.floats[syms["F"].slot] = 2.5
	st.floats[syms["G"].slot] = float64(float32(0.1))
	st.strings[syms["S"].slot] = "abc"
	st.bools[syms["B"].slot] = true
	st.arrays[syms["A"].slot].ints = []int{10, 20, 30}
	st.arrays[syms["L"].slot].int64s = []int64{1 << 40}
	st.arrays[syms["P"].slot].float32s = []float32{0.1}
	st.arrays[syms["Q"].slot].float64s = []float64{0.5}
	st.arrays[syms["W"].slot].strings = []string{"x", "y"}
	st.arrays[syms["K"].slot].bools = []bool{true, false}
	return &exprEnv{scope: sc, state: st}
}

// compile compiles src as an expression. Positions in errors are those of the
// expression within "check " + src.
func (e *exprEnv) compile(t *testing.T, src string) (operand, error) {
	t.Helper()
	source, err := ast.ParseString("test", "check "+src+"\n")
	if err != nil {
		t.Fatalf("parse %q: %v", src, err)
	}
	c := compiler{scope: e.scope}
	return c.expr(&source.Block.Statements[0].CheckStmt.ExprList[0])
}

// value evaluates o and returns its value, or the error it panicked with.
// Integers are returned as int64 and floats as float64.
func (e *exprEnv) value(o operand) (v any, err error) {
	defer func() {
		if r := recover(); r != nil {
			rerr, ok := r.(error)
			if !ok {
				panic(r)
			}
			err = rerr
		}
	}()
	switch {
	case o.typ == typUntypedInt:
		return o.ci, nil
	case o.typ == typUntypedFloat:
		return o.cf, nil
	case o.typ.array:
		return *o.a(e.state), nil
	}
	switch o.typ.storage() {
	case storageInt:
		return o.i(e.state), nil
	case storageFloat:
		return o.f(e.state), nil
	case storageString:
		return o.s(e.state), nil
	default:
		return o.b(e.state), nil
	}
}

func TestCompileExpr(t *testing.T) {
	g := float32(0.1)

	tests := []struct {
		src  string
		typ  typ
		want any
	}{
		// Literals and constant folding.
		{`5`, typUntypedInt, int64(5)},
		{`2.5`, typUntypedFloat, 2.5},
		{`"a b"`, typString, "a b"},
		{`-5`, typUntypedInt, int64(-5)},
		{`-2.5`, typUntypedFloat, -2.5},
		{`2 * 3 + 1`, typUntypedInt, int64(7)},
		{`7 / 2`, typUntypedInt, int64(3)},
		{`7 / 2.0`, typUntypedFloat, 3.5},
		{`1 + 0.5`, typUntypedFloat, 1.5},
		{`10 ** 18`, typUntypedInt, int64(1000000000000000000)},
		{`2 ** 0.5`, typUntypedFloat, math.Sqrt2},
		{`(1 + 2) * 3`, typUntypedInt, int64(9)},

		// Variables.
		{`N`, typInt, int64(7)},
		{`M`, typInt64, int64(5000000000)},
		{`F`, typFloat64, 2.5},
		{`G`, typFloat32, float64(g)},
		{`S`, typString, "abc"},
		{`B`, typBool, true},
		{`+N`, typInt, int64(7)},
		{`-N`, typInt, int64(-7)},
		{`-F`, typFloat64, -2.5},
		{`(N)`, typInt, int64(7)},

		// Predeclared constants.
		{`true`, typBool, true},
		{`false`, typBool, false},
		{`true != false`, typBool, true},

		// Integer arithmetic, precedence and associativity.
		{`N + 1`, typInt, int64(8)},
		{`1 + N`, typInt, int64(8)},
		{`N - 3 - 2`, typInt, int64(2)},
		{`2 + N * 3`, typInt, int64(23)},
		{`(2 + N) * 3`, typInt, int64(27)},
		{`N / 2`, typInt, int64(3)},
		{`-N / 2`, typInt, int64(-3)},
		{`100 / N / 2`, typInt, int64(7)},
		{`N * 1000000000`, typInt, int64(7000000000)},

		// Widening does not depend on operand order.
		{`N + M`, typInt64, int64(5000000007)},
		{`M + N`, typInt64, int64(5000000007)},
		{`N * 0.5`, typFloat64, 3.5},
		{`0.5 * N`, typFloat64, 3.5},
		{`N + F`, typFloat64, 9.5},
		{`F + N`, typFloat64, 9.5},
		{`M + F`, typFloat64, 5000000002.5},
		{`F / 2`, typFloat64, 1.25},
		{`N / 2.0`, typFloat64, 3.5},
		{`G + F`, typFloat64, float64(g) + 2.5},
		{`F + G`, typFloat64, float64(g) + 2.5},

		// float32 operations round to float32.
		{`G + 0.2`, typFloat32, float64(g + float32(0.2))},
		{`0.2 + G`, typFloat32, float64(g + float32(0.2))},
		{`G * 3`, typFloat32, float64(g * 3)},
		{`G + N`, typFloat32, float64(g + 7)},
		{`M + G`, typFloat32, float64(float32(5000000000) + g)},
		{`G / 3`, typFloat32, float64(g / 3)},
		{`-G`, typFloat32, -float64(g)},

		// Float division by zero is not an error.
		{`F / 0`, typFloat64, math.Inf(1)},
		{`F / Z`, typFloat64, math.Inf(1)},

		// Comparisons.
		{`N == 7`, typBool, true},
		{`N != 7`, typBool, false},
		{`N < 7`, typBool, false},
		{`N <= 7`, typBool, true},
		{`N > 6`, typBool, true},
		{`N >= 8`, typBool, false},
		{`7 == N`, typBool, true},
		{`N < M`, typBool, true},
		{`M < N`, typBool, false},
		{`M <= 5000000000`, typBool, true},
		{`N < 5000000000`, typBool, true},
		{`1 < 2.5`, typBool, true},
		{`2.5 > 1`, typBool, true},
		{`0 != 0`, typBool, false},
		{`F > 2`, typBool, true},
		{`2 < F`, typBool, true},
		{`N > F`, typBool, true},
		{`F < N`, typBool, true},
		{`F == 2.5`, typBool, true},
		{`G == 0.1`, typBool, true},
		{`G == F`, typBool, false},
		{`S == "abc"`, typBool, true},
		{`S != "abc"`, typBool, false},
		{`"abc" == S`, typBool, true},
		{`B == true`, typBool, true},
		{`B != B`, typBool, false},
		{`N + 1 == 2 * 4`, typBool, true},

		// Logical operators.
		{`N == 7 && F > 2`, typBool, true},
		{`N == 7 && F > 3`, typBool, false},
		{`N == 0 || F > 2`, typBool, true},
		{`N == 0 || F > 3`, typBool, false},
		{`N == 0 || N == 1 || N == 7`, typBool, true},
		{`N == 7 && F > 2 && S == ""`, typBool, false},
		{`N == 0 && F > 2 || B`, typBool, true},
		{`B || N == 0 && F > 2`, typBool, true},
		{`(B || N == 0) && F > 3`, typBool, false},

		// The right operand is not evaluated when the left one decides.
		{`Z == 0 || A[Z-1] > 0`, typBool, true},
		{`Z > 0 && A[Z-1] > 0`, typBool, false},
		{`Z == 0 || N / Z > 0`, typBool, true},

		// Arrays.
		{`A[0]`, typInt, int64(10)},
		{`A[2]`, typInt, int64(30)},
		{`A[N - 6]`, typInt, int64(20)},
		{`A[M - 4999999998]`, typInt, int64(30)},
		{`A[A[0] / 10]`, typInt, int64(20)},
		{`A[0] + A[1]`, typInt, int64(30)},
		{`L[0]`, typInt64, int64(1 << 40)},
		{`P[0]`, typFloat32, float64(g)},
		{`Q[0]`, typFloat64, 0.5},
		{`W[1]`, typString, "y"},
		{`K[1]`, typBool, false},
		{`W[0] == "x" && K[0]`, typBool, true},
		{`A`, arrayOf(typInt), array{ints: []int{10, 20, 30}}},

		// Exponentiation.
		{`N ** 2`, typInt, int64(49)},
		{`2 ** N`, typInt, int64(128)},
		{`N ** Z`, typInt, int64(1)},
		{`-N ** 2`, typInt, int64(49)},
		{`2 * N ** 2`, typInt, int64(98)},
		{`(M / 100000) ** 2`, typInt64, int64(2500000000)},
		{`2 ** (M / 100000000)`, typInt64, int64(1) << 50},
		{`N ** A[0]`, typInt, int64(282475249)},
		{`2.0 ** N`, typFloat64, 128.0},
		{`N ** 0.5`, typFloat64, math.Sqrt(7)},
		{`F ** 2`, typFloat64, 6.25},
		{`4 ** (0.0 - 0.5)`, typUntypedFloat, 0.5},
		{`N ** (0.0 - 1)`, typFloat64, 1.0 / 7},
		{`G ** 2`, typFloat64, math.Pow(float64(g), 2)},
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
			if a, ok := got.(array); ok {
				want := tt.want.(array)
				if len(a.ints) != len(want.ints) || a.ints[0] != want.ints[0] || a.ints[2] != want.ints[2] {
					t.Errorf("value = %v, want %v", a, want)
				}
				return
			}
			if got != tt.want {
				t.Errorf("value = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestCompileExprShadowedConstant(t *testing.T) {
	env := newExprEnv(t)
	sym := mustDeclare(t, env.scope, "true", typInt)
	env.state = newState(env.scope.layout)
	env.state.ints[sym.slot] = 3

	o, err := env.compile(t, `true + 1`)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	got, err := env.value(o)
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if o.typ != typInt || got != int64(4) {
		t.Errorf("true + 1 = %s %v, want int 4", o.typ, got)
	}
}

func TestCompileExprErrors(t *testing.T) {
	// Columns count from the start of "check <src>".
	at := func(col int) lexer.Position {
		return lexer.Position{Filename: "test", Offset: col - 1, Line: 1, Column: col}
	}

	tests := []struct {
		src  string
		want error
	}{
		{`r > 0`, ErrUndefined{Pos: at(7), Name: "r"}},
		{`N > 0 && r > 0`, ErrUndefined{Pos: at(16), Name: "r"}},
		{`A[r]`, ErrUndefined{Pos: at(9), Name: "r"}},

		{`len(S)`, ErrUndefinedFunction{Pos: at(7), Name: "len"}},
		{`strings.alpha(S)`, ErrUndefinedFunction{Pos: at(7), Name: "strings.alpha"}},

		// Operators need matching operand types.
		{`N + S`, ErrInvalidOperation{Pos: at(9)}},
		{`S + S`, ErrInvalidOperation{Pos: at(9)}},
		{`B * 2`, ErrInvalidOperation{Pos: at(9)}},
		{`A + 1`, ErrInvalidOperation{Pos: at(9)}},
		{`N == S`, ErrInvalidOperation{Pos: at(9)}},
		{`S == 1`, ErrInvalidOperation{Pos: at(9)}},
		{`B == 1`, ErrInvalidOperation{Pos: at(9)}},
		{`A == A`, ErrInvalidOperation{Pos: at(9)}},
		{`S < "b"`, ErrInvalidOperation{Pos: at(9)}},
		{`B >= true`, ErrInvalidOperation{Pos: at(9)}},
		{`1 < N < 9`, ErrInvalidOperation{Pos: at(13)}},
		{`N && B`, ErrInvalidOperation{Pos: at(9)}},
		{`B || 1`, ErrInvalidOperation{Pos: at(9)}},
		{`B && S == "abc" && N`, ErrInvalidOperation{Pos: at(23)}},
		{`-S`, ErrInvalidOperation{Pos: at(8)}},
		{`-B`, ErrInvalidOperation{Pos: at(8)}},
		{`S ** 2`, ErrInvalidOperation{Pos: at(12)}},
		{`2 ** B`, ErrInvalidOperation{Pos: at(12)}},

		// Indexing.
		{`N[0]`, ErrInvalidOperation{Pos: at(9)}},
		{`true[0]`, ErrInvalidOperation{Pos: at(12)}},
		{`A[F]`, ErrNonIntegerIndex{Pos: at(9)}},
		{`A[1.0]`, ErrNonIntegerIndex{Pos: at(9)}},
		{`A[S]`, ErrNonIntegerIndex{Pos: at(9)}},
		{`A[B]`, ErrNonIntegerIndex{Pos: at(9)}},

		// Constant zero divisors and negative exponents.
		{`N / 0`, ErrDivisionByZero{Pos: at(9)}},
		{`1 / 0`, ErrDivisionByZero{Pos: at(9)}},
		{`N / (2 - 2)`, ErrDivisionByZero{Pos: at(9)}},
		{`N ** (0 - 1)`, ErrNegativeExponent{Pos: at(12)}},
		{`2 ** (0 - 1)`, ErrNegativeExponent{Pos: at(12)}},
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
}

func TestCompileExprRuntimeErrors(t *testing.T) {
	at := func(col int) lexer.Position {
		return lexer.Position{Filename: "test", Offset: col - 1, Line: 1, Column: col}
	}

	tests := []struct {
		src  string
		want error
	}{
		{`A[3]`, ErrInvalidIndex{Pos: at(9), Index: 3, Length: 3}},
		{`A[N]`, ErrInvalidIndex{Pos: at(9), Index: 7, Length: 3}},
		{`A[Z - 1]`, ErrInvalidIndex{Pos: at(9), Index: -1, Length: 3}},
		{`W[2] == "x"`, ErrInvalidIndex{Pos: at(9), Index: 2, Length: 2}},
		{`Z > 0 || A[Z - 1] > 0`, ErrInvalidIndex{Pos: at(18), Index: -1, Length: 3}},

		{`N / Z`, ErrDivisionByZero{Pos: at(9)}},
		{`M / (N - 7)`, ErrDivisionByZero{Pos: at(9)}},
		{`Z == 0 && N / Z > 0`, ErrDivisionByZero{Pos: at(19)}},

		{`N ** (Z - 1)`, ErrNegativeExponent{Pos: at(12)}},
		{`2 ** (Z - M)`, ErrNegativeExponent{Pos: at(12)}},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			env := newExprEnv(t)
			o, err := env.compile(t, tt.src)
			if err != nil {
				t.Fatalf("compile: %v", err)
			}
			got, err := env.value(o)
			if err != tt.want {
				t.Errorf("value = %v, err = %#v, want err %#v", got, err, tt.want)
			}
		})
	}
}
