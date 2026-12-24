package eval

import "math"

func init() {
	builtins["numbers.prime"] = builtin1(intParam, boolResult, numberPrime)
	builtins["numbers.gcd"] = builtin2(intParam, intParam, intResult(typInt), numberGCD)
	builtins["numbers.lcm"] = builtin2(intParam, intParam, intResult(typInt), numberLCM)
	builtins["numbers.coprime"] = builtin2(intParam, intParam, boolResult, numberCoprime)

	Functions["numbers.prime"] = func(args ...interface{}) (interface{}, error) {
		if len(args) != 1 {
			return nil, ErrInvalidArgument{}
		}
		n, ok := toInt64(args[0])
		if !ok {
			return nil, ErrInvalidArgument{}
		}
		return numberPrime(n), nil
	}
	Functions["numbers.gcd"] = func(args ...interface{}) (interface{}, error) {
		a, b, err := numberArgs(args)
		if err != nil {
			return nil, err
		}
		return int(numberGCD(a, b)), nil
	}
	Functions["numbers.lcm"] = func(args ...interface{}) (interface{}, error) {
		a, b, err := numberArgs(args)
		if err != nil {
			return nil, err
		}
		return int(numberLCM(a, b)), nil
	}
	Functions["numbers.coprime"] = func(args ...interface{}) (interface{}, error) {
		a, b, err := numberArgs(args)
		if err != nil {
			return nil, err
		}
		return numberCoprime(a, b), nil
	}
}

// numberArgs returns the two integers in args.
func numberArgs(args []interface{}) (a, b int64, err error) {
	if len(args) != 2 {
		return 0, 0, ErrInvalidArgument{}
	}
	a, ok := toInt64(args[0])
	if !ok {
		return 0, 0, ErrInvalidArgument{}
	}
	b, ok = toInt64(args[1])
	if !ok {
		return 0, 0, ErrInvalidArgument{}
	}
	return a, b, nil
}

// numberPrime returns true if n is a prime number.
func numberPrime(n int64) bool {
	if n < 2 {
		return false
	}
	if n == 2 {
		return true
	}
	if n%2 == 0 {
		return false
	}
	for i := int64(3); i <= int64(math.Sqrt(float64(n))); i += 2 {
		if n%i == 0 {
			return false
		}
	}
	return true
}

// numberGCD returns the greatest common divisor of a and b.
func numberGCD(a, b int64) int64 {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// numberLCM returns the least common multiple of a and b.
func numberLCM(a, b int64) int64 {
	return a / numberGCD(a, b) * b
}

// numberCoprime returns true if a and b are coprime.
func numberCoprime(a, b int64) bool {
	return numberGCD(a, b) == 1
}
