package eval

import (
	"testing"

	"github.com/alecthomas/participle/v2/lexer"
)

func TestNumberPrime(t *testing.T) {
	tests := []struct {
		n    int64
		want bool
	}{
		{0, false},
		{1, false},
		{2, true},
		{3, true},
		{4, false},
		{5, true},
		{6, false},
		{7, true},
		{9, false},
		{11, true},
		{25, false},
		{97, true},
	}
	for _, tt := range tests {
		got := numberPrime(tt.n)
		if got != tt.want {
			t.Errorf("numbers.prime(%d) = %v, want %v", tt.n, got, tt.want)
		}
	}
}

func TestNumberGCD(t *testing.T) {
	tests := []struct {
		a, b, want int64
	}{
		{12, 8, 4},
		{7, 13, 1},
		{0, 5, 5},
		{100, 75, 25},
		{-12, 8, 4},
	}
	for _, tt := range tests {
		got := numberGCD(tt.a, tt.b)
		if got != tt.want {
			t.Errorf("numbers.gcd(%d, %d) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestNumberLCM(t *testing.T) {
	tests := []struct {
		a, b, want int64
	}{
		{4, 6, 12},
		{3, 5, 15},
		{7, 7, 7},
	}
	for _, tt := range tests {
		got := numberLCM(tt.a, tt.b)
		if got != tt.want {
			t.Errorf("numbers.lcm(%d, %d) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestNumberCoprime(t *testing.T) {
	tests := []struct {
		a, b int64
		want bool
	}{
		{3, 5, true},
		{4, 6, false},
		{1, 7, true},
		{14, 21, false},
	}
	for _, tt := range tests {
		got := numberCoprime(tt.a, tt.b)
		if got != tt.want {
			t.Errorf("numbers.coprime(%d, %d) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestNumberBuiltins(t *testing.T) {
	tests := []struct {
		src  string
		typ  typ
		want any
	}{
		{`numbers.prime(N)`, typBool, true},
		{`numbers.prime(N + 2)`, typBool, false},
		{`numbers.prime(M + 29)`, typBool, true},
		{`numbers.gcd(A[0], A[2])`, typInt, int64(10)},
		{`numbers.gcd(M, 15)`, typInt, int64(5)},
		{`numbers.lcm(4, 6)`, typInt, int64(12)},
		{`numbers.lcm(N, A[0])`, typInt, int64(70)},
		{`numbers.coprime(N, A[0])`, typBool, true},
		{`numbers.coprime(A[0], A[1])`, typBool, false},
	}
	for _, tt := range tests {
		env := newExprEnv(t)
		o, err := env.compile(t, tt.src)
		if err != nil {
			t.Errorf("%s: %v", tt.src, err)
			continue
		}
		got, err := env.value(o)
		if err != nil || o.typ != tt.typ || got != tt.want {
			t.Errorf("%s = %s %#v, %v, want %s %#v", tt.src, o.typ, got, err, tt.typ, tt.want)
		}
	}

	pos := lexer.Position{Filename: "test", Offset: 6, Line: 1, Column: 7}
	for _, src := range []string{
		`numbers.prime()`, `numbers.prime(F)`, `numbers.prime(S)`, `numbers.prime(N, N)`,
		`numbers.gcd(N)`, `numbers.gcd(N, 1.5)`, `numbers.gcd(A, N)`,
		`numbers.lcm(N)`, `numbers.lcm(S, N)`, `numbers.lcm(N, N, N)`,
		`numbers.coprime(N)`, `numbers.coprime(N, B)`,
	} {
		_, err := newExprEnv(t).compile(t, src)
		if err != (ErrInvalidArgument{Pos: pos}) {
			t.Errorf("%s: err = %#v, want ErrInvalidArgument", src, err)
		}
	}
}
