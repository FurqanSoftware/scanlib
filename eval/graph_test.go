package eval

import (
	"testing"

	"github.com/alecthomas/participle/v2/lexer"
)

func TestGraphSimple(t *testing.T) {
	tests := []struct {
		name string
		n    int
		u, v []int
		want bool
	}{
		{"simple graph", 3, []int{1, 2}, []int{2, 3}, true},
		{"self loop", 3, []int{1, 2}, []int{1, 3}, false},
		{"duplicate edge", 3, []int{1, 1}, []int{2, 2}, false},
		{"duplicate reversed", 3, []int{1, 2}, []int{2, 1}, false},
		{"empty", 3, []int{}, []int{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := graphSimple(tt.n, tt.u, tt.v)
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGraphConnected(t *testing.T) {
	tests := []struct {
		name string
		n    int
		u, v []int
		want bool
	}{
		{"connected", 3, []int{1, 2}, []int{2, 3}, true},
		{"disconnected", 4, []int{1, 3}, []int{2, 4}, false},
		{"single node", 1, []int{}, []int{}, true},
		{"empty graph", 0, []int{}, []int{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := graphConnected(tt.n, tt.u, tt.v)
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGraphAcyclic(t *testing.T) {
	tests := []struct {
		name string
		n    int
		u, v []int
		want bool
	}{
		{"tree", 3, []int{1, 2}, []int{2, 3}, true},
		{"cycle", 3, []int{1, 2, 3}, []int{2, 3, 1}, false},
		{"no edges", 3, []int{}, []int{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := graphAcyclic(tt.n, tt.u, tt.v)
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGraphTree(t *testing.T) {
	tests := []struct {
		name string
		n    int
		u, v []int
		want bool
	}{
		{"valid tree", 4, []int{1, 2, 3}, []int{2, 3, 4}, true},
		{"too few edges", 4, []int{1, 2}, []int{2, 3}, false},
		{"has cycle", 3, []int{1, 2, 3}, []int{2, 3, 1}, false},
		{"single node", 1, []int{}, []int{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := graphTree(tt.n, tt.u, tt.v)
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGraphBuiltins(t *testing.T) {
	pos := lexer.Position{Filename: "test", Offset: 6, Line: 1, Column: 7}

	// The graph has N nodes, with edge i joining U[i] and V[i].
	compile := func(t *testing.T, src string, n int64, u, v []int) (*exprEnv, operand, error) {
		env := newExprEnv(t)
		usym := mustDeclare(t, env.scope, "U", arrayOf(typInt))
		vsym := mustDeclare(t, env.scope, "V", arrayOf(typInt))
		env.state = newState(env.scope.layout)
		env.state.ints[env.scope.lookup("N").slot] = n
		env.state.arrays[usym.slot].ints = u
		env.state.arrays[vsym.slot].ints = v
		o, err := env.compile(t, src)
		return env, o, err
	}

	// A path on four nodes with a fifth, isolated node is simple and
	// acyclic, but neither connected nor a tree. Closing the path into a
	// cycle through the fifth node makes it connected and cyclic.
	tests := []struct {
		src  string
		n    int64
		u, v []int
		want bool
	}{
		{`graphs.simple(N, U, V)`, 5, []int{1, 2, 3}, []int{2, 3, 4}, true},
		{`graphs.acyclic(N, U, V)`, 5, []int{1, 2, 3}, []int{2, 3, 4}, true},
		{`graphs.connected(N, U, V)`, 5, []int{1, 2, 3}, []int{2, 3, 4}, false},
		{`graphs.tree(N, U, V)`, 5, []int{1, 2, 3}, []int{2, 3, 4}, false},
		{`graphs.tree(N - 1, U, V)`, 5, []int{1, 2, 3}, []int{2, 3, 4}, true},
		{`graphs.simple(N, U, V)`, 5, []int{1, 2, 3, 4, 5}, []int{2, 3, 4, 5, 1}, true},
		{`graphs.acyclic(N, U, V)`, 5, []int{1, 2, 3, 4, 5}, []int{2, 3, 4, 5, 1}, false},
		{`graphs.connected(N, U, V)`, 5, []int{1, 2, 3, 4, 5}, []int{2, 3, 4, 5, 1}, true},
		{`graphs.tree(N, U, V)`, 5, []int{1, 2, 3, 4, 5}, []int{2, 3, 4, 5, 1}, false},
		{`graphs.simple(N, U, V)`, 2, []int{1, 2}, []int{2, 1}, false},
	}
	for _, tt := range tests {
		env, o, err := compile(t, tt.src, tt.n, tt.u, tt.v)
		if err != nil {
			t.Errorf("%s: %v", tt.src, err)
			continue
		}
		got, err := env.value(o)
		if err != nil || o.typ != typBool || got != tt.want {
			t.Errorf("%s with %d, %v, %v = %s %v, %v, want bool %v", tt.src, tt.n, tt.u, tt.v, o.typ, got, err, tt.want)
		}
	}

	for _, name := range []string{"graphs.simple", "graphs.connected", "graphs.acyclic", "graphs.tree"} {
		for _, args := range []string{``, `N`, `N, U`, `N, U, V, V`, `S, U, V`, `F, U, V`, `N, L, V`, `N, U, W`, `U, V, N`} {
			src := name + "(" + args + ")"
			_, _, err := compile(t, src, 3, nil, nil)
			if err != (ErrInvalidArgument{Pos: pos}) {
				t.Errorf("%s: err = %#v, want ErrInvalidArgument", src, err)
			}
		}

		// Edge arrays of different lengths fail the evaluation.
		env, o, err := compile(t, name+"(N, U, V)", 3, []int{1}, []int{2, 3})
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if _, err := env.value(o); err != (ErrInvalidArgument{Pos: pos}) {
			t.Errorf("%s with uneven edges: err = %#v, want ErrInvalidArgument", name, err)
		}
	}
}
