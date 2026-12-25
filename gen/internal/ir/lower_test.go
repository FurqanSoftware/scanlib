package ir

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/check"
	"git.furqansoftware.net/toph/scanlib/types"
)

// dumpExpr writes x in a form that shows the shape of the tree: every binary
// operation is parenthesized and followed by the type it works in, and a
// conversion is written as a call of its type.
func dumpExpr(x Expr) string {
	switch x := x.(type) {
	case *IntLit:
		return fmt.Sprint(x.Value)
	case *FloatLit:
		return fmt.Sprint(x.Value)
	case *StringLit:
		return fmt.Sprintf("%q", x.Value)
	case *BoolLit:
		return fmt.Sprint(x.Value)
	case *Var:
		s := x.Name
		for _, i := range x.Indices {
			s += "[" + dumpExpr(i) + "]"
		}
		return s
	case *Unary:
		return "(" + x.Op + dumpExpr(x.X) + ")"
	case *Binary:
		return "(" + dumpExpr(x.L) + " " + x.Op + " " + dumpExpr(x.R) + ")<" + x.Operands.String() + ">"
	case *Convert:
		return x.Typ.String() + "(" + dumpExpr(x.X) + ")"
	case *Call:
		args := make([]string, len(x.Args))
		for i, a := range x.Args {
			args[i] = dumpExpr(a)
		}
		return x.Func + "(" + strings.Join(args, ", ") + ")"
	}
	panic(fmt.Sprintf("unknown expression %T", x))
}

func dumpTargets(targets []Target) string {
	s := make([]string, len(targets))
	for i, t := range targets {
		s[i] = t.Name
		for _, x := range t.Indices {
			s[i] += "[" + dumpExpr(x) + "]"
		}
		s[i] += ":" + t.Type.String()
	}
	return strings.Join(s, ", ")
}

func dumpStmts(b *strings.Builder, indent string, stmts []Stmt) {
	for _, s := range stmts {
		b.WriteString(indent)
		switch s := s.(type) {
		case *Decl:
			fmt.Fprintf(b, "decl %s %s", strings.Join(s.Names, ", "), s.Type)
			for _, x := range s.Lengths {
				b.WriteString(" [" + dumpExpr(x) + "]")
			}
			b.WriteString("\n")
		case *Scan:
			b.WriteString("scan " + dumpTargets(s.Targets) + "\n")
		case *Scanln:
			b.WriteString("scanln " + dumpTargets(s.Targets) + "\n")
		case *EOL:
			b.WriteString("eol\n")
		case *Assign:
			b.WriteString(dumpTargets([]Target{s.Target}) + " = " + dumpExpr(s.Value) + "\n")
		case *If:
			for i, br := range s.Branches {
				switch {
				case br.Cond == nil:
					b.WriteString("else\n")
				case i == 0:
					b.WriteString("if " + dumpExpr(br.Cond) + "\n")
				default:
					b.WriteString("elif " + dumpExpr(br.Cond) + "\n")
				}
				dumpStmts(b, indent+"\t", br.Body)
				b.WriteString(indent)
			}
			b.WriteString("end\n")
		case *ForRange:
			b.WriteString("for " + s.Index + " " + dumpExpr(s.Low) + " ... " + dumpExpr(s.High) + "\n")
			dumpStmts(b, indent+"\t", s.Body)
			b.WriteString(indent + "end\n")
		case *ForScan:
			b.WriteString("for scan " + dumpTargets(s.Targets) + "\n")
			dumpStmts(b, indent+"\t", s.Body)
			b.WriteString(indent + "end\n")
		case *ForScanln:
			b.WriteString("for scanln " + dumpTargets(s.Targets) + "\n")
			dumpStmts(b, indent+"\t", s.Body)
			b.WriteString(indent + "end\n")
		default:
			panic(fmt.Sprintf("unknown statement %T", s))
		}
	}
}

func lower(t *testing.T, spec string) *Program {
	t.Helper()
	source, err := ast.ParseString("test", spec)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	p, err := Lower(source)
	if err != nil {
		t.Fatalf("lower: %v", err)
	}
	return p
}

