package eval

import (
	"strconv"

	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/internal/analysis"
	"github.com/alecthomas/participle/v2/lexer"
)

// builtin compiles a call to a function, at pos, with the given arguments. It
// returns ErrInvalidArgument if the number or types of the arguments don't
// fit the function.
type builtin func(pos lexer.Position, args []operand) (operand, error)

// builtins maps the names of the functions a spec can call to their
// compilers. Functions in a module are named "module.function".
var builtins = map[string]builtin{
	"len": builtinLen,
	"toInt64": overload(
		builtin1(intParam, intResult(typInt64), func(n int64) int64 { return n }),
		builtin1(stringParam, intResult(typInt64), func(s string) int64 { return parseInt64(s, 10) }),
		builtin2(stringParam, intParam, intResult(typInt64), parseInt64),
	),
}

// call compiles a call to the function called name, or to the function name
// is a deprecated name of, with the arguments exprs.
func (c *compiler) call(pos lexer.Position, name string, exprs []ast.Expr) (operand, error) {
	b, ok := builtins[analysis.Canonical(name)]
	if !ok {
		return operand{}, ErrUndefinedFunction{Pos: pos, Name: name}
	}
	args := make([]operand, len(exprs))
	for k := range exprs {
		o, err := c.expr(&exprs[k])
		if err != nil {
			return operand{}, err
		}
		args[k] = o
	}
	return b(pos, args)
}

// param checks an argument against a parameter that takes a T. It returns the
// closure computing the argument as a T, or false if the argument's type
// doesn't fit the parameter.
type param[T any] func(operand) (func(*state) T, bool)

// intParam accepts any integer.
func intParam(o operand) (func(*state) int64, bool) {
	if !o.typ.isInteger() {
		return nil, false
	}
	return convert(o, typInt64).i, true
}

// floatParam accepts any integer or float.
func floatParam(o operand) (func(*state) float64, bool) {
	if !o.typ.isNumeric() {
		return nil, false
	}
	return convert(o, typFloat64).f, true
}

// stringParam accepts a string.
func stringParam(o operand) (func(*state) string, bool) {
	if o.typ != typString {
		return nil, false
	}
	return o.s, true
}

// intsParam accepts an array of int.
func intsParam(o operand) (func(*state) []int, bool) {
	if o.typ != arrayOf(typInt) {
		return nil, false
	}
	a := o.a
	return func(s *state) []int { return a(s).ints }, true
}

// int64sParam accepts an array of int64.
func int64sParam(o operand) (func(*state) []int64, bool) {
	if o.typ != arrayOf(typInt64) {
		return nil, false
	}
	a := o.a
	return func(s *state) []int64 { return a(s).int64s }, true
}

// float32sParam accepts an array of float32.
func float32sParam(o operand) (func(*state) []float32, bool) {
	if o.typ != arrayOf(typFloat32) {
		return nil, false
	}
	a := o.a
	return func(s *state) []float32 { return a(s).float32s }, true
}

// float64sParam accepts an array of float64.
func float64sParam(o operand) (func(*state) []float64, bool) {
	if o.typ != arrayOf(typFloat64) {
		return nil, false
	}
	a := o.a
	return func(s *state) []float64 { return a(s).float64s }, true
}

// stringsParam accepts an array of string.
func stringsParam(o operand) (func(*state) []string, bool) {
	if o.typ != arrayOf(typString) {
		return nil, false
	}
	a := o.a
	return func(s *state) []string { return a(s).strings }, true
}

// result makes the operand for a call from the closure computing its value.
type result[T any] func(func(*state) T) operand

// intResult returns a result of the integer type t.
func intResult(t typ) result[int64] {
	return func(f func(*state) int64) operand {
		return operand{typ: t, i: f}
	}
}

// floatResult returns a result of the float type t.
func floatResult(t typ) result[float64] {
	return func(f func(*state) float64) operand {
		return operand{typ: t, f: f}
	}
}

// boolResult is a result of type bool.
func boolResult(f func(*state) bool) operand {
	return operand{typ: typBool, b: f}
}

