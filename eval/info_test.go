package eval

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/types"
)

// infoVars declares the variables that the Info tests use.
const infoVars = "var N int\nvar M int64\nvar F float32\nvar D float64\nvar S string\nvar B bool\nvar A [3]int\nvar G [2][3]string\n"

// analyze parses and analyzes infoVars followed by the given lines, and
// returns the statements after the declarations.
func analyze(t *testing.T, l ...string) ([]*ast.Statement, *types.Info) {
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
		want   types.Type
	}{
		{"D", `1 + 2`, types.Type{Kind: types.UntypedInt}},
		{"D", `1 + 2.5`, types.Type{Kind: types.UntypedFloat}},
		{"D", `N`, types.Type{Kind: types.Int}},
		{"D", `N + 1`, types.Type{Kind: types.Int}},
		{"D", `N + M`, types.Type{Kind: types.Int64}},
		{"D", `M * F`, types.Type{Kind: types.Float32}},
		{"D", `N * 0.5`, types.Type{Kind: types.Float64}},
		{"D", `(N + M) / D`, types.Type{Kind: types.Float64}},
		{"D", `-M`, types.Type{Kind: types.Int64}},
		{"D", `N ** 2`, types.Type{Kind: types.Int}},
		{"D", `F ** 2`, types.Type{Kind: types.Float64}},
		{"D", `A[N]`, types.Type{Kind: types.Int}},
		{"D", `len(G[0])`, types.Type{Kind: types.Int}},
		{"D", `toInt64(S)`, types.Type{Kind: types.Int64}},
		{"S", `"x"`, types.Type{Kind: types.String}},
		{"S", `G[1][N]`, types.Type{Kind: types.String}},
		{"B", `N < M`, types.Type{Kind: types.Bool}},
		{"B", `B && N == 1 || S == "x"`, types.Type{Kind: types.Bool}},
		{"B", `true`, types.Type{Kind: types.Bool}},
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
		want types.Type
	}{
		{arg(sum.Left), types.Type{Kind: types.String, Dims: 2}},
		{arg(sum.Right[0].Addition), types.Type{Kind: types.String, Dims: 1}},
		{arg(sum.Right[1].Addition), types.Type{Kind: types.Int, Dims: 1}},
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
		want := []types.Type{{Kind: types.Int64}, {Kind: types.Float32}, {Kind: types.Float32}}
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
			if info.Types[op] != (types.Type{Kind: types.Int64}) || info.Operands[op] != (types.Type{Kind: types.Int64}) {
				t.Errorf("operator %d: type = %v, operands = %v, want int64 for both", i, info.Types[op], info.Operands[op])
			}
		}
	})

	comparisons := []struct {
		expr     string
		operands types.Type
	}{
		{`N < M`, types.Type{Kind: types.Int64}},
		{`M >= F`, types.Type{Kind: types.Float32}},
		{`N == 2.5`, types.Type{Kind: types.Float64}},
		{`N != 2`, types.Type{Kind: types.Int}},
		{`1 < 2`, types.Type{Kind: types.UntypedInt}},
		{`S == "x"`, types.Type{Kind: types.String}},
		{`B == true`, types.Type{Kind: types.Bool}},
	}
	for _, tt := range comparisons {
		stmts, info := analyze(t, "B = "+tt.expr)
		op := stmts[0].AssignStmt.Value.Left.Left.Right[0]
		if info.Types[op] != (types.Type{Kind: types.Bool}) || info.Operands[op] != tt.operands {
			t.Errorf("%s: type = %v, operands = %v, want bool and %v", tt.expr, info.Types[op], info.Operands[op], tt.operands)
		}
	}

	t.Run("logical", func(t *testing.T) {
		stmts, info := analyze(t, `B = B || N == 1 && B`)
		or := stmts[0].AssignStmt.Value.Right[0]
		and := or.LogicalOr.Right[0]
		for _, op := range []ast.Node{or, and} {
			if info.Types[op] != (types.Type{Kind: types.Bool}) || info.Operands[op] != (types.Type{Kind: types.Bool}) {
				t.Errorf("%T: type = %v, operands = %v, want bool for both", op, info.Types[op], info.Operands[op])
			}
		}
	})

	powers := []struct {
		expr string
		want types.Type
	}{
		{`N ** 2`, types.Type{Kind: types.Int}},
		{`N ** M`, types.Type{Kind: types.Int64}},
		{`2 ** 10`, types.Type{Kind: types.UntypedInt}},
		{`F ** 2`, types.Type{Kind: types.Float64}},
		{`N ** 0.5`, types.Type{Kind: types.Float64}},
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
		want types.Type
	}{
		{&stmts[0].ScanStmt.RefList[0], types.Type{Kind: types.Int}},
		{&stmts[0].ScanStmt.RefList[1], types.Type{Kind: types.Int}},
		{&stmts[0].ScanStmt.RefList[2], types.Type{Kind: types.String}},
		{&stmts[0].ScanStmt.RefList[3], types.Type{Kind: types.Float32}},
		{&stmts[1].ScanlnStmt.RefList[0], types.Type{Kind: types.String}},
		{&stmts[1].ScanlnStmt.RefList[1], types.Type{Kind: types.String}},
		{&stmts[2].AssignStmt.Ref, types.Type{Kind: types.Int}},
		{&stmts[3].ForStmt.Block.Statements[2].ForStmt.Scan.RefList[0], types.Type{Kind: types.Float64}},
	}
	for i, tt := range refs {
		got, ok := info.Types[tt.ref]
		if !ok || got != tt.want {
			t.Errorf("reference %d (%s): type = %v (recorded %t), want %v", i, tt.ref.Ident, got, ok, tt.want)
		}
	}

	loop := stmts[3].ForStmt
	if got := info.Types[loop.Range]; got != (types.Type{Kind: types.Int}) {
		t.Errorf("loop index: type = %v, want int", got)
	}
	if got := info.Types[loop.Block.Statements[0].VarDecl]; got != (types.Type{Kind: types.Float64, Dims: 2}) {
		t.Errorf("var x, y: type = %v, want [][]float64", got)
	}
	if got := info.Types[loop.Block.Statements[1].VarDecl]; got != (types.Type{Kind: types.Bool}) {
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
		t    types.Type
		want string
	}{
		{types.Type{Kind: types.Int}, "int"},
		{types.Type{Kind: types.Float32, Dims: 1}, "[]float32"},
		{types.Type{Kind: types.String, Dims: 3}, "[][][]string"},
		{types.Type{Kind: types.UntypedFloat}, "untyped float"},
		{types.Type{}, "invalid"},
		{types.Type{Kind: types.Kind(200)}, "invalid"},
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
				if got, ok := info.Types[n]; !ok || got.Kind == types.Invalid {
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
