package eval

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"git.furqansoftware.net/toph/scanlib/ast"
)

// lines joins the lines of a spec.
func lines(l ...string) string {
	return strings.Join(l, "\n") + "\n"
}

// evalProgram compiles spec and evaluates it against input.
func evalProgram(t *testing.T, ctx context.Context, spec, input string) (Values, error) {
	t.Helper()
	source, err := ast.ParseString("test", spec)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	p, err := compile(source)
	if err != nil {
		return nil, err
	}
	in, err := newInput(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	return p.evaluate(ctx, in)
}

func TestCompileSpecErrors(t *testing.T) {
	tests := []struct {
		name string
		spec string
		want string
	}{
		{"redeclared", lines(`var N int`, `var N string`), "2:1: redeclared: N"},
		{"redeclared in list", lines(`var a, a int`), "1:1: redeclared: a"},
		{"loop index redeclared in body", lines(`for i := 0 ... 3`, `	var i int`, `end`), "2:2: redeclared: i"},
		{"used before declaration", lines(`check N > 0`, `var N int`), "1:7: undefined: N"},
		{"variable used after its loop", lines(`for i := 0 ... 3`, `	var x int`, `end`, `check x == 0`), "4:7: undefined: x"},
		{"index used after its loop", lines(`for i := 0 ... 3`, `	var x int`, `end`, `check i == 3`), "4:7: undefined: i"},
		{"variable used after its branch", lines(`if true`, `	var x int`, `else`, `	x = 1`, `end`), "4:2: undefined: x"},
		{"undefined in scan", lines(`scan r`), "1:1: undefined: r"},
		{"undefined in scanln", lines(`scanln r`), "1:1: undefined: r"},
		{"undefined in for scan", lines(`for scan r`, `	eol`, `end`), "1:5: undefined: r"},
		{"undefined assignment target", lines(`r = 1`), "1:1: undefined: r"},
		{"undefined function", lines(`check nosuch(1)`), "1:7: undefined function: nosuch"},
		{"undefined loop bound", lines(`for i := 0 ... q`, `	eol`, `end`), "1:16: undefined: q"},
		{"loop index in its own bound", lines(`for i := 0 ... i`, `	eol`, `end`), "1:16: undefined: i"},

		// Errors are reported in branches that an input may never reach.
		{"mismatch in branch", lines(`var s int`, `var X string`, `scan X`, `if X == "bad"`, `	s = X`, `end`), "5:2: invalid operation"},
		{"undefined in else", lines(`var q int`, `if q == 1`, `	eol`, `else`, `	check nope`, `end`), "5:8: undefined: nope"},

		{"string to int", lines(`var N int`, `N = "a"`), "2:1: invalid operation"},
		{"float to int", lines(`var N int`, `var f float64`, `N = f`), "3:1: invalid operation"},
		{"float constant to int64", lines(`var N int64`, `N = 2.5`), "2:1: invalid operation"},
		{"int to string", lines(`var S string`, `S = 1`), "2:1: invalid operation"},
		{"int to bool", lines(`var B bool`, `B = 1`), "2:1: invalid operation"},
		{"assign to array", lines(`var A [3]int`, `A = 1`), "2:1: invalid operation"},
		{"assign to constant", lines(`true = false`), "1:1: invalid operation"},
		{"index a variable", lines(`var N int`, `N[0] = 1`), "2:3: invalid operation"},
		{"string index", lines(`var A [3]int`, `A["x"] = 1`), "2:3: non-integer index"},
		{"float index in scan", lines(`var A [3]int`, `scan A[0.5]`), "2:8: non-integer index"},

		{"non-bool check", lines(`var N int`, `check N`), "2:7: invalid operation"},
		{"non-bool second check", lines(`var N int`, `check N > 0, N + 1`), "2:14: invalid operation"},
		{"non-bool condition", lines(`var N int`, `if N`, `	eol`, `end`), "2:4: invalid operation"},
		{"non-bool else if", lines(`var N int`, `if N == 0`, `	eol`, `else if "x"`, `	eol`, `end`), "4:9: invalid operation"},
		{"float loop bound", lines(`for i := 0 ... 2.5`, `	eol`, `end`), "1:16: invalid operation"},
		{"string loop bound", lines(`for i := "a" ... 3`, `	eol`, `end`), "1:10: invalid operation"},

		{"scan array", lines(`var A [3]int`, `scan A`), "2:1: can't scan type"},
		{"scanln int", lines(`var N int`, `scanln N`), "2:1: can't scan type"},
		{"for scanln int", lines(`var N int`, `for scanln N`, `	eol`, `end`), "2:5: can't scan type"},
		{"scan constant", lines(`scan true`), "1:1: invalid operation"},

		{"too many indices in read", lines(`var G [2][3]int`, `check G[0][0][0] == 0`), "2:15: invalid operation"},
		{"too many indices in scan", lines(`var G [2][3]int`, `scan G[0][0][0]`), "2:14: invalid operation"},
		{"too many indices on a 1D array", lines(`var A [3]int`, `check A[0][0] == 0`), "2:12: invalid operation"},
		{"string second index", lines(`var G [2][3]int`, `check G[0]["x"] == 0`), "2:12: non-integer index"},
		{"float second index in assignment", lines(`var G [2][3]int`, `G[0][0.5] = 1`), "2:6: non-integer index"},
		{"scan row", lines(`var G [2][3]int`, `scan G[0]`), "2:1: can't scan type"},
		{"assign to row", lines(`var G [2][3]int`, `G[0] = 1`), "2:1: invalid operation"},
		{"compare row to element", lines(`var G [2][3]int`, `check G[0] == G[0][0]`), "2:12: invalid operation"},
		{"2D array to a 1D parameter", lines(`var G [2][3]int`, `check math.sum(G) == 0`), "2:7: invalid argument"},
		{"row of the wrong element type", lines(`var G [2][3]string`, `check math.sum(G[0]) == 0`), "2:7: invalid argument"},
		{"float inner array length", lines(`var G [2][2.5]int`), "1:11: invalid array bound"},
		{"negative inner array length", lines(`var G [2][0-1]int`), "1:11: invalid array bound"},
		{"undefined inner array length", lines(`var G [2][M]int`), "1:11: undefined: M"},
		{"float array length", lines(`var A [2.5]int`), "1:8: invalid array bound"},
		{"string array length", lines(`var S string`, `var A [S]int`), "2:8: invalid array bound"},
		{"negative array length", lines(`var A [0-1]int`), "1:8: invalid array bound"},
		{"array as its own length", lines(`var A [len(A)]int`), "1:12: undefined: A"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := evalProgram(t, context.Background(), tt.spec, "")
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestProgram(t *testing.T) {
	tests := []struct {
		name  string
		spec  string
		input string
		want  string // error, or empty if the evaluation succeeds
	}{
		{
			name:  "check passes",
			spec:  lines(`var A, B int`, `scan A, B`, `check A >= 0, A < 10, B >= 0, B < 20`, `eol`, `eof`),
			input: "3 2\n",
		},
		{
			name:  "check fails with the values of its variables",
			spec:  lines(`var A, B int`, `scan A, B`, `check A >= 0, A + B < 5`, `eol`),
			input: "3 2\n",
			want:  "3:1~1:2: check error A+B<5 (A=3, B=2)",
		},
		{
			name:  "check error shows typed values",
			spec:  lines(`var S string`, `var M int64`, `var F float32`, `scan S, M, F`, `check S == "x" && M > 0 && F > 1`),
			input: "abc 5000000000 0.5\n",
			want:  `5:1~1:15: check error S==x&&M>0&&F>1 (S="abc", M=5000000000, F=0.5)`,
		},
		{
			name:  "check error shows arrays",
			spec:  lines(`var N int`, `scan N`, `var A [N]int`, `check len(A) == 3`),
			input: "2\n",
			want:  "4:1~1:0: check error len(A)==3 (A=[]int{0, 0})",
		},
		{
			name:  "2D array elements are read back where they were scanned",
			spec:  lines(`var G [2][3]int`, `for i := 0 ... 2`, `	for j := 0 ... 3`, `		scan G[i][j]`, `	end`, `end`, `check G[0][0] == 1, G[0][2] == 3, G[1][0] == 4, G[1][2] == 6`),
			input: "1 2 3 4 5 6\n",
		},
		{
			name: "2D array elements start at zero and are assignable",
			spec: lines(`var G [2][2]string`, `check G[1][1] == ""`, `G[1][0] = "x"`, `check G[1][0] == "x", G[0][1] == "", G[0][0] == "", G[1][1] == ""`),
		},
		{
			name:  "len of a 2D array and of its rows",
			spec:  lines(`var N, M int`, `scan N, M`, `var G [N][M]float64`, `check len(G) == 2, len(G[0]) == 5, len(G[N-1]) == M`),
			input: "2 5\n",
		},
		{
			name:  "rows are passed to functions",
			spec:  lines(`var G [2][3]int`, `for i := 0 ... 2`, `	for j := 0 ... 3`, `		scan G[i][j]`, `	end`, `end`, `check math.sum(G[0]) == 6, math.sum(G[1]) == 12`, `check arrays.sorted(G[0]), arrays.sorted(G[1]) == false`),
			input: "1 2 3 7 1 4\n",
		},
		{
			name: "3D array",
			spec: lines(`var C [2][3][4]int`, `for i := 0 ... 2`, `	for j := 0 ... 3`, `		for k := 0 ... 4`, `			C[i][j][k] = i * 100 + j * 10 + k`, `		end`, `	end`, `end`,
				`check C[1][2][3] == 123, C[0][2][0] == 20, C[1][0][1] == 101`,
				`check len(C) == 2, len(C[1]) == 3, len(C[1][2]) == 4, math.sum(C[1][2]) == 120 * 4 + 6`),
		},
		{
			name: "arrays declared together don't share elements",
			spec: lines(`var G, H [2][2]int`, `G[1][1] = 5`, `check H[1][1] == 0, G[1][1] == 5`),
		},
		{
			name: "2D array is zeroed each time its declaration runs",
			spec: lines(`for i := 0 ... 2`, `	var G [2][2]int`, `	check G[1][0] == 0`, `	G[1][0] = 9`, `end`),
		},
		{
			name: "first index out of range",
			spec: lines(`var G [2][3]int`, `check G[2][0] == 0`),
			want: "2:9: invalid array index 2 (out of bounds for 2-element array)",
		},
		{
			name: "second index out of range",
			spec: lines(`var G [2][3]int`, `check G[1][3] == 0`),
			want: "2:12: invalid array index 3 (out of bounds for 3-element array)",
		},
		{
			name: "second index within the elements but outside its dimension",
			spec: lines(`var G [3][2]int`, `G[0][2] = 1`),
			want: "2:6: invalid array index 2 (out of bounds for 2-element array)",
		},
		{
			name: "negative second index",
			spec: lines(`var G [2][3]int`, `var j int`, `j = 0 - 1`, `check G[1][j] == 0`),
			want: "4:12: invalid array index -1 (index must be non-negative)",
		},
		{
			name: "row index out of range",
			spec: lines(`var G [2][3]int`, `check len(G[2]) == 3`),
			want: "2:13: invalid array index 2 (out of bounds for 2-element array)",
		},
		{
			name:  "scan into an out-of-range element",
			spec:  lines(`var G [2][3]int`, `scan G[0][3]`),
			input: "1\n",
			want:  "2:11: invalid array index 3 (out of bounds for 3-element array)",
		},
		{
			name:  "negative inner length",
			spec:  lines(`var M int`, `scan M`, `var G [2][M]int`),
			input: "-1\n",
			want:  "3:11: invalid array bound",
		},
		{
			name:  "too many elements",
			spec:  lines(`var M int64`, `scan M`, `var G [M][M][M]int`),
			input: "3000000000\n",
			want:  "3:14: invalid array bound",
		},
		{
			name:  "empty dimension",
			spec:  lines(`var M int`, `scan M`, `var G [3][M]int`, `check len(G) == 3, len(G[2]) == 0`, `check G[0][0] == 0`),
			input: "0\n",
			want:  "5:12: invalid array index 0 (out of bounds for 0-element array)",
		},
		{
			name: "check error shows 2D arrays",
			spec: lines(`var G [2][2]int`, `G[1][0] = 3`, `check len(G) == 3`),
			want: "3:1~0:0: check error len(G)==3 (G=[][]int{[]int{0, 0}, []int{3, 0}})",
		},
		{
			name: "check false",
			spec: lines(`check false`),
			want: "1:1~0:0: check error false (false=false)",
		},
		{
			name:  "check error shows the variable in scope",
			spec:  lines(`var x int`, `scan x`, `if x == 1`, `	var x string`, `	scan x`, `	check x == "b"`, `end`),
			input: "1 a\n",
			want:  `6:2~1:2: check error x==b (x="a")`,
		},

		{
			name:  "inner declaration shadows",
			spec:  lines(`var x int`, `x = 1`, `if x == 1`, `	var x string`, `	x = "a"`, `	check x == "a"`, `end`, `check x == 1`),
			input: "",
		},
		{
			name: "sibling blocks declare the same name with different types",
			spec: lines(`for i := 0 ... 2`, `	var k string`, `	k = "a"`, `end`, `for i := 0 ... 2`, `	var k int`, `	k = 1`, `end`),
		},
		{
			name: "true can be shadowed",
			spec: lines(`var true int`, `true = 5`, `check true + 1 == 6`),
		},
		{
			name: "declared variables start at zero",
			spec: lines(`var n int`, `var m int64`, `var f float64`, `var g float32`, `var s string`, `var b bool`,
				`check n == 0, m == 0, f == 0, g == 0, s == "", b == false`),
		},
		{
			name: "a declaration in a loop starts fresh on every iteration",
			spec: lines(`for i := 0 ... 3`, `	var s int`, `	var A [2]int`, `	check s == 0, A[1] == 0`, `	s = s + 1`, `	A[1] = 5`, `end`),
		},
		{
			name: "assigning the loop index affects the iteration",
			spec: lines(`var c int`, `for i := 0 ... 10`, `	i = i + 1`, `	c = c + 1`, `end`, `check c == 5`),
		},
		{
			name:  "loop bounds are evaluated once",
			spec:  lines(`var n, c int`, `scan n`, `for i := 0 ... n`, `	n = 100`, `	c = c + 1`, `end`, `check c == 3`),
			input: "3\n",
		},
		{
			name: "empty range",
			spec: lines(`for i := 5 ... 5`, `	check false`, `end`, `for i := 5 ... 0`, `	check false`, `end`),
		},
		{
			name:  "branches",
			spec:  lines(`var q, r int`, `scan q`, `if q == 1`, `	r = 10`, `else if q == 2`, `	r = 20`, `else`, `	r = 30`, `end`, `check r == 20`),
			input: "2\n",
		},
		{
			name:  "no branch taken",
			spec:  lines(`var q, r int`, `scan q`, `if q == 1`, `	r = 10`, `else if q == 2`, `	r = 20`, `end`, `check r == 0`),
			input: "3\n",
		},

		{
			name: "assignment widens",
			spec: lines(`var A int`, `scan A`, `var t int64`, `var f float64`, `var g float32`,
				`t = t + A`, `f = A`, `g = 0.1`, `check t == 3, f == 3.0, g == 0.1, g + g < 0.2000001`,
				`f = g`, `check f == g, f != 0.1`),
			input: "3\n",
		},
		{
			name: "int64 is assignable to int",
			spec: lines(`var M int64`, `M = 5000000000`, `var K int`, `K = M`, `check K == M`),
		},
		{
			name: "array elements of every type",
			spec: lines(`var I [2]int`, `var L [2]int64`, `var G [2]float32`, `var F [2]float64`, `var S [2]string`, `var B [2]bool`,
				`scan I[1], L[1], G[1], F[1], S[1], B[1]`,
				`check I[1] == 7, L[1] == 5000000000, G[1] == 0.1, F[1] == 2.5, S[1] == "abc", B[1]`,
				`I[0] = I[1] + 1`, `L[0] = I[1]`, `G[0] = 0.5`, `F[0] = G[1]`, `S[0] = "x"`, `B[0] = I[0] == 8`,
				`check I[0] == 8, L[0] == 7, G[0] == 0.5, F[0] != 0.1, S[0] == "x", B[0]`),
			input: "7 5000000000 0.1 2.5 abc true\n",
		},

		{
			name:  "short-circuit guards an index",
			spec:  lines(`var N int`, `scan N`, `var A [N]int`, `for i := 0 ... N`, `	scan A[i]`, `	check i == 0 || A[i-1] <= A[i]`, `end`),
			input: "3 1 2 2\n",
		},
		{
			name:  "unguarded index fails",
			spec:  lines(`var N int`, `scan N`, `var A [N]int`, `for i := 0 ... N`, `	scan A[i]`, `	check A[i-1] <= A[i]`, `end`),
			input: "3 1 2 2\n",
			want:  "6:10: invalid array index -1 (index must be non-negative)",
		},
		{
			name:  "scan index out of range",
			spec:  lines(`var A [2]int`, `scan A[2]`),
			input: "1\n",
			want:  "2:8: invalid array index 2 (out of bounds for 2-element array)",
		},
		{
			name: "the index is checked before the input is read",
			spec: lines(`var A [1]int`, `scan A[1]`),
			want: "2:8: invalid array index 1 (out of bounds for 1-element array)",
		},
		{
			name: "assignment index out of range",
			spec: lines(`var A [2]int`, `var i int`, `A[i-1] = 1`),
			want: "3:3: invalid array index -1 (index must be non-negative)",
		},
		{
			name:  "negative array length",
			spec:  lines(`var N int`, `scan N`, `var A [N]int`),
			input: "-5\n",
			want:  "3:8: invalid array bound",
		},
		{
			name:  "int64 array length",
			spec:  lines(`var N int64`, `scan N`, `var A [N]int`, `var B [3]int`, `check len(A) == 2, len(B) == 3`),
			input: "2\n",
		},
		{
			name:  "division by zero",
			spec:  lines(`var A, B int`, `scan A, B`, `check A / B == 1`),
			input: "1 0\n",
			want:  "3:9: division by zero",
		},

		{
			name:  "for scan reads until the input ends",
			spec:  lines(`var x, s int`, `for scan x`, `	s = s + x`, `end`, `check s == 6`),
			input: "1 2 3",
		},
		{
			name:  "for scan ends when the input ends within the list",
			spec:  lines(`var a, b, n int`, `for scan a, b`, `	n = n + 1`, `end`, `check n == 1, a == 3`),
			input: "1 2 3",
		},
		{
			name:  "for scan fails on a bad token",
			spec:  lines(`var x int`, `for scan x`, `	var y int`, `end`),
			input: "1 x",
			want:  `2:5~1:2: parse error: want int, got "x"`,
		},
		{
			name:  "for scanln reads lines",
			spec:  lines(`var l string`, `var n int`, `for scanln l`, `	n = n + len(l)`, `end`, `check n == 6`),
			input: "ab\nc de\n",
		},
		{
			name:  "scanln",
			spec:  lines(`var a, b string`, `scanln a, b`, `check a == "x y", b == "z"`, `eof`),
			input: "x y\nz\n",
		},

		{
			name: "scan at end of input",
			spec: lines(`var N int`, `scan N`),
			want: "2:1: unwanted EOF",
		},
		{
			name:  "int out of 32 bits",
			spec:  lines(`var N int`, `scan N`),
			input: "3000000000\n",
			want:  `2:1~1:0: parse error: want int, got "3000000000"`,
		},
		{
			name:  "int64",
			spec:  lines(`var N int64`, `scan N`, `check N == 3000000000`),
			input: "3000000000\n",
		},
		{
			name:  "bad float",
			spec:  lines(`var F float64`, `scan F`),
			input: "x\n",
			want:  `2:1~1:0: parse error: want float64, got "x"`,
		},
		{
			name:  "missing eol",
			spec:  lines(`var N int`, `scan N`, `eol`),
			input: "1 2\n",
			want:  `3:1~1:2: want EOL, got "2"`,
		},
		{
			name:  "missing eof",
			spec:  lines(`var N int`, `scan N`, `eol`, `eof`),
			input: "1\n2\n",
			want:  `4:1: want EOF, got trailing "2"`,
		},
		{
			name: "eol at end of input",
			spec: lines(`eol`),
			want: "EOF",
		},
		{
			name:  "function failure",
			spec:  lines(`var S string`, `scan S`, `check toInt64(S) > 0`),
			input: "x\n",
			want:  `strconv.ParseInt: parsing "x": invalid syntax`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := evalProgram(t, context.Background(), tt.spec, tt.input)
			got := ""
			if err != nil {
				got = err.Error()
			}
			if got != tt.want {
				t.Errorf("err = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestProgramValues(t *testing.T) {
	spec := lines(
		`var N int`, `var M int64`, `var F float64`, `var G float32`, `var S string`, `var B bool`,
		`scan N, M, F, G, S, B`,
		`var A [N]int`, `var W [N]string`,
		`var D [N][3]int`, `var C [2][1][N]string`, `var E [0][2]bool`, `var Z [2][0]float32`,
		`D[1][2] = 5`, `D[0][1] = 4`, `C[1][0][1] = "x"`,
		`for i := 0 ... N`,
		`	var t int`,
		`	scan A[i]`,
		`	if A[i] > 0`,
		`		var u string`,
		`	end`,
		`end`,
	)
	values, err := evalProgram(t, context.Background(), spec, "2 5000000000 2.5 0.1 abc true 7 8\n")
	if err != nil {
		t.Fatal(err)
	}

	// Scalars are pointers to their values, and arrays are slices, nested
	// once per dimension. Names
	// declared in inner blocks are not returned.
	n, m, f, g, s, b := 2, int64(5000000000), 2.5, float32(0.1), "abc", true
	want := map[string]any{
		"N": &n, "M": &m, "F": &f, "G": &g, "S": &s, "B": &b,
		"A": []int{7, 8}, "W": []string{"", ""},
		"D": [][]int{{0, 4, 0}, {0, 0, 5}},
		"C": [][][]string{{{"", ""}}, {{"", "x"}}},
		"E": [][]bool{},
		"Z": [][]float32{{}, {}},
	}
	got := map[string]any{}
	for name, v := range values {
		got[name] = v.Interface()
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("values = %#v, want %#v", got, want)
	}
}

func TestProgramReuse(t *testing.T) {
	source, err := ast.ParseString("test", lines(`var x, s int`, `for scan x`, `	s = s + x`, `end`, `check s < 10`))
	if err != nil {
		t.Fatal(err)
	}
	p, err := compile(source)
	if err != nil {
		t.Fatal(err)
	}

	// Each evaluation starts from fresh variables.
	for _, tt := range []struct {
		input string
		sum   int
		fails bool
	}{{"1 2 3", 6, false}, {"5 6", 11, true}, {"4", 4, false}} {
		in, err := newInput(strings.NewReader(tt.input))
		if err != nil {
			t.Fatal(err)
		}
		values, err := p.evaluate(context.Background(), in)
		if (err != nil) != tt.fails {
			t.Errorf("input %q: err = %v, want failure %v", tt.input, err, tt.fails)
		}
		if err == nil && values["s"].Elem().Int() != int64(tt.sum) {
			t.Errorf("input %q: s = %v, want %d", tt.input, values["s"].Elem().Int(), tt.sum)
		}
	}
}

func TestProgramContext(t *testing.T) {
	spec := lines(`var c int`, `for i := 0 ... 1000000000`, `	c = c + 1`, `end`)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := evalProgram(t, ctx, spec, "")
	if err != context.Canceled {
		t.Errorf("err = %v, want context.Canceled", err)
	}

	// A context that is not done yet does not stop the evaluation.
	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()
	_, err = evalProgram(t, ctx, lines(`var c int`, `for i := 0 ... 1000`, `	c = c + 1`, `end`, `check c == 1000`), "")
	if err != nil {
		t.Errorf("err = %v with a live context", err)
	}
}