// builtin1 returns the builtin for a function fn of one parameter. fn may
// panic with an error.
func builtin1[A, R any](pa param[A], res result[R], fn func(A) R) builtin {
	return func(pos lexer.Position, args []operand) (operand, error) {
		if len(args) != 1 {
			return operand{}, ErrInvalidArgument{Pos: pos}
		}
		a, ok := pa(args[0])
		if !ok {
			return operand{}, ErrInvalidArgument{Pos: pos}
		}
		return res(func(s *state) R { return fn(a(s)) }), nil
	}
}

// builtin2 returns the builtin for a function fn of two parameters. fn may
// panic with an error.
func builtin2[A, B, R any](pa param[A], pb param[B], res result[R], fn func(A, B) R) builtin {
	return func(pos lexer.Position, args []operand) (operand, error) {
		if len(args) != 2 {
			return operand{}, ErrInvalidArgument{Pos: pos}
		}
		a, ok := pa(args[0])
		if !ok {
			return operand{}, ErrInvalidArgument{Pos: pos}
		}
		b, ok := pb(args[1])
		if !ok {
			return operand{}, ErrInvalidArgument{Pos: pos}
		}
		return res(func(s *state) R { return fn(a(s), b(s)) }), nil
	}
}

// builtin3 returns the builtin for a function fn of three parameters. fn may
// panic with an error.
func builtin3[A, B, C, R any](pa param[A], pb param[B], pc param[C], res result[R], fn func(A, B, C) R) builtin {
	return func(pos lexer.Position, args []operand) (operand, error) {
		if len(args) != 3 {
			return operand{}, ErrInvalidArgument{Pos: pos}
		}
		a, ok := pa(args[0])
		if !ok {
			return operand{}, ErrInvalidArgument{Pos: pos}
		}
		b, ok := pb(args[1])
		if !ok {
			return operand{}, ErrInvalidArgument{Pos: pos}
		}
		c, ok := pc(args[2])
		if !ok {
			return operand{}, ErrInvalidArgument{Pos: pos}
		}
		return res(func(s *state) R { return fn(a(s), b(s), c(s)) }), nil
	}
}

// overload returns a builtin that compiles a call with the first of bs that
// accepts the arguments.
func overload(bs ...builtin) builtin {
	return func(pos lexer.Position, args []operand) (operand, error) {
		for _, b := range bs {
			o, err := b(pos, args)
			if _, ok := err.(ErrInvalidArgument); ok {
				continue
			}
			return o, err
		}
		return operand{}, ErrInvalidArgument{Pos: pos}
	}
}

// builtinLen compiles len, which returns the length of a string in bytes or
// the length of the first dimension of an array.
func builtinLen(pos lexer.Position, args []operand) (operand, error) {
	if len(args) != 1 {
		return operand{}, ErrInvalidArgument{Pos: pos}
	}
	arg := args[0]
	if arg.typ == typString {
		str := arg.s
		return operand{typ: typInt, i: func(s *state) int64 { return int64(len(str(s))) }}, nil
	}
	if !arg.typ.isArray() {
		return operand{}, ErrInvalidArgument{Pos: pos}
	}

	a := arg.a
	o := operand{typ: typInt}
	if arg.typ.dims > 1 {
		o.i = func(s *state) int64 { return int64(a(s).dims[0]) }
		return o, nil
	}
	switch arg.typ.kind {
	case kindBool:
		o.i = func(s *state) int64 { return int64(len(a(s).bools)) }
	case kindInt:
		o.i = func(s *state) int64 { return int64(len(a(s).ints)) }
	case kindInt64:
		o.i = func(s *state) int64 { return int64(len(a(s).int64s)) }
	case kindFloat32:
		o.i = func(s *state) int64 { return int64(len(a(s).float32s)) }
	case kindFloat64:
		o.i = func(s *state) int64 { return int64(len(a(s).float64s)) }
	case kindString:
		o.i = func(s *state) int64 { return int64(len(a(s).strings)) }
	}
	return o, nil
}

// parseInt64 returns the integer that s represents in the given base. It
// panics with the parse error if s is not a valid integer.
func parseInt64(s string, base int64) int64 {
	n, err := strconv.ParseInt(s, int(base), 64)
	if err != nil {
		panic(err)
	}
	return n
}
