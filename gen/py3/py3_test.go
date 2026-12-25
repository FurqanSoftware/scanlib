package py3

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

const reader = "import sys\n\ntokens = iter(sys.stdin.read().split())\n\n"

func TestGenerateLines(t *testing.T) {
	tests := []struct {
		name string
		spec []string
		want []string
	}{
		{
			"one token",
			[]string{`var N int`, `var F float64`, `var S string`, `var B bool`, `scan N`, `eol`, `scan F`, `eol`, `scan S`, `eol`, `scan B`, `eol`},
			[]string{`N = int(input())`, `F = float(input())`, `S = input()`, `B = input() == "true"`},
		},
		{
			"tokens of one type",
			[]string{`var A, B int`, `var S, T string`, `var P, Q bool`, `scan A, B`, `eol`, `scan S`, `scan T`, `eol`, `scan P, Q`, `eol`},
			[]string{`A, B = map(int, input().split())`, `S, T = input().split()`, `P, Q = [token == "true" for token in input().split()]`},
		},
		{
			"tokens of mixed types",
			[]string{`var N int`, `var S string`, `var B bool`, `scan N, S, B`, `eol`},
			[]string{`N, S, B = input().split()`, `N = int(N)`, `B = B == "true"`},
		},
		{
			"array created by its line",
			[]string{`var N int`, `scan N`, `eol`, `var A [N]int`, `for i := 0 ... N`, `	scan A[i]`, `end`, `eol`},
			[]string{`N = int(input())`, `A = list(map(int, input().split()))`},
		},
		{
			"array declared before its line",
			[]string{`var N int`, `var A [N]string`, `scan N`, `eol`, `for i := 0 ... N`, `	scan A[i]`, `end`, `eol`},
			[]string{`N = 0`, `A = [""] * N`, `N = int(input())`, `A = input().split()`},
		},
		{
			"part of an array",
			[]string{`var N int`, `scan N`, `eol`, `var A [N + 1]int`, `for i := 1 ... N + 1`, `	scan A[i]`, `end`, `eol`},
			[]string{`N = int(input())`, `A = [0] * (N + 1)`, `A[1:N + 1] = list(map(int, input().split()))`},
		},
		{
			"array after its length on one line",
			[]string{`var N int`, `scan N`, `var A [N]int`, `for i := 0 ... N`, `	scan A[i]`, `end`, `eol`},
			[]string{`N, *A = map(int, input().split())`},
		},
		{
			"rows of a grid",
			[]string{`var G [2][3]bool`, `for i := 0 ... 2`, `	for j := 0 ... 3`, `		scan G[i][j]`, `	end`, `	eol`, `end`},
			[]string{`G = [[False] * 3 for _ in range(2)]`, `for i in range(2):`, `	G[i] = [token == "true" for token in input().split()]`},
		},
		{
			"last line without its end",
			[]string{`var A, B int`, `scan A, B`},
			[]string{`A, B = map(int, input().split())`},
		},
		{
			"whole lines and empty lines",
			[]string{`var N int`, `scan N`, `eol`, `eol`, `var S string`, `for i := 0 ... N`, `	scanln S`, `end`},
			[]string{`N = int(input())`, `input()`, `S = ""`, `for i in range(N):`, `	S = input()`},
		},
		{
			"lines until the end of the input",
			[]string{`var S string`, `for scanln S`, `	check len(S) > 0`, `end`},
			[]string{`S = ""`, `while True:`, `	try:`, `		S = input()`, `	except EOFError:`, `		break`},
		},
	}
	for _, tt := range tests {
		code, err := generate(t, tt.spec...)
		if err != nil {
			t.Errorf("%s: %v", tt.name, err)
			continue
		}
		want := strings.Join(tt.want, "\n") + "\n"
		if string(code) != want {
			t.Errorf("%s: got\n%s\nwant\n%s", tt.name, code, want)
		}
	}
}

