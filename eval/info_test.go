package eval

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"git.furqansoftware.net/toph/scanlib/ast"
)

// infoVars declares the variables that the Info tests use.
const infoVars = "var N int\nvar M int64\nvar F float32\nvar D float64\nvar S string\nvar B bool\nvar A [3]int\nvar G [2][3]string\n"

// analyze parses and analyzes infoVars followed by the given lines, and
// returns the statements after the declarations.
func analyze(t *testing.T, l ...string) ([]*ast.Statement, *Info) {
	t.Helper()
	source, err := ast.ParseString("test", infoVars+lines(l...))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	info, err := Analyze(source)
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	return source.Block.Statements[8:], info
}

func TestAnalyzeExprTypes(t *testing.T) {
	tests := []struct {
		target string
		expr   string
		want   Type
	}{
		{"D", `1 + 2`, Type{Kind: UntypedInt}},
		{"D", `1 + 2.5`, Type{Kind: UntypedFloat}},
		{"D", `N`, Type{Kind: Int}},
		{"D", `N + 1`, Type{Kind: Int}},
		{"D", `N + M`, Type{Kind: Int64}},
		{"D", `M * F`, Type{Kind: Float32}},
		{"D", `N * 0.5`, Type{Kind: Float64}},
		{"D", `(N + M) / D`, Type{Kind: Float64}},
		{"D", `-M`, Type{Kind: Int64}},
		{"D", `N ** 2`, Type{Kind: Int}},
		{"D", `F ** 2`, Type{Kind: Float64}},
		{"D", `A[N]`, Type{Kind: Int}},
		{"D", `len(G[0])`, Type{Kind: Int}},
		{"D", `toInt64(S)`, Type{Kind: Int64}},
		{"S", `"x"`, Type{Kind: String}},
		{"S", `G[1][N]`, Type{Kind: String}},
		{"B", `N < M`, Type{Kind: Bool}},
		{"B", `B && N == 1 || S == "x"`, Type{Kind: Bool}},
		{"B", `true`, Type{Kind: Bool}},
	}
	for _, tt := range tests {
		stmts, info := analyze(t, tt.target+" = "+tt.expr)
		got, ok := info.Types[&stmts[0].AssignStmt.Value]
		if !ok || got != tt.want {
			t.Errorf("%s: type = %v (recorded %t), want %v", tt.expr, got, ok, tt.want)
		}
	}
}

func TestAnalyzeArrayArgumentTypes(t *testing.T) {
	stmts, info := analyze(t, `N = len(G) + len(G[1]) + len(A)`)
	sum := stmts[0].AssignStmt.Value.Left.Left.Left

	arg := func(a *ast.Addition) *ast.Expr {
		return &a.Left.Unary.Value.CallExpr.Args[0]
	}
	tests := []struct {
		expr *ast.Expr
		want Type
	}{
		{arg(sum.Left), Type{Kind: String, Dims: 2}},
		{arg(sum.Right[0].Addition), Type{Kind: String, Dims: 1}},
		{arg(sum.Right[1].Addition), Type{Kind: Int, Dims: 1}},
	}
	for i, tt := range tests {
		if got := info.Types[tt.expr]; got != tt.want {
			t.Errorf("argument %d: type = %v, want %v", i, got, tt.want)
		}
	}
}

