package eval

import "github.com/alecthomas/participle/v2/lexer"

// symbol is a name declared in a scope: a variable with a slot, or a
// predeclared constant.
type symbol struct {
	name string
	typ  typ

	// slot is the variable's index among the slots of its type's storage.
	slot int

	// constant is set for predeclared constants, and value holds their
	// value. Constants have no slot.
	constant bool
	value    bool
}

// layout counts the slots allocated in each storage for a spec.
type layout [numStorages]int

// scope is a block's set of declared names. Names that it doesn't declare
// resolve in the enclosing scopes.
type scope struct {
	parent  *scope
	symbols map[string]*symbol
	layout  *layout
}

// newScope returns the scope of a spec's top-level block. It is enclosed by a
// scope that declares the constants true and false, so the spec may shadow
// them.
func newScope() *scope {
	universe := &scope{
		symbols: map[string]*symbol{
			"true":  {name: "true", typ: typBool, constant: true, value: true},
			"false": {name: "false", typ: typBool, constant: true, value: false},
		},
		layout: &layout{},
	}
	return universe.child()
}

// child returns a new scope enclosed by s.
func (s *scope) child() *scope {
	return &scope{
		parent:  s,
		symbols: map[string]*symbol{},
		layout:  s.layout,
	}
}

// lookup returns the symbol that name refers to in s, or nil if the name is
// not declared in s or any enclosing scope.
func (s *scope) lookup(name string) *symbol {
	for ; s != nil; s = s.parent {
		if sym, ok := s.symbols[name]; ok {
			return sym
		}
	}
	return nil
}

// declare adds a variable of type t to s and allocates a slot for it. It
// returns ErrRedeclared if s itself already declares the name.
func (s *scope) declare(pos lexer.Position, name string, t typ) (*symbol, error) {
	if _, ok := s.symbols[name]; ok {
		return nil, ErrRedeclared{Pos: pos, Name: name}
	}
	st := t.storage()
	sym := &symbol{name: name, typ: t, slot: s.layout[st]}
	s.layout[st]++
	s.symbols[name] = sym
	return sym, nil
}