func lines(l ...string) string {
	return strings.Join(l, "\n") + "\n"
}

const vars = "var N int\nvar M int64\nvar F float32\nvar D float64\nvar S string\nvar B bool\nvar A [3]int\nvar G [2][3]string\n"

func TestLowerExpr(t *testing.T) {
	tests := []struct {
		target string
		expr   string
		want   string
	}{
		// Lists apply from left to right.
		{"N", `N - 1 - 2`, `((N - 1)<int> - 2)<int>`},
		{"N", `N / 2 * 3`, `((N / 2)<int> * 3)<int>`},
		{"N", `N - 2 * 3`, `(N - (2 * 3)<untyped int>)<int>`},
		{"N", `(N - 2) * 3`, `((N - 2)<int> * 3)<int>`},
		{"N", `N - (1 - 2)`, `(N - (1 - 2)<untyped int>)<int>`},
		{"B", `B || B && B`, `(B || (B && B)<bool>)<bool>`},
		{"B", `(B || B) && B`, `((B || B)<bool> && B)<bool>`},
		{"B", `N < 1 || N > 5 && B`, `((N < 1)<int> || ((N > 5)<int> && B)<bool>)<bool>`},

		// Typed operands of different types are converted to the type of
		// the operation; untyped constants are not.
		{"D", `N + M`, `float64((int64(N) + M)<int64>)`},
		{"D", `M * F`, `float64((float32(M) * F)<float32>)`},
		{"D", `N * 0.5`, `(float64(N) * 0.5)<float64>`},
		{"D", `F + 1`, `float64((F + 1)<float32>)`},
		{"D", `N + M + F`, `float64((float32((int64(N) + M)<int64>) + F)<float32>)`},
		{"D", `1 / 2`, `(1 / 2)<untyped int>`},
		{"D", `1 / 2.0`, `(1 / 2)<untyped float>`},
		{"B", `N < M`, `(int64(N) < M)<int64>`},
		{"B", `N == 2.5`, `(float64(N) == 2.5)<float64>`},
		{"B", `S == "x"`, `(S == "x")<string>`},
		{"B", `B == true`, `(B == true)<bool>`},
		{"B", `false != B`, `(false != B)<bool>`},

		// Power is integer on integers and float64 otherwise.
		{"N", `N ** 2`, `(N ** 2)<int>`},
		{"M", `N ** M`, `(int64(N) ** M)<int64>`},
		{"D", `F ** 2`, `(float64(F) ** 2)<float64>`},
		{"D", `N ** 0.5`, `(float64(N) ** 0.5)<float64>`},
		{"N", `2 * N ** 2`, `(2 * (N ** 2)<int>)<int>`},

		// A power of integer literals is lowered to its value, unless it
		// doesn't fit in an int64.
		{"M", `10 ** 9`, `1000000000`},
		{"M", `2 ** 62 + M`, `(4611686018427387904 + M)<int64>`},
		{"N", `N * (2 ** 3) ** 2`, `(N * 64)<int>`},
		{"M", `(2 ** 62) ** 2`, `(4611686018427387904 ** 2)<untyped int>`},
		{"N", `0 ** 5 + 1 ** 100 + 7 ** 0`, `((0 + 1)<untyped int> + 1)<untyped int>`},
		{"D", `2.0 ** 3`, `(2 ** 3)<untyped float>`},
		{"D", `2 ** N`, `float64((2 ** N)<int>)`},
		{"N", `-N ** 2`, `((-N) ** 2)<int>`},

		{"N", `-N`, `(-N)`},
		{"N", `-(N + 1)`, `(-(N + 1)<int>)`},
		{"N", `A[N - 1]`, `A[(N - 1)<int>]`},
		{"N", `A[M]`, `A[M]`},
		{"S", `G[1][N]`, `G[1][N]`},
		{"N", `len(G[1]) + len(S)`, `(len(G[1]) + len(S))<int>`},
		{"M", `math.max(N, M)`, `math.max(N, M)`},
		{"M", `toInt64(S, 16)`, `toInt64(S, 16)`},

		// A deprecated function name becomes the name it stands for.
		{"N", `sum(A)`, `math.sum(A)`},
		{"N", `pow(N, 2)`, `math.pow(N, 2)`},
		{"B", `re(S, "a")`, `regexp.match(S, "a")`},

		// An assignment converts its value to the type of the target.
		{"M", `N`, `int64(N)`},
		{"N", `M`, `int(M)`},
		{"D", `N`, `float64(N)`},
		{"F", `D`, `float32(D)`},
		{"D", `1`, `1`},
		{"N", `N`, `N`},
		{"S", `S`, `S`},
	}
	for _, tt := range tests {
		p := lower(t, vars+tt.target+" = "+tt.expr+"\n")
		got := dumpExpr(p.Body[len(p.Body)-1].(*Assign).Value)
		if got != tt.want {
			t.Errorf("%s = %s\n got: %s\nwant: %s", tt.target, tt.expr, got, tt.want)
		}
	}
}

