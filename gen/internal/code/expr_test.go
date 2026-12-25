package code

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/gen/internal/errs"
	"git.furqansoftware.net/toph/scanlib/gen/internal/ir"
	"git.furqansoftware.net/toph/scanlib/types"
)

const vars = "var N int\nvar M int64\nvar F float32\nvar D float64\nvar S string\nvar B bool\nvar A [3]int\nvar G [2][3]string\nvar class int\n"

// value lowers "target = expr" after vars and returns the assigned value.
func value(t *testing.T, target, expr string) ir.Expr {
	t.Helper()
	source, err := ast.ParseString("test", vars+target+" = "+expr+"\n")
	if err != nil {
		t.Fatalf("parse %s: %v", expr, err)
	}
	p, err := ir.Lower(source)
	if err != nil {
		t.Fatalf("lower %s: %v", expr, err)
	}
	return p.Body[len(p.Body)-1].(*ir.Assign).Value
}

// The dialects below stand for the three ways the languages differ: C leaves
// conversions to the language and calls a function for powers, Go converts
// explicitly, and Python has its own operators.
var (
	cLike = &Dialect{
		Power: func(base, exp string, operands types.Type) (string, error) {
			if operands.Kind == types.Float64 {
				return "pow(" + base + ", " + exp + ")", nil
			}
			return "ipow(" + base + ", " + exp + ")", nil
		},
		Int: func(v int64) string {
			if v > 1<<31-1 {
				return fmt.Sprintf("%dLL", v)
			}
			return fmt.Sprint(v)
		},
		Funcs: map[string]func([]string, *ir.Call) (string, error){
			"math.max": func(args []string, _ *ir.Call) (string, error) {
				return "max(" + strings.Join(args, ", ") + ")", nil
			},
		},
	}
	goLike = &Dialect{
		Convert: func(x string, _, to types.Type) string { return to.String() + "(" + x + ")" },
		Funcs: map[string]func([]string, *ir.Call) (string, error){
			"len": func(args []string, _ *ir.Call) (string, error) {
				return "len(" + args[0] + ")", nil
			},
			"toInt64": func(_ []string, call *ir.Call) (string, error) {
				return "", fmt.Errorf("%w: %s with %d arguments", errs.ErrUnsupportedFunction, call.Func, len(call.Args))
			},
		},
	}
	pyLike = &Dialect{
		And: "and", Or: "or",
		True: "True", False: "False",
		IntDiv:  "//",
		PowerOp: "**",
		Name:    Reserved("class", "lambda"),
	}
)