func TestGenerateTokens(t *testing.T) {
	tests := []struct {
		name string
		spec []string
		want []string
	}{
		{
			"token read in a branch",
			[]string{`var Q, X int`, `var B bool`, `scan Q`, `if Q == 1`, `	scan X, B`, `end`, `eol`},
			[]string{`X = 0`, `B = False`, `Q = int(next(tokens))`, `if Q == 1:`, `	X = int(next(tokens))`, `	B = next(tokens) == "true"`},
		},
		{
			"line ending inside a loop",
			[]string{`var A, B int`, `scan A`, `for i := 0 ... 1`, `	scan B`, `	eol`, `end`},
			[]string{`B = 0`, `A = int(next(tokens))`, `for i in range(1):`, `	B = int(next(tokens))`},
		},
		{
			"line not ending inside a loop",
			[]string{`var A int`, `for i := 0 ... 2`, `	scan A`, `end`, `eol`},
			[]string{`A = 0`, `for i in range(2):`, `	A = int(next(tokens))`},
		},
		{
			"array after tokens of another type",
			[]string{`var S string`, `var A [2]int`, `scan S`, `for i := 0 ... 2`, `	scan A[i]`, `end`, `eol`},
			[]string{`A = [0] * 2`, `S = next(tokens)`, `for i in range(2):`, `	A[i] = int(next(tokens))`},
		},
		{
			"loop that does more than read",
			[]string{`var N int`, `var A [3]int`, `for i := 0 ... 3`, `	scan A[i]`, `	N = N + A[i]`, `end`, `eol`},
			[]string{`N = 0`, `A = [0] * 3`, `for i in range(3):`, `	A[i] = int(next(tokens))`, `	N = N + A[i]`},
		},
		{
			"tokens until the end of the input",
			[]string{`var A, B int`, `for scan A, B`, `	eol`, `end`},
			[]string{`A = 0`, `B = 0`, `while True:`, `	try:`, `		A = int(next(tokens))`, `		B = int(next(tokens))`, `	except StopIteration:`, `		break`},
		},
	}
	for _, tt := range tests {
		code, err := generate(t, tt.spec...)
		if err != nil {
			t.Errorf("%s: %v", tt.name, err)
			continue
		}
		want := reader + strings.Join(tt.want, "\n") + "\n"
		if string(code) != want {
			t.Errorf("%s: got\n%s\nwant\n%s", tt.name, code, want)
		}
	}
}

func TestGenerateExpressions(t *testing.T) {
	code, err := generate(t,
		`var N, class int`, `var M int64`, `var D float64`, `var B bool`, `var S string`,
		`scan N, class, M, S`, `eol`,
		`M = N / 2 + M`,
		`D = N * 0.5 + M`,
		`M = math.max(N, M) - math.min(class, 3) + math.abs(N) + len(S)`,
		`D = N ** 2 / D`,
		`B = N > 1 && (M < 2 || true)`,
		`if B`,
		`	check N > 0`,
		`else`,
		`	N = 1`,
		`end`,
	)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		`D = 0.0`,
		`B = False`,
		`N, class_, M, S = input().split()`,
		`N = int(N)`,
		`class_ = int(class_)`,
		`M = int(M)`,
		`M = N // 2 + M`,
		`D = N * 0.5 + M`,
		`M = max(N, M) - min(class_, 3) + abs(N) + len(S)`,
		`D = N ** 2 / D`,
		`B = N > 1 and (M < 2 or True)`,
		`if B:`,
		`	pass`,
		`else:`,
		`	N = 1`,
	}, "\n") + "\n"
	if string(code) != want {
		t.Errorf("got\n%s\nwant\n%s", code, want)
	}
}

func TestGenerateUnsupported(t *testing.T) {
	tests := []struct {
		name string
		spec []string
		want string
	}{
		{"function in a condition", []string{`var S string`, `scan S`, `if regexp.match(S, "a")`, `	eol`, `end`}, "unsupported function: regexp.match"},
		{"function in an array length", []string{`var A [math.sum(1, 2)]int`}, "unsupported function: math.sum"},
		{"whole line among tokens", []string{`var N int`, `var S string`, `scan N`, `if N == 1`, `	scan N`, `end`, `eol`, `scanln S`}, "unsupported: scanln among reads that don't fall into lines"},
		{"whole lines until the end among tokens", []string{`var N int`, `var S string`, `scan N`, `for scanln S`, `	check len(S) > 0`, `end`}, "unsupported: scanln among reads that don't fall into lines"},
	}
	for _, tt := range tests {
		code, err := generate(t, tt.spec...)
		if code != nil || !errors.Is(err, errs.ErrUnsupported) || err.Error() != tt.want {
			t.Errorf("%s: got %q, %v, want %q wrapping errs.ErrUnsupported", tt.name, code, err, tt.want)
		}
	}
}

func TestGenerateSpecError(t *testing.T) {
	code, err := generate(t, `var N int`, `scan M`)
	if code != nil || err == nil || errors.Is(err, errs.ErrUnsupported) {
		t.Errorf("got %q, %v, want the error of the spec", code, err)
	}
}