func TestLowerExprTypes(t *testing.T) {
	tests := []struct {
		target string
		expr   string
		want   types.Type
	}{
		{"B", `N < M`, types.Type{Kind: types.Bool}},
		{"D", `1 + 2`, types.Type{Kind: types.UntypedInt}},
		{"D", `1.5`, types.Type{Kind: types.UntypedFloat}},
		{"D", `N + M`, types.Type{Kind: types.Float64}},
		{"M", `N + M`, types.Type{Kind: types.Int64}},
		{"N", `-N`, types.Type{Kind: types.Int}},
		{"N", `len(G[1])`, types.Type{Kind: types.Int}},
		{"S", `G[1][0]`, types.Type{Kind: types.String}},
		{"B", `true`, types.Type{Kind: types.Bool}},
	}
	for _, tt := range tests {
		p := lower(t, vars+tt.target+" = "+tt.expr+"\n")
		got := p.Body[len(p.Body)-1].(*Assign).Value.Type()
		if got != tt.want {
			t.Errorf("%s = %s: type = %v, want %v", tt.target, tt.expr, got, tt.want)
		}
	}

	// An argument can be an array, or a row of one.
	p := lower(t, vars+"N = len(G) + len(G[1])\n")
	sum := p.Body[len(p.Body)-1].(*Assign).Value.(*Binary)
	whole := sum.L.(*Call).Args[0].Type()
	row := sum.R.(*Call).Args[0].Type()
	if whole != (types.Type{Kind: types.String, Dims: 2}) || row != (types.Type{Kind: types.String, Dims: 1}) {
		t.Errorf("argument types = %v and %v, want [][]string and []string", whole, row)
	}
}

