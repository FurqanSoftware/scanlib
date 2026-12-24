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

	Functions["math.abs"] = mathAbs
	Functions["math.min"] = mathMin
	Functions["math.max"] = mathMax
	Functions["math.sqrt"] = mathSqrt
	Functions["math.log2"] = mathLog2
	Functions["math.ceil"] = mathCeil
	Functions["math.floor"] = mathFloor
	Functions["math.pow"] = mathPow
	Functions["math.sum"] = mathSum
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

// mathAbs returns the absolute value of n.
func mathAbs(args ...interface{}) (interface{}, error) {
	if len(args) != 1 {
		return nil, ErrInvalidArgument{}
	}
	switch n := args[0].(type) {
	case int:
		if n < 0 {
			return -n, nil
		}
		return n, nil
	case int64:
		if n < 0 {
			return -n, nil
		}
		return n, nil
	case float32:
		return float32(math.Abs(float64(n))), nil
	case float64:
		return math.Abs(n), nil
	}
	return nil, ErrInvalidArgument{}
}

// mathMin returns the minimum of a and b.
func mathMin(args ...interface{}) (interface{}, error) {
	if len(args) != 2 {
		return nil, ErrInvalidArgument{}
	}
	switch a := args[0].(type) {
	case int:
		b, ok := toInt(args[1])
		if !ok {
			return nil, ErrInvalidArgument{}
		}
		if a < b {
			return a, nil
		}
		return b, nil
	case int64:
		b, ok := toInt64(args[1])
		if !ok {
			return nil, ErrInvalidArgument{}
		}
		if a < b {
			return a, nil
		}
		return b, nil
	case float64:
		b, ok := toFloat64(args[1])
		if !ok {
			return nil, ErrInvalidArgument{}
		}
		return math.Min(a, b), nil
	}
	return nil, ErrInvalidArgument{}
}

// mathMax returns the maximum of a and b.
func mathMax(args ...interface{}) (interface{}, error) {
	if len(args) != 2 {
		return nil, ErrInvalidArgument{}
	}
	switch a := args[0].(type) {
	case int:
		b, ok := toInt(args[1])
		if !ok {
			return nil, ErrInvalidArgument{}
		}
		if a > b {
			return a, nil
		}
		return b, nil
	case int64:
		b, ok := toInt64(args[1])
		if !ok {
			return nil, ErrInvalidArgument{}
		}
		if a > b {
			return a, nil
		}
		return b, nil
	case float64:
		b, ok := toFloat64(args[1])
		if !ok {
			return nil, ErrInvalidArgument{}
		}
		return math.Max(a, b), nil
	}
	return nil, ErrInvalidArgument{}
}

// mathSqrt returns the square root of n.
func mathSqrt(args ...interface{}) (interface{}, error) {
	if len(args) != 1 {
		return nil, ErrInvalidArgument{}
	}
	n, ok := toFloat64(args[0])
	if !ok {
		return nil, ErrInvalidArgument{}
	}
	return math.Sqrt(n), nil
}

// mathLog2 returns the base-2 logarithm of n.
func mathLog2(args ...interface{}) (interface{}, error) {
	if len(args) != 1 {
		return nil, ErrInvalidArgument{}
	}
	n, ok := toFloat64(args[0])
	if !ok {
		return nil, ErrInvalidArgument{}
	}
	return math.Log2(n), nil
}

// mathCeil returns the smallest integer not less than n.
func mathCeil(args ...interface{}) (interface{}, error) {
	if len(args) != 1 {
		return nil, ErrInvalidArgument{}
	}
	n, ok := toFloat64(args[0])
	if !ok {
		return nil, ErrInvalidArgument{}
	}
	return math.Ceil(n), nil
}

// mathFloor returns the largest integer not greater than n.
func mathFloor(args ...interface{}) (interface{}, error) {
	if len(args) != 1 {
		return nil, ErrInvalidArgument{}
	}
	n, ok := toFloat64(args[0])
	if !ok {
		return nil, ErrInvalidArgument{}
	}
	return math.Floor(n), nil
}

// mathPow returns n raised to the power of e.
func mathPow(args ...interface{}) (interface{}, error) {
	if len(args) != 2 {
		return nil, ErrInvalidArgument{}
	}
	switch n := args[0].(type) {
	case int:
		exp, ok := toInt(args[1])
		if !ok {
			return nil, ErrInvalidArgument{}
		}
		if exp >= 0 {
			return powInt(n, exp), nil
		}
	case int64:
		exp, ok := toInt64(args[1])
		if !ok {
			return nil, ErrInvalidArgument{}
		}
		if exp >= 0 {
			return powInt64(n, exp), nil
		}
	}
	n, ok := toFloat64(args[0])
	if !ok {
		return nil, ErrInvalidArgument{}
	}
	exp, ok := toFloat64(args[1])
	if !ok {
		return nil, ErrInvalidArgument{}
	}
	return math.Pow(n, exp), nil
}

// mathSum returns the sum of the arguments.
func mathSum(args ...interface{}) (interface{}, error) {
	return sum(args...)
}

func powInt(n int, exp int) int {
	r := 1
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

func sum(args ...interface{}) (interface{}, error) {
	var r interface{} = 0
	for _, a := range args {
		switch a := a.(type) {
		case int:
			ri, _ := toInt(r)
			r = ri + a

		case int64:
			ri, _ := toInt64(r)
			r = ri + a

		case []int:
			args := []interface{}{}
			for _, v := range a {
				args = append(args, v)
			}
			s, err := sum(args...)
			if err != nil {
				return 0, err
			}
			ri, _ := toInt(r)
			r = ri + s.(int)
		}
	}
	return r, nil
}
