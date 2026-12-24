package eval

import (
	"errors"
	"testing"

	"github.com/alecthomas/participle/v2/lexer"
)

func mustDeclare(t *testing.T, s *scope, name string, typ typ) *symbol {
	t.Helper()
	sym, err := s.declare(lexer.Position{}, name, typ)
	if err != nil {
		t.Fatalf("declare %s: %v", name, err)
	}
	return sym
}

func TestScopePredeclared(t *testing.T) {
	s := newScope()
	for name, want := range map[string]bool{"true": true, "false": false} {
		sym := s.lookup(name)
		if sym == nil {
			t.Fatalf("lookup(%q) = nil", name)
		}
		if !sym.constant || sym.typ != typBool || sym.value != want {
			t.Errorf("lookup(%q) = %+v, want bool constant %v", name, *sym, want)
		}
	}

	// The top-level block may shadow a predeclared name.
	sym := mustDeclare(t, s, "true", typInt)
	if got := s.lookup("true"); got != sym {
		t.Errorf("lookup(%q) = %+v, want the shadowing variable", "true", got)
	}
}

func TestScopeLookup(t *testing.T) {
	top := newScope()
	n := mustDeclare(t, top, "N", typInt)

	if got := top.lookup("M"); got != nil {
		t.Errorf("lookup of undeclared name = %+v, want nil", got)
	}

	inner := top.child()
	if got := inner.lookup("N"); got != n {
		t.Errorf("inner lookup(N) = %+v, want the outer variable", got)
	}

	// An inner declaration shadows the outer one only inside its block.
	shadow := mustDeclare(t, inner, "N", typString)
	if got := inner.lookup("N"); got != shadow {
		t.Errorf("inner lookup(N) = %+v, want the shadowing variable", got)
	}
	if got := top.lookup("N"); got != n {
		t.Errorf("outer lookup(N) = %+v, want the outer variable", got)
	}

	// A name declared in a block is not visible outside it, or in a sibling
	// block.
	mustDeclare(t, inner, "x", typInt)
	if got := top.lookup("x"); got != nil {
		t.Errorf("outer lookup(x) = %+v, want nil", got)
	}
	if got := top.child().lookup("x"); got != nil {
		t.Errorf("sibling lookup(x) = %+v, want nil", got)
	}
}

func TestScopeRedeclare(t *testing.T) {
	s := newScope()
	mustDeclare(t, s, "N", typInt)

	pos := lexer.Position{Line: 3, Column: 5}
	for _, typ := range []typ{typInt, typString} {
		_, err := s.declare(pos, "N", typ)
		var rerr ErrRedeclared
		if !errors.As(err, &rerr) {
			t.Fatalf("declare N again as %s: err = %v, want ErrRedeclared", typ, err)
		}
		if rerr.Pos != pos || rerr.Name != "N" {
			t.Errorf("err = %+v, want Pos %v and Name N", rerr, pos)
		}
		if got, want := err.Error(), "3:5: redeclared: N"; got != want {
			t.Errorf("err.Error() = %q, want %q", got, want)
		}
	}

	// A failed declaration allocates no slot.
	if got := mustDeclare(t, s, "M", typInt).slot; got != 1 {
		t.Errorf("slot of M = %d, want 1", got)
	}
}

func TestScopeSlots(t *testing.T) {
	top := newScope()
	inner := top.child()
	sibling := top.child()

	// Slots are numbered per storage across all blocks of a spec, with both
	// integer types sharing one storage and both float types another.
	decls := []struct {
		scope *scope
		name  string
		typ   typ
		slot  int
	}{
		{top, "a", typInt, 0},
		{top, "b", typInt64, 1},
		{top, "s", typString, 0},
		{inner, "a", typInt, 2},
		{inner, "f", typFloat32, 0},
		{sibling, "a", typInt, 3},
		{sibling, "g", typFloat64, 1},
		{sibling, "ok", typBool, 0},
		{top, "A", arrayOf(typInt), 0},
		{inner, "S", arrayOf(typString), 1},
	}
	for _, d := range decls {
		sym := mustDeclare(t, d.scope, d.name, d.typ)
		if sym.slot != d.slot {
			t.Errorf("slot of %s %s = %d, want %d", d.name, d.typ, sym.slot, d.slot)
		}
		if sym.constant {
			t.Errorf("%s is marked constant", d.name)
		}
	}

	want := layout{storageInt: 4, storageFloat: 2, storageString: 1, storageBool: 1, storageArray: 2}
	if *top.layout != want {
		t.Errorf("layout = %v, want %v", *top.layout, want)
	}
}