func TestAnalyzeOperators(t *testing.T) {
	t.Run("each operator in a chain has the type so far", func(t *testing.T) {
		stmts, info := analyze(t, `D = N + M + F - 1`)
		ops := stmts[0].AssignStmt.Value.Left.Left.Left.Right
		want := []Type{{Kind: Int64}, {Kind: Float32}, {Kind: Float32}}
		for i, op := range ops {
			if info.Types[op] != want[i] || info.Operands[op] != want[i] {
				t.Errorf("operator %d: type = %v, operands = %v, want %v for both", i, info.Types[op], info.Operands[op], want[i])
			}
		}
	})

	t.Run("multiplication", func(t *testing.T) {
		stmts, info := analyze(t, `D = N * M / 2`)
		ops := stmts[0].AssignStmt.Value.Left.Left.Left.Left.Right
		for i, op := range ops {
			if info.Types[op] != (Type{Kind: Int64}) || info.Operands[op] != (Type{Kind: Int64}) {
				t.Errorf("operator %d: type = %v, operands = %v, want int64 for both", i, info.Types[op], info.Operands[op])
			}
		}
	})

	comparisons := []struct {
		expr     string
		operands Type
	}{
		{`N < M`, Type{Kind: Int64}},
		{`M >= F`, Type{Kind: Float32}},
		{`N == 2.5`, Type{Kind: Float64}},
		{`N != 2`, Type{Kind: Int}},
		{`1 < 2`, Type{Kind: UntypedInt}},
		{`S == "x"`, Type{Kind: String}},
		{`B == true`, Type{Kind: Bool}},
	}
	for _, tt := range comparisons {
		stmts, info := analyze(t, "B = "+tt.expr)
		op := stmts[0].AssignStmt.Value.Left.Left.Right[0]
		if info.Types[op] != (Type{Kind: Bool}) || info.Operands[op] != tt.operands {
			t.Errorf("%s: type = %v, operands = %v, want bool and %v", tt.expr, info.Types[op], info.Operands[op], tt.operands)
		}
	}

	t.Run("logical", func(t *testing.T) {
		stmts, info := analyze(t, `B = B || N == 1 && B`)
		or := stmts[0].AssignStmt.Value.Right[0]
		and := or.LogicalOr.Right[0]
		for _, op := range []ast.Node{or, and} {
			if info.Types[op] != (Type{Kind: Bool}) || info.Operands[op] != (Type{Kind: Bool}) {
				t.Errorf("%T: type = %v, operands = %v, want bool for both", op, info.Types[op], info.Operands[op])
			}
		}
	})

	powers := []struct {
		expr string
		want Type
	}{
		{`N ** 2`, Type{Kind: Int}},
		{`N ** M`, Type{Kind: Int64}},
		{`2 ** 10`, Type{Kind: UntypedInt}},
		{`F ** 2`, Type{Kind: Float64}},
		{`N ** 0.5`, Type{Kind: Float64}},
	}
	for _, tt := range powers {
		stmts, info := analyze(t, "D = "+tt.expr)
		pow := stmts[0].AssignStmt.Value.Left.Left.Left.Left.Left
		if info.Types[pow] != tt.want || info.Operands[pow] != tt.want {
			t.Errorf("%s: type = %v, operands = %v, want %v for both", tt.expr, info.Types[pow], info.Operands[pow], tt.want)
		}
	}

	t.Run("no operands for a factor without an exponent", func(t *testing.T) {
		stmts, info := analyze(t, `D = N`)
		factor := stmts[0].AssignStmt.Value.Left.Left.Left.Left.Left
		if _, ok := info.Operands[factor]; ok {
			t.Errorf("operands = %v, want none", info.Operands[factor])
		}
	})
}

func TestAnalyzeStatements(t *testing.T) {
	stmts, info := analyze(t,
		`scan N, A[0], G[1][2], F`,
		`scanln S, G[0][N]`,
		`A[1] = 2`,
		`for i := 0 ... M`,
		`	var x, y [N][2]float64`,
		`	var z bool`,
		`	for scan D`,
		`		eol`,
		`	end`,
		`end`,
	)

	refs := []struct {
		ref  *ast.Reference
		want Type
	}{
		{&stmts[0].ScanStmt.RefList[0], Type{Kind: Int}},
		{&stmts[0].ScanStmt.RefList[1], Type{Kind: Int}},
		{&stmts[0].ScanStmt.RefList[2], Type{Kind: String}},
		{&stmts[0].ScanStmt.RefList[3], Type{Kind: Float32}},
		{&stmts[1].ScanlnStmt.RefList[0], Type{Kind: String}},
		{&stmts[1].ScanlnStmt.RefList[1], Type{Kind: String}},
		{&stmts[2].AssignStmt.Ref, Type{Kind: Int}},
		{&stmts[3].ForStmt.Block.Statements[2].ForStmt.Scan.RefList[0], Type{Kind: Float64}},
	}
	for i, tt := range refs {
		got, ok := info.Types[tt.ref]
		if !ok || got != tt.want {
			t.Errorf("reference %d (%s): type = %v (recorded %t), want %v", i, tt.ref.Ident, got, ok, tt.want)
		}
	}

	loop := stmts[3].ForStmt
	if got := info.Types[loop.Range]; got != (Type{Kind: Int}) {
		t.Errorf("loop index: type = %v, want int", got)
	}
	if got := info.Types[loop.Block.Statements[0].VarDecl]; got != (Type{Kind: Float64, Dims: 2}) {
		t.Errorf("var x, y: type = %v, want [][]float64", got)
	}
	if got := info.Types[loop.Block.Statements[1].VarDecl]; got != (Type{Kind: Bool}) {
		t.Errorf("var z: type = %v, want bool", got)
	}
}

