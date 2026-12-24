package eval

import (
	"math"

	"github.com/alecthomas/participle/v2/lexer"
)

func init() {
	builtins["math.abs"] = builtinAbs
	builtins["math.min"] = builtinMinMax(false)
	builtins["math.max"] = builtinMinMax(true)
	builtins["math.sqrt"] = builtin1(floatParam, floatResult(typFloat64), math.Sqrt)
	builtins["math.log2"] = builtin1(floatParam, floatResult(typFloat64), math.Log2)
	builtins["math.ceil"] = builtin1(floatParam, floatResult(typFloat64), math.Ceil)
	builtins["math.floor"] = builtin1(floatParam, floatResult(typFloat64), math.Floor)
	builtins["math.pow"] = builtinPow
	builtins["math.sum"] = builtinSum
}

// builtinAbs compiles math.abs, which returns the absolute value of a number
// in the number's type.
func builtinAbs(pos lexer.Position, args []operand) (operand, error) {
	if len(args) != 1 || !args[0].typ.isNumeric() {
		return operand{}, ErrInvalidArgument{Pos: pos}
	}
	arg := typed(args[0])
	if arg.typ.isInteger() {
		i := arg.i
		return operand{typ: arg.typ, i: func(s *state) int64 {
			n := i(s)
			if n < 0 {
				return -n
			}
			return n
		}}, nil
	}
	f := arg.f
	return operand{typ: arg.typ, f: func(s *state) float64 { return math.Abs(f(s)) }}, nil
}

// builtinMinMax returns the builtin for math.min, or for math.max if larger
// is true. They return the smaller or larger of two numbers, in the wider of the
// numbers' types.
func builtinMinMax(larger bool) builtin {
	return func(pos lexer.Position, args []operand) (operand, error) {
		if len(args) != 2 {
			return operand{}, ErrInvalidArgument{Pos: pos}
		}
		a, b := args[0], args[1]
		t, ok := unify(a.typ, b.typ)
		if !ok || !t.isNumeric() {
			return operand{}, ErrInvalidArgument{Pos: pos}
		}
		if t.isUntyped() {
			a, b = typed(a), typed(b)
			t, _ = unify(a.typ, b.typ)
		}
		a, b = convert(a, t), convert(b, t)

		if t.isInteger() {
			ai, bi := a.i, b.i
			if larger {
				return operand{typ: t, i: func(s *state) int64 { return max(ai(s), bi(s)) }}, nil
			}
			return operand{typ: t, i: func(s *state) int64 { return min(ai(s), bi(s)) }}, nil
		}
		af, bf := a.f, b.f
		if larger {
			return operand{typ: t, f: func(s *state) float64 { return math.Max(af(s), bf(s)) }}, nil
		}
		return operand{typ: t, f: func(s *state) float64 { return math.Min(af(s), bf(s)) }}, nil
	}
}

// builtinPow compiles math.pow, which raises a number to a power as the **
// operator does.
func builtinPow(pos lexer.Position, args []operand) (operand, error) {
	if len(args) != 2 {
		return operand{}, ErrInvalidArgument{Pos: pos}
	}
	o, err := power(pos, args[0], args[1])
	if _, ok := err.(ErrInvalidOperation); ok {
		return operand{}, ErrInvalidArgument{Pos: pos}
	}
	return o, err
}

// builtinSum compiles math.sum, which adds up any number of integers and
// arrays of integers. The result is an int64 if any argument is an int64 or
// an array of them, and an int otherwise.
func builtinSum(pos lexer.Position, args []operand) (operand, error) {
	t := typInt
	terms := make([]intExpr, len(args))
	for k, arg := range args {
		switch {
		case arg.typ.isInteger():
			arg = typed(arg)
			terms[k] = arg.i

		case arg.typ == arrayOf(typInt):
			a := arg.a
			terms[k] = func(s *state) int64 {
				var sum int64
				for _, v := range a(s).ints {
					sum += int64(v)
				}
				return sum
			}

		case arg.typ == arrayOf(typInt64):
			a := arg.a
			terms[k] = func(s *state) int64 {
				var sum int64
				for _, v := range a(s).int64s {
					sum += v
				}
				return sum
			}

		default:
			return operand{}, ErrInvalidArgument{Pos: pos}
		}
		if arg.typ.kind == kindInt64 {
			t = typInt64
		}
	}

	if len(terms) == 1 {
		return operand{typ: t, i: terms[0]}, nil
	}
	return operand{typ: t, i: func(s *state) int64 {
		var sum int64
		for _, term := range terms {
			sum += term(s)
		}
		return sum
	}}, nil
}

func powInt64(n int64, exp int64) int64 {
	var r int64 = 1
	for {
		if exp&1 > 0 {
			r *= n
		}
		exp >>= 1
		if exp == 0 {
			break
		}
		n *= n
	}
	return r
}