func TestExpr(t *testing.T) {
	tests := []struct {
		dialect *Dialect
		target  string
		expr    string
		want    string
	}{
		// Parentheses appear where the grouping needs them, and nowhere
		// else.
		{cLike, "N", `N - 1 - 2`, `N - 1 - 2`},
		{cLike, "N", `N - (1 - 2)`, `N - (1 - 2)`},
		{cLike, "N", `(N - 1) - 2`, `N - 1 - 2`},
		{cLike, "N", `(N - 2) * 3`, `(N - 2) * 3`},
		{cLike, "N", `N - 2 * 3`, `N - 2 * 3`},
		{cLike, "N", `(N * 2) - 3`, `N * 2 - 3`},
		{cLike, "N", `N / (2 * 3)`, `N / (2 * 3)`},
		{cLike, "N", `N / 2 * 3`, `N / 2 * 3`},
		{cLike, "N", `((N))`, `N`},
		{cLike, "N", `-N`, `-N`},
		{cLike, "N", `-(N + 1)`, `-(N + 1)`},
		{cLike, "N", `-(-N)`, `-(-N)`},
		{cLike, "N", `2 - (-N)`, `2 - -N`},
		{cLike, "N", `A[N - 1] + A[(N + 1) * 2]`, `A[N - 1] + A[(N + 1) * 2]`},
		{cLike, "B", `B || B && B`, `B || B && B`},
		{cLike, "B", `(B || B) && B`, `(B || B) && B`},
		{cLike, "B", `B && (B || B)`, `B && (B || B)`},
		{cLike, "B", `N + 1 < M * 2 && B`, `N + 1 < M * 2 && B`},
		{cLike, "B", `(N < 1) == B`, `(N < 1) == B`},
		{cLike, "B", `B == (N < 1)`, `B == (N < 1)`},
		{cLike, "B", `(N < 1) == (M > 2)`, `(N < 1) == (M > 2)`},

		// Literals.
		{cLike, "M", `5000000000`, `5000000000LL`},
		{cLike, "M", `2147483647`, `2147483647`},
		{goLike, "M", `5000000000`, `5000000000`},
		{cLike, "D", `2.0`, `2.0`},
		{cLike, "D", `0.1`, `0.1`},
		{cLike, "D", `0.0000001`, `1e-07`},
		{cLike, "D", `1000000.0 * 1000000.0 * 1000000.0 * 1000.0`, `1e+06 * 1e+06 * 1e+06 * 1000.0`},
		{cLike, "S", `"a\"b"`, `"a\"b"`},
		{cLike, "B", `true`, `true`},
		{pyLike, "B", `B == false || true`, `B == False or True`},

		// Conversions are written only by a dialect that has them.
		{cLike, "D", `N + M`, `N + M`},
		{goLike, "D", `N + M`, `float64(int64(N) + M)`},
		{goLike, "D", `N * 0.5`, `float64(N) * 0.5`},
		{goLike, "B", `N < M`, `int64(N) < M`},
		{goLike, "N", `M`, `int(M)`},
		{goLike, "D", `(N + M) * F`, `float64(float32(int64(N) + M) * F)`},
		// Without a conversion to write, the operand keeps its own
		// grouping.
		{cLike, "D", `(N + M) * F`, `(N + M) * F`},
		{pyLike, "D", `(N + M) * F`, `(N + M) * F`},

		// Division is integer division only between integers.
		{pyLike, "N", `N / 2`, `N // 2`},
		{pyLike, "D", `N / 2`, `N // 2`},
		{pyLike, "D", `1 / 2`, `1 // 2`},
		{pyLike, "D", `N / 2.0`, `N / 2.0`},
		{pyLike, "D", `D / N`, `D / N`},
		{cLike, "N", `N / 2`, `N / 2`},

		// Powers.
		{cLike, "N", `N ** 2`, `ipow(N, 2)`},
		{cLike, "D", `F ** 2`, `pow(F, 2)`},
		{cLike, "N", `2 * (N + 1) ** (M - 1)`, `2 * ipow(N + 1, M - 1)`},
		{pyLike, "N", `N ** 2`, `N ** 2`},
		{pyLike, "N", `-N ** 2`, `(-N) ** 2`},
		{pyLike, "N", `-(N ** 2)`, `-N ** 2`},
		{pyLike, "N", `2 * N ** 2`, `2 * N ** 2`},
		{pyLike, "N", `(2 * N) ** 2`, `(2 * N) ** 2`},
		{pyLike, "N", `(N ** 2) ** 3`, `(N ** 2) ** 3`},
		{pyLike, "M", `N ** (M ** 3)`, `N ** M ** 3`},
		{pyLike, "N", `N ** (2 ** 3)`, `N ** 8`},
		{pyLike, "D", `N ** (-1.0)`, `N ** (-1.0)`},

		// Operators and names.
		{pyLike, "B", `B && (B || N > 1)`, `B and (B or N > 1)`},
		{pyLike, "N", `class + N`, `class_ + N`},
		{cLike, "N", `class + N`, `class + N`},
		{pyLike, "N", `A[class]`, `A[class_]`},

		// Functions.
		{cLike, "M", `math.max(N + 1, M)`, `max(N + 1, M)`},
		{goLike, "N", `len(G[1]) + len(S)`, `len(G[1]) + len(S)`},
	}
	for _, tt := range tests {
		got, err := tt.dialect.Expr(value(t, tt.target, tt.expr))
		if err != nil {
			t.Errorf("%s: %v", tt.expr, err)
			continue
		}
		if got != tt.want {
			t.Errorf("%s\n got: %s\nwant: %s", tt.expr, got, tt.want)
		}
	}
}

func TestExprUnsupported(t *testing.T) {
	tests := []struct {
		dialect *Dialect
		target  string
		expr    string
		want    string
	}{
		{cLike, "N", `len(A)`, "unsupported function: len"},
		{cLike, "N", `1 + A[len(A) - 1]`, "unsupported function: len"},
		{pyLike, "M", `math.max(N, M)`, "unsupported function: math.max"},
		{goLike, "M", `toInt64(S, 16)`, "unsupported function: toInt64 with 2 arguments"},
		{goLike, "N", `N ** 2`, "unsupported operator: **"},
		{goLike, "M", `math.max(N ** 2, M)`, "unsupported function: math.max"},
		{&Dialect{}, "N", `-(N ** 2)`, "unsupported operator: **"},
	}
	for _, tt := range tests {
		got, err := tt.dialect.Expr(value(t, tt.target, tt.expr))
		if got != "" || !errors.Is(err, errs.ErrUnsupported) || err.Error() != tt.want {
			t.Errorf("%s: got %q, %v, want %q wrapping errs.ErrUnsupported", tt.expr, got, err, tt.want)
		}
	}
}
