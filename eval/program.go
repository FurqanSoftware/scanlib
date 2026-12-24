package eval

import (
	"context"
	"reflect"

	"git.furqansoftware.net/toph/scanlib/ast"
)

// program is a compiled spec. It holds no evaluation state, so it can be
// evaluated any number of times.
type program struct {
	run    stmt
	scope  *scope
	layout layout
}

// compile type-checks source and compiles it into a program. It returns the
// first error found in the spec.
func compile(source *ast.Source) (*program, error) {
	c := compiler{scope: newScope()}
	run, err := c.block(&source.Block)
	if err != nil {
		return nil, err
	}
	return &program{
		run:    run,
		scope:  c.scope,
		layout: *c.scope.layout,
	}, nil
}

// evaluate runs the program against input and returns the values of the
// spec's top-level variables. It stops with the context's error once ctx is
// done.
func (p *program) evaluate(ctx context.Context, input *Input) (values Values, err error) {
	s := newState(&p.layout)
	s.input = input
	s.ctx = ctx
	s.done = ctx.Done()

	defer func() {
		v := recover()
		if v == nil {
			return
		}
		switch v := v.(type) {
		case error:
			err = v
		default:
			panic(v)
		}
	}()

	p.run(s)

	values = Values{}
	for name, sym := range p.scope.symbols {
		values[name] = symbolValue(sym, s)
	}
	return values, nil
}

// symbolValue returns the value that sym has in s: the slice for an array,
// and a pointer to a copy of the value for anything else.
func symbolValue(sym *symbol, s *state) reflect.Value {
	if sym.constant {
		v := sym.value
		return reflect.ValueOf(&v)
	}

	if sym.typ.isArray() {
		a := &s.arrays[sym.slot]
		switch sym.typ.kind {
		case kindBool:
			return reflect.ValueOf(a.bools)
		case kindInt:
			return reflect.ValueOf(a.ints)
		case kindInt64:
			return reflect.ValueOf(a.int64s)
		case kindFloat32:
			return reflect.ValueOf(a.float32s)
		case kindFloat64:
			return reflect.ValueOf(a.float64s)
		case kindString:
			return reflect.ValueOf(a.strings)
		}
	}

	switch sym.typ.kind {
	case kindBool:
		v := s.bools[sym.slot]
		return reflect.ValueOf(&v)
	case kindInt:
		v := int(s.ints[sym.slot])
		return reflect.ValueOf(&v)
	case kindInt64:
		v := s.ints[sym.slot]
		return reflect.ValueOf(&v)
	case kindFloat32:
		v := float32(s.floats[sym.slot])
		return reflect.ValueOf(&v)
	case kindFloat64:
		v := s.floats[sym.slot]
		return reflect.ValueOf(&v)
	case kindString:
		v := s.strings[sym.slot]
		return reflect.ValueOf(&v)
	}
	panic("unreachable")
}
