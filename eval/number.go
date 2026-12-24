package eval

import "math"

func init() {
	builtins["numbers.prime"] = builtin1(intParam, boolResult, numberPrime)
	builtins["numbers.gcd"] = builtin2(intParam, intParam, intResult(typInt), numberGCD)
	builtins["numbers.lcm"] = builtin2(intParam, intParam, intResult(typInt), numberLCM)
	builtins["numbers.coprime"] = builtin2(intParam, intParam, boolResult, numberCoprime)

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
