package js

import (
	"errors"
	"strings"
	"testing"

	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/gen/internal/errs"
)

func parse(t *testing.T, l ...string) *ast.Source {
	t.Helper()
	source, err := ast.ParseString("test", strings.Join(l, "\n")+"\n")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return source
}

func lines(l ...string) string {
	return strings.Join(l, "\n") + "\n"
}

const (
	nodeLines  = "const lines = require(\"fs\").readFileSync(0, \"utf8\").replace(/\\n$/, \"\").split(\"\\n\");\nlet line = 0;\n\n"
	nodeTokens = "const tokens = require(\"fs\").readFileSync(0, \"utf8\").match(/\\S+/g) || [];\nlet token = 0;\n\n"
	d8Tokens   = "const lines = [];\nfor (let line = readline(); line !== undefined; line = readline()) {\n\tlines.push(line);\n}\nconst tokens = lines.join(\"\\n\").match(/\\S+/g) || [];\nlet token = 0;\n\n"
)

func TestLines(t *testing.T) {
	// The reads fall into whole lines, so D8 needs no code around them and
	// Node reads from the lines it split the input into.
	tests := []struct {
		name string
		spec []string
		d8   string
	}{
		{
			"one number",
			[]string{`var N int`, `scan N`, `eol`},
			lines(`let N = Number(readline());`),
		},
		{
			"one string",
			[]string{`var S string`, `scan S`, `eol`},
			lines(`let S = readline().trim();`),
		},
		{
			"numbers of one type",
			[]string{`var A, B int`, `scan A, B`, `eol`},
			lines(`let [A, B] = readline().trim().split(/\s+/).map(Number);`),
		},
		{
			"mixed types",
			[]string{`var N int`, `var M int64`, `var S string`, `var B bool`, `scan N, M, S, B`, `eol`},
			lines(`let [N, M, S, B] = readline().trim().split(/\s+/);`, `N = Number(N);`, `M = BigInt(M);`, `B = B === "true";`),
		},
		{
			"an array replaces its declaration",
			[]string{`var N int`, `scan N`, `eol`, `var A [N]int64`, `for i := 0 ... N`, `	scan A[i]`, `end`, `eol`},
			lines(`let N = Number(readline());`, `let A = readline().trim().split(/\s+/).map(BigInt);`),
		},
		{
			"a count and its array on one line",
			[]string{`var N int`, `scan N`, `var A [N]int`, `for i := 0 ... N`, `	scan A[i]`, `end`, `eol`},
			lines(`let [N, ...A] = readline().trim().split(/\s+/).map(Number);`),
		},
		{
			"rows of a grid",
			[]string{`var R, C int`, `scan R, C`, `eol`, `var G [R][C]bool`, `for i := 0 ... R`, `	for j := 0 ... C`, `		scan G[i][j]`, `	end`, `	eol`, `end`},
			lines(
				`let [R, C] = readline().trim().split(/\s+/).map(Number);`,
				`let G = Array.from({ length: R }, () => new Array(C).fill(false));`,
				`for (let i = 0; i < R; i++) {`,
				`	G[i] = readline().trim().split(/\s+/).map((token) => token === "true");`,
				`}`,
			),
		},
		{
			"a variable declared earlier is assigned, not declared again",
			[]string{`var A, B int`, `scan B`, `eol`, `scan A, B`, `eol`},
			lines(`let B = Number(readline());`, `let A;`, `[A, B] = readline().trim().split(/\s+/).map(Number);`),
		},
		{
			"whole lines",
			[]string{`var N int`, `scan N`, `eol`, `var S, T string`, `scanln S`, `for scanln T`, `	eol`, `end`},
			lines(`let N = Number(readline());`, `let T = "";`, `let S = readline();`, `while ((T = readline()) !== undefined) {`, `	readline();`, `}`),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := parse(t, tt.spec...)
			got, err := D8(source)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.d8 {
				t.Errorf("D8 got:\n%s\nwant:\n%s", got, tt.d8)
			}

			got, err = Node(source)
			if err != nil {
				t.Fatal(err)
			}
			want := nodeLines + strings.ReplaceAll(tt.d8, "readline()", "lines[line++]")
			want = strings.ReplaceAll(want, "while ((T = lines[line++]) !== undefined) {\n", "while (line < lines.length) {\n\tT = lines[line++];\n")
			if string(got) != want {
				t.Errorf("Node got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestTokens(t *testing.T) {
	// The reads don't fall into lines, so both runtimes read tokens, and
	// differ only in how they collect them.
	tests := []struct {
		name string
		spec []string
		want string
	}{
		{
			"a line shared with later reads",
			[]string{`var N int`, `var S string`, `scan N`, `if N > 0`, `	scan S`, `end`, `eol`},
			lines(`let S = "";`, `let N = Number(tokens[token++]);`, `if (N > 0) {`, `	S = tokens[token++];`, `}`),
		},
		{
			"for scan",
			[]string{`var N int`, `var M int64`, `for scan N, M`, `	eol`, `end`},
			lines(`let N = 0;`, `let M = 0n;`, `while (token < tokens.length) {`, `	N = Number(tokens[token++]);`, `	M = BigInt(tokens[token++]);`, `}`),
		},
		{
			"part of an array",
			[]string{`var A [5]int`, `for i := 1 ... 3`, `	scan A[i]`, `end`, `eol`},
			lines(`let A = new Array(5).fill(0);`, `for (let i = 1; i < 3; i++) {`, `	A[i] = Number(tokens[token++]);`, `}`),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := parse(t, tt.spec...)
			for _, rt := range []struct {
				name     string
				generate func(*ast.Source) ([]byte, error)
				preamble string
			}{
				{"Node", Node, nodeTokens},
				{"D8", D8, d8Tokens},
			} {
				got, err := rt.generate(source)
				if err != nil {
					t.Fatal(err)
				}
				if want := rt.preamble + tt.want; string(got) != want {
					t.Errorf("%s got:\n%s\nwant:\n%s", rt.name, got, want)
				}
			}
		})
	}
}

func TestExpressions(t *testing.T) {
	// An int64 is a BigInt, which doesn't mix with a Number in an
	// operation and can't be an index or a length.
	const head = "var N int\nvar M int64\nvar D float64\nvar S string\nvar B bool\nvar A [3]int\nN = 1\n"
	tests := []struct {
		stmt string
		want string
	}{
		{`M = 5`, `M = 5n;`},
		{`M = N`, `M = BigInt(N);`},
		{`N = M`, `N = Number(M);`},
		{`M = M * 2 + N`, `M = M * 2n + BigInt(N);`},
		{`D = M / 2.0`, `D = Number(M) / 2.0;`},
		{`M = (M + 7) / 2`, `M = (M + 7n) / 2n;`},
		{`N = (N + 7) / 2`, `N = Math.trunc((N + 7) / 2);`},
		{`D = N / 2.0`, `D = N / 2.0;`},
		{`N = N ** 2`, `N = Math.pow(N, 2);`},
		{`M = M ** 2`, `M = (M ** 2n);`},
		{`B = M == 3 && N != 4 || S == "x"`, `B = M === 3n && N !== 4 || S === "x";`},
		{`N = A[M - 1]`, `N = A[Number(M - 1n)];`},
		{`N = len(S) + len(A)`, `N = S.length + A.length;`},
		{`M = toInt64(S) + 1`, `M = BigInt(S) + 1n;`},
		{`N = math.max(N, 2) + math.abs(N)`, `N = Math.max(N, 2) + Math.abs(N);`},
		{`M = math.min(M, N)`, `M = (M < BigInt(N) ? M : BigInt(N));`},
		{`M = math.abs(M)`, `M = (M < 0n ? -M : M);`},
	}
	for _, tt := range tests {
		got, err := D8(parse(t, head+tt.stmt))
		if err != nil {
			t.Errorf("%s: %v", tt.stmt, err)
			continue
		}
		l := strings.Split(strings.TrimSpace(string(got)), "\n")
		if last := l[len(l)-1]; last != tt.want {
			t.Errorf("%s: got %s, want %s", tt.stmt, last, tt.want)
		}
	}
}

func TestDeclarations(t *testing.T) {
	got, err := D8(parse(t, `var M int64`, `scan M`, `eol`, `var A [M]int`, `var G [2][M]string`, `var in, line string`, `in = "x"`, `for i := 0 ... M`, `	line = in`, `end`))
	if err != nil {
		t.Fatal(err)
	}
	want := lines(
		`let M = BigInt(readline());`,
		`let A = new Array(Number(M)).fill(0);`,
		`let G = Array.from({ length: 2 }, () => new Array(Number(M)).fill(""));`,
		`let in_ = "", line_ = "";`,
		`in_ = "x";`,
		`for (let i = 0; i < Number(M); i++) {`,
		`	line_ = in_;`,
		`}`,
	)
	if string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestUnsupported(t *testing.T) {
	tests := []struct {
		name string
		spec []string
		want string
	}{
		{"scanln among tokens", []string{`var N int`, `var S string`, `scan N`, `scanln S`}, "unsupported: scanln among reads that don't fall into lines"},
		{"for scanln among tokens", []string{`var N int`, `var S string`, `scan N`, `for scanln S`, `	eol`, `end`}, "unsupported: scanln among reads that don't fall into lines"},
		{"toInt64 with a base", []string{`var S string`, `scan S`, `eol`, `var M int64`, `M = toInt64(S, 16)`}, "unsupported function: toInt64 with a base"},
		{"function in a condition", []string{`var S string`, `scan S`, `eol`, `if regexp.match(S, "a")`, `	scan S`, `	eol`, `end`}, "unsupported function: regexp.match"},
	}
	for _, tt := range tests {
		for _, generate := range []func(*ast.Source) ([]byte, error){Node, D8} {
			code, err := generate(parse(t, tt.spec...))
			if code != nil || !errors.Is(err, errs.ErrUnsupported) || err.Error() != tt.want {
				t.Errorf("%s: got %q, %v, want %q wrapping errs.ErrUnsupported", tt.name, code, err, tt.want)
			}
		}
	}
}

func TestSpecError(t *testing.T) {
	code, err := Node(parse(t, `var N int`, `scan Q`))
	if code != nil || err == nil || errors.Is(err, errs.ErrUnsupported) {
		t.Errorf("got %q, %v, want the error of the spec", code, err)
	}
}
