package eval

import (
	"testing"

	"github.com/alecthomas/participle/v2/lexer"
)

func TestArraysSorted(t *testing.T) {
	tests := []struct {
		name string
		got  bool
		want bool
	}{
		{"sorted ints", arraysSorted([]int{1, 2, 3}), true},
		{"unsorted ints", arraysSorted([]int{3, 1, 2}), false},
		{"equal ints", arraysSorted([]int{1, 1, 1}), true},
		{"sorted int64s", arraysSorted([]int64{1, 2, 3}), true},
		{"unsorted float32s", arraysSorted([]float32{1.5, 0.5}), false},
		{"sorted float64s", arraysSorted([]float64{1.1, 2.2, 3.3}), true},
		{"sorted strings", arraysSorted([]string{"a", "b", "c"}), true},
		{"unsorted strings", arraysSorted([]string{"c", "a", "b"}), false},
		{"single element", arraysSorted([]int{42}), true},
		{"empty", arraysSorted([]int{}), true},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, tt.got, tt.want)
		}
	}
}

func TestArraysDistinct(t *testing.T) {
	tests := []struct {
		name string
		got  bool
		want bool
	}{
		{"distinct ints", arraysDistinct([]int{1, 2, 3}), true},
		{"duplicate ints", arraysDistinct([]int{1, 2, 1}), false},
		{"duplicate int64s", arraysDistinct([]int64{1 << 40, 1 << 40}), false},
		{"distinct float64s", arraysDistinct([]float64{0.5, 0.25}), true},
		{"distinct strings", arraysDistinct([]string{"a", "b", "c"}), true},
		{"duplicate strings", arraysDistinct([]string{"a", "b", "a"}), false},
		{"single", arraysDistinct([]int{1}), true},
		{"empty", arraysDistinct([]int{}), true},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, tt.got, tt.want)
		}
	}
}

func TestArraysPermutation(t *testing.T) {
	tests := []struct {
		name string
		n    int64
		a    []int
		want bool
	}{
		{"valid", 3, []int{2, 3, 1}, true},
		{"identity", 3, []int{1, 2, 3}, true},
		{"wrong length", 3, []int{1, 2}, false},
		{"out of range", 3, []int{1, 2, 4}, false},
		{"duplicate", 3, []int{1, 2, 2}, false},
		{"zero", 3, []int{0, 1, 2}, false},
		{"negative", 3, []int{-1, 1, 2}, false},
		{"empty", 0, []int{}, true},
		{"negative length", -1, []int{}, false},
	}
	for _, tt := range tests {
		if got := arraysPermutation(tt.n, tt.a); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestArraysRange(t *testing.T) {
	tests := []struct {
		name string
		got  bool
		want bool
	}{
		{"in range ints", arraysIntRange([]int{1, 2, 3}, 1, 3), true},
		{"above range ints", arraysIntRange([]int{1, 2, 4}, 1, 3), false},
		{"below range ints", arraysIntRange([]int{0, 2, 3}, 1, 3), false},
		{"in range int64s", arraysIntRange([]int64{10, 20}, 5, 25), true},
		{"out of range int64s", arraysIntRange([]int64{1 << 40}, 0, 1<<40-1), false},
		{"in range float64s", arraysRange([]float64{1.5, 2.5}, 1.0, 3.0), true},
		{"out of range float64s", arraysRange([]float64{1.5, 3.5}, 1.0, 3.0), false},
		{"in range float32s", arraysRange([]float32{0.5}, 0.5, 0.5), true},
		{"empty", arraysIntRange([]int{}, 1, 10), true},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, tt.got, tt.want)
		}
	}
}

// The expression tests declare A []int = {10, 20, 30}, L []int64 = {1 << 40},
// P []float32 = {0.1}, Q []float64 = {0.5}, W []string = {"x", "y"} and
// K []bool = {true, false}.
func TestArraysBuiltins(t *testing.T) {
	tests := []struct {
		src  string
		want bool
	}{
		{`arrays.sorted(A)`, true},
		{`arrays.sorted(L)`, true},
		{`arrays.sorted(P)`, true},
		{`arrays.sorted(Q)`, true},
		{`arrays.sorted(W)`, true},
		{`arrays.distinct(A)`, true},
		{`arrays.distinct(L)`, true},
		{`arrays.distinct(P)`, true},
		{`arrays.distinct(Q)`, true},
		{`arrays.distinct(W)`, true},
		{`arrays.permutation(3, A)`, false},
		{`arrays.permutation(N, A)`, false},
		{`arrays.range(A, 10, 30)`, true},
		{`arrays.range(A, 10, N + 22)`, false},
		{`arrays.range(A, M - 5000000000, M)`, true},
		{`arrays.range(L, 0, M)`, false},
		{`arrays.range(L, 0, M * 1000)`, true},
		{`arrays.range(Q, 0, 1)`, true},
		{`arrays.range(Q, 0.6, 1)`, false},
		{`arrays.range(Q, N - 7, F)`, true},

		// The bounds of a float32 array are rounded to float32.
		{`arrays.range(P, 0.1, 0.1)`, true},
		{`arrays.range(P, 0, 0.05)`, false},
	}
	for _, tt := range tests {
		env := newExprEnv(t)
		o, err := env.compile(t, tt.src)
		if err != nil {
			t.Errorf("%s: %v", tt.src, err)
			continue
		}
		got, err := env.value(o)
		if err != nil || o.typ != typBool || got != tt.want {
			t.Errorf("%s = %s %v, %v, want bool %v", tt.src, o.typ, got, err, tt.want)
		}
	}

	// Each function reads the array at evaluation, not at compilation.
	for src, a := range map[string][]int{
		`arrays.sorted(A)`:          {3, 1, 2},
		`arrays.distinct(A)`:        {1, 2, 1},
		`!arrays.permutation(3, A)`: {2, 3, 1},
		`arrays.range(A, 10, 30)`:   {10, 31},
	} {
		want := false
		if src[0] == '!' {
			src, want = src[1:], true
		}
		env := newExprEnv(t)
		o, err := env.compile(t, src)
		if err != nil {
			t.Errorf("%s: %v", src, err)
			continue
		}
		env.state.arrays[env.scope.lookup("A").slot].ints = a
		if got, err := env.value(o); err != nil || got != want {
			t.Errorf("%s with A = %v: got %v, %v, want %v", src, a, got, err, want)
		}
	}
}

func TestArraysBuiltinsInvalidArguments(t *testing.T) {
	pos := lexer.Position{Filename: "test", Offset: 6, Line: 1, Column: 7}

	for _, src := range []string{
		`arrays.sorted()`, `arrays.sorted(N)`, `arrays.sorted(S)`, `arrays.sorted(K)`, `arrays.sorted(A, A)`,
		`arrays.distinct()`, `arrays.distinct(42)`, `arrays.distinct(K)`, `arrays.distinct(A, L)`,
		`arrays.permutation(A)`, `arrays.permutation(A, 3)`, `arrays.permutation(3, L)`, `arrays.permutation(F, A)`,
		`arrays.range(A)`, `arrays.range(A, 1)`, `arrays.range(A, 1, 2.5)`, `arrays.range(A, F, 3)`,
		`arrays.range(L, 0, 0.5)`, `arrays.range(W, "a", "z")`, `arrays.range(Q, S, 1)`, `arrays.range(N, 1, 2)`,
	} {
		_, err := newExprEnv(t).compile(t, src)
		if err != (ErrInvalidArgument{Pos: pos}) {
			t.Errorf("%s: err = %#v, want ErrInvalidArgument", src, err)
		}
	}
}