func TestLowerStatements(t *testing.T) {
	spec := lines(
		`var T int`,
		`scan T`,
		`check T >= 1, T <= 10`,
		`eol`,
		`var M int64`,
		`var name string`,
		`for t := 0 ... T`,
		`	var N, K int`,
		`	scan N, K, M`,
		`	check N > 0`,
		`	eol`,
		`	var A [N]int64`,
		`	var G [N][K + 1]string`,
		`	for i := 1 ... M`,
		`		scan A[i - 1], G[i][0]`,
		`	end`,
		`	eol`,
		`	scanln name, G[0][K]`,
		`	if N == 1`,
		`		K = 0`,
		`	else if N > M`,
		`		M = N`,
		`		check K > 0`,
		`	else`,
		`		eol`,
		`	end`,
		`end`,
		`for scan T, M`,
		`	eol`,
		`end`,
		`for scanln name`,
		`	check len(name) > 0`,
		`	T = T + 1`,
		`end`,
		`eof`,
	)
	want := lines(
		`decl T int`,
		`scan T:int`,
		`eol`,
		`decl M int64`,
		`decl name string`,
		`for t 0 ... T`,
		`	decl N, K int`,
		`	scan N:int, K:int, M:int64`,
		`	eol`,
		`	decl A []int64 [N]`,
		`	decl G [][]string [N] [(K + 1)<int>]`,
		`	for i 1 ... int(M)`,
		`		scan A[(i - 1)<int>]:int64, G[i][0]:string`,
		`	end`,
		`	eol`,
		`	scanln name:string, G[0][K]:string`,
		`	if (N == 1)<int>`,
		`		K:int = 0`,
		`	elif (int64(N) > M)<int64>`,
		`		M:int64 = int64(N)`,
		`	else`,
		`		eol`,
		`	end`,
		`end`,
		`for scan T:int, M:int64`,
		`	eol`,
		`end`,
		`for scanln name:string`,
		`	T:int = (T + 1)<int>`,
		`end`,
	)

	var b strings.Builder
	dumpStmts(&b, "", lower(t, spec).Body)
	if got := b.String(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestLowerPrune(t *testing.T) {
	const head = "var N int\nvar S string\nscan N\n"
	tests := []struct {
		name string
		spec string
		want string
	}{
		{
			"if with only checks",
			lines(`if N > 0`, `	check N < 5`, `end`),
			``,
		},
		{
			"if with only a declaration",
			lines(`if N > 0`, `	var M int`, `	check M == 0`, `end`),
			``,
		},
		{
			"branches at the end",
			lines(`if N > 0`, `	scan S`, `else if N < 0`, `	check N < 5`, `else`, `	check N < 5`, `end`),
			lines(`if (N > 0)<int>`, `	scan S:string`, `end`),
		},
		{
			"branch before one that reads",
			lines(`if N > 0`, `	check N < 5`, `else`, `	scan S`, `end`),
			lines(`if (N > 0)<int>`, `else`, `	scan S:string`, `end`),
		},
		{
			"counting loop",
			lines(`for i := 0 ... N`, `	check i < 5`, `end`),
			``,
		},
		{
			"nested",
			lines(`for i := 0 ... N`, `	if i > 0`, `		check i < 5`, `	end`, `end`),
			``,
		},
		{
			"scanning loops",
			lines(`for scan S`, `	check len(S) < 5`, `end`, `for scanln S`, `	check len(S) < 5`, `end`),
			lines(`for scan S:string`, `end`, `for scanln S:string`, `end`),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := lower(t, head+tt.spec)
			var b strings.Builder
			dumpStmts(&b, "", p.Body[3:])
			if got := b.String(); got != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

func TestLowerError(t *testing.T) {
	source, err := ast.ParseString("test", lines(`var N int`, `scan N`, `check Q > 0`))
	if err != nil {
		t.Fatal(err)
	}
	p, err := Lower(source)
	if p != nil || err == nil || err.Error() != "3:7: undefined: Q" {
		t.Errorf("Lower = %v, %v, want nil and undefined: Q at 3:7", p, err)
	}
}

// TestLowerTestdata lowers every spec in testdata. A spec that type-checks
// must lower to a program whose operations, conversions, targets and
// declarations all have a type, and any other spec must return its error.
func TestLowerTestdata(t *testing.T) {
	paths, err := filepath.Glob("../../../testdata/*/scanspec")
	if err != nil {
		t.Fatal(err)
	}
	lowered := 0
	for _, path := range paths {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		source, err := ast.ParseString(path, string(src))
		if err != nil {
			t.Fatal(err)
		}
		p, err := Lower(source)
		if cerr := check.Check(source); cerr != nil {
			if err == nil || err.Error() != cerr.Error() {
				t.Errorf("%s: err = %v, want %v", path, err, cerr)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", path, err)
			continue
		}
		lowered++

		var b strings.Builder
		dumpStmts(&b, "", p.Body)
		if strings.Contains(b.String(), "invalid") {
			t.Errorf("%s: lowered program has a missing type:\n%s", path, b.String())
		}
	}
	if lowered < 50 {
		t.Errorf("lowered %d specs, want at least 50", lowered)
	}
}