func TestAnalyzeError(t *testing.T) {
	source, err := ast.ParseString("test", lines(`var N int`, `check N == "x"`))
	if err != nil {
		t.Fatal(err)
	}
	info, err := Analyze(source)
	if info != nil || err == nil || err.Error() != "2:9: invalid operation" {
		t.Errorf("Analyze = %v, %v, want nil and an invalid operation at 2:9", info, err)
	}
}

func TestTypeString(t *testing.T) {
	tests := []struct {
		t    Type
		want string
	}{
		{Type{Kind: Int}, "int"},
		{Type{Kind: Float32, Dims: 1}, "[]float32"},
		{Type{Kind: String, Dims: 3}, "[][][]string"},
		{Type{Kind: UntypedFloat}, "untyped float"},
		{Type{}, "invalid"},
		{Type{Kind: Kind(200)}, "invalid"},
	}
	for _, tt := range tests {
		if got := tt.t.String(); got != tt.want {
			t.Errorf("%#v: String() = %q, want %q", tt.t, got, tt.want)
		}
	}
}

// eachNode calls fn with every AST node reachable from v.
func eachNode(v reflect.Value, fn func(ast.Node)) {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			eachNode(v.Elem(), fn)
		}
	case reflect.Slice:
		for i := range v.Len() {
			eachNode(v.Index(i), fn)
		}
	case reflect.Struct:
		if v.CanAddr() {
			if n, ok := v.Addr().Interface().(ast.Node); ok {
				fn(n)
			}
		}
		for i := range v.NumField() {
			eachNode(v.Field(i), fn)
		}
	}
}

// TestAnalyzeCoversTestdata checks that Analyze records a type for every
// expression, operator, reference, declaration and loop index of the specs in
// testdata that type-check.
func TestAnalyzeCoversTestdata(t *testing.T) {
	paths, err := filepath.Glob("../testdata/*/scanspec")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("no specs in testdata")
	}
	analyzed := 0
	for _, path := range paths {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		source, err := ast.ParseString(path, string(src))
		if err != nil {
			t.Fatal(err)
		}
		info, err := Analyze(source)
		if err != nil {
			continue
		}
		analyzed++

		eachNode(reflect.ValueOf(source), func(n ast.Node) {
			typed, operator := false, false
			switch n := n.(type) {
			case *ast.Expr, *ast.LogicalOr, *ast.LogicalAnd, *ast.Relative, *ast.Addition, *ast.Unary, *ast.Primary,
				*ast.Reference, *ast.VarDecl, *ast.RangeClause:
				typed = true
			case *ast.OpLogicalOr, *ast.OpLogicalAnd, *ast.OpRelative, *ast.OpAddition, *ast.OpMultiplication:
				typed, operator = true, true
			case *ast.Multiplication:
				typed, operator = true, n.Exponent != nil
			}
			if typed {
				if got, ok := info.Types[n]; !ok || got.Kind == Invalid {
					t.Errorf("%s: %T has type %v (recorded %t)", path, n, got, ok)
				}
			}
			if _, ok := info.Operands[n]; ok != operator {
				t.Errorf("%s: %T has operands recorded: %t, want %t", path, n, ok, operator)
			}
		})
	}
	if analyzed < 50 {
		t.Errorf("analyzed %d specs, want at least 50", analyzed)
	}
}
