package ir

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestInspect(t *testing.T) {
	p := lower(t, vars+"N = A[N + 1] * -len(G[N]) + math.max(M, 2)\n")
	value := p.Body[len(p.Body)-1].(*Assign).Value

	var all []string
	Inspect(value, func(x Expr) bool {
		all = append(all, strings.TrimPrefix(reflect.TypeOf(x).String(), "*ir."))
		return true
	})
	want := "Convert Binary Convert Binary Var Binary Var IntLit Unary Call Var Var Call Var IntLit"
	if got := strings.Join(all, " "); got != want {
		t.Errorf("visited %s\n   want %s", got, want)
	}

	// Returning false skips what is inside a node, and nothing else.
	var names []string
	Inspect(value, func(x Expr) bool {
		switch x := x.(type) {
		case *Var:
			names = append(names, x.Name)
		case *Call:
			return x.Func != "len"
		}
		return true
	})
	if got := strings.Join(names, " "); got != "A N M" {
		t.Errorf("variables outside len = %s, want A N M", got)
	}
}

func TestScannedFirst(t *testing.T) {
	tests := []struct {
		name string
		spec string
		skip int // declarations after the one under test
		want []string
	}{
		{"scanned right after", lines(`var N, K int`, `scan N, K`), 0, []string{"K", "N"}},
		{"some scanned", lines(`var N, s int`, `scan N`, `s = N`), 0, []string{"N"}},
		{"across lines", lines(`var N, K int`, `scan N`, `eol`, `scan K`), 0, []string{"K", "N"}},
		{"scanln", lines(`var S string`, `scanln S`), 0, []string{"S"}},
		{"not scanned", lines(`var N int`, `N = 1`), 0, nil},
		{"nothing follows", lines(`var N int`), 0, nil},
		{"scanned after another statement", lines(`var N, K int`, `scan N`, `K = N`, `scan K`), 0, []string{"N"}},
		{"scanned after a loop", lines(`var N, K int`, `scan N`, `for i := 0 ... N`, `	eol`, `end`, `scan K`), 0, []string{"N"}},
		{"scanned in a loop header", lines(`var x int`, `for scan x`, `	eol`, `end`), 0, nil},
		{"read as an index first", lines(`var A [3]int`, `var i, j int`, `scan j, A[i], i`), 0, []string{"j"}},
		{"read as an index after", lines(`var A [3]int`, `var i int`, `scan i, A[i]`), 0, []string{"i"}},
		{"array elements scanned", lines(`var A [3]int`, `scan A[0], A[1]`), 0, nil},
		{"another variable scanned", lines(`var N int`, `var K int`, `scan N`), 0, nil},
		{"scanned after another declaration", lines(`var S string`, `var N, K int`, `var F float64`, `scan N, F`, `scan S`), 1, []string{"N"}},
		{"read as an array length first", lines(`var S string`, `var N, K int`, `var A [N]int`, `scan N, K`), 1, []string{"K"}},
	}
	for _, tt := range tests {
		p := lower(t, tt.spec)
		var decls []int
		for i, s := range p.Body {
			if _, ok := s.(*Decl); ok {
				decls = append(decls, i)
			}
		}
		at := decls[len(decls)-1-tt.skip]
		var got []string
		for name := range ScannedFirst(p.Body, at) {
			got = append(got, name)
		}
		sort.Strings(got)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}
