package java8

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

// body returns the statements that Generate writes for the spec, one to a
// line, without the indentation and the code around them.
func body(t *testing.T, l ...string) string {
	t.Helper()
	code, err := generate(t, l...)
	if err != nil {
		t.Fatal(err)
	}
	_, rest, ok := strings.Cut(string(code), "Scanner in = new Scanner(System.in);\n")
	if !ok {
		t.Fatalf("no Scanner in:\n%s", code)
	}
	var lines []string
	for _, line := range strings.Split(strings.TrimSuffix(rest, "\t}\n}\n"), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}

func TestGenerate(t *testing.T) {
	tests := []struct {
		name string
		spec []string
		want []string
	}{
		{
			"variables are declared where they are first scanned",
			[]string{`var A, B, C int`, `scan B`, `eol`, `scan A`, `C = A`},
			[]string{`int C = 0;`, `int B = in.nextInt();`, `int A = in.nextInt();`, `C = A;`},
		},
		{
			"every type has its Scanner method",
			[]string{`var N int`, `var M int64`, `var F float32`, `var D float64`, `var S string`, `var B bool`, `scan N, M, F, D, S, B`},
			[]string{`int N = in.nextInt();`, `long M = in.nextLong();`, `float F = in.nextFloat();`, `double D = in.nextDouble();`, `String S = in.next();`, `boolean B = in.nextBoolean();`},
		},
		{
			"zero values",
			[]string{`var N int`, `var S string`, `var B bool`, `var D float64`, `N = 1`},
			[]string{`int N = 0;`, `String S = "";`, `boolean B = false;`, `double D = 0;`, `N = 1;`},
		},
		{
			"arrays",
			[]string{`var N int`, `scan N`, `var A, B [N]int`, `var G [2][N]string`, `scan A[0], G[1][0]`},
			[]string{`int N = in.nextInt();`, `int[] A = new int[N], B = new int[N];`, `String[][] G = new String[2][N];`, `A[0] = in.nextInt();`, `G[1][0] = in.next();`},
		},
		{
			"the rest of a line is skipped only if lines are read",
			[]string{`var N int`, `scan N`, `eol`, `var S string`, `scanln S`},
			[]string{`int N = in.nextInt();`, `in.nextLine();`, `String S = in.nextLine();`},
		},
		{
			"eol is nothing among tokens",
			[]string{`var N int`, `scan N`, `eol`},
			[]string{`int N = in.nextInt();`},
		},
		{
			"for scan",
			[]string{`var N int`, `var S string`, `for scan N, S`, `	eol`, `end`},
			[]string{`int N = 0;`, `String S = "";`, `while (in.hasNext()) {`, `N = in.nextInt();`, `S = in.next();`, `}`},
		},
		{
			"for scanln",
			[]string{`var S string`, `for scanln S`, `	eol`, `end`},
			[]string{`String S = "";`, `while (in.hasNextLine()) {`, `S = in.nextLine();`, `in.nextLine();`, `}`},
		},
		{
			"strings are compared with equals",
			[]string{`var S, T string`, `scan S, T`, `var B bool`, `B = S == T || S != "x" && B`},
			[]string{`String S = in.next();`, `String T = in.next();`, `boolean B = false;`, `B = S.equals(T) || !S.equals("x") && B;`},
		},
		{
			"a narrowing assignment is cast",
			[]string{`var N int`, `var M int64`, `var F float32`, `scan N, M, F`, `N = M`, `N = M + 1`, `F = 0.5`, `F = F + N`, `M = N`, `M = 10000000000`},
			[]string{`int N = in.nextInt();`, `long M = in.nextLong();`, `float F = in.nextFloat();`, `N = (int) M;`, `N = (int) (M + 1);`, `F = (float) 0.5;`, `F = F + N;`, `M = N;`, `M = 10000000000L;`},
		},
		{
			"an int64 length or index is cast",
			[]string{`var M int64`, `scan M`, `var A [M]int`, `scan A[M - 1]`},
			[]string{`long M = in.nextLong();`, `int[] A = new int[(int) M];`, `A[(int) (M - 1)] = in.nextInt();`},
		},
		{
			"an integer power is a long",
			[]string{`var N int`, `var D float64`, `scan N, D`, `N = N ** 2`, `D = D ** 2`},
			[]string{`int N = in.nextInt();`, `double D = in.nextDouble();`, `N = (int) ipow(N, 2);`, `D = Math.pow(D, 2);`},
		},
		{
			"functions",
			[]string{`var N int`, `var M int64`, `var S string`, `scan N, M, S`, `var A [3]int`,
				`N = len(S) + len(A)`, `M = toInt64(S) + toInt64(S, 16) + toInt64(N + 1)`, `M = math.min(N, M)`, `N = math.max(N, 1)`, `N = math.abs(N - 1)`},
			[]string{`int N = in.nextInt();`, `long M = in.nextLong();`, `String S = in.next();`, `int[] A = new int[3];`,
				`N = S.length() + A.length;`, `M = Long.parseLong(S) + Long.parseLong(S, 16) + ((long) (N + 1));`, `M = Math.min(N, M);`, `N = Math.max(N, 1);`, `N = Math.abs(N - 1);`},
		},
		{
			"a variable that hides another is renamed",
			[]string{`var N int`, `scan N`, `for i := 0 ... N`, `	var N string`, `	scan N`, `	for i := 0 ... len(N)`, `		eol`, `		var A [i]int`, `		scan A[0]`, `	end`, `end`, `var i int`, `scan i`},
			[]string{`int N = in.nextInt();`, `for (int i = 0; i < N; ++i) {`, `String N2 = in.next();`, `for (int i2 = 0; i2 < N2.length(); ++i2) {`, `int[] A = new int[i2];`, `A[0] = in.nextInt();`, `}`, `}`, `int i = in.nextInt();`},
		},
		{
			"reserved names",
			[]string{`var in, class string`, `scan in, class`},
			[]string{`String in_ = in.next();`, `String class_ = in.next();`},
		},
		{
			"an int64 bound is cast to the index",
			[]string{`var M int64`, `scan M`, `var S string`, `for i := M ... M + 2`, `	scan S`, `end`},
			[]string{`long M = in.nextLong();`, `String S = "";`, `for (int i = (int) M; i < M + 2; ++i) {`, `S = in.next();`, `}`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := strings.Join(tt.want, "\n")
			if got := body(t, tt.spec...); got != want {
				t.Errorf("got:\n%s\n\nwant:\n%s", got, want)
			}
		})
	}
}

func TestGenerateProgram(t *testing.T) {
	code, err := generate(t, `var N int`, `scan N`, `N = N ** 2`)
	if err != nil {
		t.Fatal(err)
	}
	want := `import java.util.Scanner;

public class Solution {
	static long ipow(long base, long exp) {
		long result = 1;
		for (; exp > 0; exp >>= 1) {
			if ((exp & 1) == 1) {
				result *= base;
			}
			base *= base;
		}
		return result;
	}

	public static void main(String[] args) {
		Scanner in = new Scanner(System.in);

		int N = in.nextInt();
		N = (int) ipow(N, 2);
	}
}
`
	if string(code) != want {
		t.Errorf("got:\n%s\nwant:\n%s", code, want)
	}
}

func TestGenerateUnsupported(t *testing.T) {
	tests := []struct {
		name string
		spec []string
		want string
	}{
		{"function in a condition", []string{`var S string`, `scan S`, `if regexp.match(S, "a")`, `	eol`, `	scan S`, `end`}, "unsupported function: regexp.match"},
		{"function in an array length", []string{`var N int`, `scan N`, `var A [math.sum(N, 1)]int`, `scan A[0]`}, "unsupported function: math.sum"},
		{"function in a line target", []string{`var W [3]string`, `scanln W[math.sum(1, 1)]`}, "unsupported function: math.sum"},
	}
	for _, tt := range tests {
		code, err := generate(t, tt.spec...)
		if code != nil || !errors.Is(err, errs.ErrUnsupported) || err.Error() != tt.want {
			t.Errorf("%s: got %q, %v, want %q wrapping errs.ErrUnsupported", tt.name, code, err, tt.want)
		}
	}
}

func TestGenerateSpecError(t *testing.T) {
	code, err := generate(t, `var N int`, `scan Q`)
	if code != nil || err == nil || errors.Is(err, errs.ErrUnsupported) {
		t.Errorf("got %q, %v, want the error of the spec", code, err)
	}
}
