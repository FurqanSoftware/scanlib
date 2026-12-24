package eval

import "github.com/alecthomas/participle/v2/lexer"

func init() {
	graphs := map[string]func(n int, u, v []int) bool{
		"graphs.simple":    graphSimple,
		"graphs.connected": graphConnected,
		"graphs.acyclic":   graphAcyclic,
		"graphs.tree":      graphTree,
	}
	for name, fn := range graphs {
		builtins[name] = graphBuiltin(fn)
		Functions[name] = func(args ...interface{}) (interface{}, error) {
			n, u, v, err := graphArgs(args)
			if err != nil {
				return nil, err
			}
			return fn(n, u, v), nil
		}
	}
}

// graphBuiltin returns the builtin for a function fn of a graph, given as its
// number of nodes n and its edges, with edge i joining nodes u[i] and v[i].
// Evaluation fails with ErrInvalidArgument if u and v differ in length.
func graphBuiltin(fn func(n int, u, v []int) bool) builtin {
	return func(pos lexer.Position, args []operand) (operand, error) {
		b := builtin3(intParam, intsParam, intsParam, boolResult, func(n int64, u, v []int) bool {
			if len(u) != len(v) {
				panic(ErrInvalidArgument{Pos: pos})
			}
			return fn(int(n), u, v)
		})
		return b(pos, args)
	}
}

func graphArgs(args []interface{}) (n int, u, v []int, err error) {
	if len(args) != 3 {
		return 0, nil, nil, ErrInvalidArgument{}
	}
	var ok bool
	n, ok = toInt(args[0])
	if !ok {
		return 0, nil, nil, ErrInvalidArgument{}
	}
	u, ok = args[1].([]int)
	if !ok {
		return 0, nil, nil, ErrInvalidArgument{}
	}
	v, ok = args[2].([]int)
	if !ok {
		return 0, nil, nil, ErrInvalidArgument{}
	}
	if len(u) != len(v) {
		return 0, nil, nil, ErrInvalidArgument{}
	}
	return n, u, v, nil
}

// graphSimple returns true if the graph has no self-loops or duplicate edges.
func graphSimple(n int, u, v []int) bool {
	type edge struct{ a, b int }
	seen := map[edge]bool{}
	for i := range u {
		if u[i] == v[i] {
			return false
		}
		a, b := u[i], v[i]
		if a > b {
			a, b = b, a
		}
		e := edge{a, b}
		if seen[e] {
			return false
		}
		seen[e] = true
	}
	return true
}

// graphConnected returns true if all n nodes are connected by the edges.
func graphConnected(n int, u, v []int) bool {
	if n == 0 {
		return true
	}
	parent := make([]int, n+1)
	rank := make([]int, n+1)
	for i := range parent {
		parent[i] = i
	}
	for i := range u {
		union(parent, rank, u[i], v[i])
	}
	root := find(parent, 1)
	for i := 2; i <= n; i++ {
		if find(parent, i) != root {
			return false
		}
	}
	return true
}

// graphAcyclic returns true if the graph has no cycles.
func graphAcyclic(n int, u, v []int) bool {
	parent := make([]int, n+1)
	rank := make([]int, n+1)
	for i := range parent {
		parent[i] = i
	}
	for i := range u {
		if find(parent, u[i]) == find(parent, v[i]) {
			return false
		}
		union(parent, rank, u[i], v[i])
	}
	return true
}

// graphTree returns true if the edges form a tree on n nodes.
func graphTree(n int, u, v []int) bool {
	if len(u) != n-1 {
		return false
	}
	parent := make([]int, n+1)
	rank := make([]int, n+1)
	for i := range parent {
		parent[i] = i
	}
	for i := range u {
		if find(parent, u[i]) == find(parent, v[i]) {
			return false
		}
		union(parent, rank, u[i], v[i])
	}
	return true
}

func find(parent []int, x int) int {
	for parent[x] != x {
		parent[x] = parent[parent[x]]
		x = parent[x]
	}
	return x
}

func union(parent, rank []int, a, b int) {
	a = find(parent, a)
	b = find(parent, b)
	if a == b {
		return
	}
	if rank[a] < rank[b] {
		a, b = b, a
	}
	parent[b] = a
	if rank[a] == rank[b] {
		rank[a]++
	}
}
