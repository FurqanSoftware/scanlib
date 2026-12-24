package eval

import "cmp"

func init() {
	builtins["arrays.sorted"] = overload(
		builtin1(intsParam, boolResult, arraysSorted[int]),
		builtin1(int64sParam, boolResult, arraysSorted[int64]),
		builtin1(float32sParam, boolResult, arraysSorted[float32]),
		builtin1(float64sParam, boolResult, arraysSorted[float64]),
		builtin1(stringsParam, boolResult, arraysSorted[string]),
	)
	builtins["arrays.distinct"] = overload(
		builtin1(intsParam, boolResult, arraysDistinct[int]),
		builtin1(int64sParam, boolResult, arraysDistinct[int64]),
		builtin1(float32sParam, boolResult, arraysDistinct[float32]),
		builtin1(float64sParam, boolResult, arraysDistinct[float64]),
		builtin1(stringsParam, boolResult, arraysDistinct[string]),
	)
	builtins["arrays.permutation"] = builtin2(intParam, intsParam, boolResult, arraysPermutation)
	builtins["arrays.range"] = overload(
		builtin3(intsParam, intParam, intParam, boolResult, arraysIntRange[int]),
		builtin3(int64sParam, intParam, intParam, boolResult, arraysIntRange[int64]),
		builtin3(float32sParam, floatParam, floatParam, boolResult, func(a []float32, lo, hi float64) bool {
			return arraysRange(a, float32(lo), float32(hi))
		}),
		builtin3(float64sParam, floatParam, floatParam, boolResult, arraysRange[float64]),
	)

	Functions["arrays.sorted"] = func(args ...interface{}) (interface{}, error) {
		if len(args) != 1 {
			return nil, ErrInvalidArgument{}
		}
		switch a := args[0].(type) {
		case []int:
			return arraysSorted(a), nil
		case []int64:
			return arraysSorted(a), nil
		case []float32:
			return arraysSorted(a), nil
		case []float64:
			return arraysSorted(a), nil
		case []string:
			return arraysSorted(a), nil
		}
		return nil, ErrInvalidArgument{}
	}
	Functions["arrays.distinct"] = func(args ...interface{}) (interface{}, error) {
		if len(args) != 1 {
			return nil, ErrInvalidArgument{}
		}
		switch a := args[0].(type) {
		case []int:
			return arraysDistinct(a), nil
		case []int64:
			return arraysDistinct(a), nil
		case []float32:
			return arraysDistinct(a), nil
		case []float64:
			return arraysDistinct(a), nil
		case []string:
			return arraysDistinct(a), nil
		}
		return nil, ErrInvalidArgument{}
	}
	Functions["arrays.permutation"] = func(args ...interface{}) (interface{}, error) {
		if len(args) != 2 {
			return nil, ErrInvalidArgument{}
		}
		n, ok := toInt64(args[0])
		if !ok {
			return nil, ErrInvalidArgument{}
		}
		a, ok := args[1].([]int)
		if !ok {
			return nil, ErrInvalidArgument{}
		}
		return arraysPermutation(n, a), nil
	}
	Functions["arrays.range"] = func(args ...interface{}) (interface{}, error) {
		if len(args) != 3 {
			return nil, ErrInvalidArgument{}
		}
		switch a := args[0].(type) {
		case []int:
			lo, lok := toInt64(args[1])
			hi, hok := toInt64(args[2])
			if lok && hok {
				return arraysIntRange(a, lo, hi), nil
			}
		case []int64:
			lo, lok := toInt64(args[1])
			hi, hok := toInt64(args[2])
			if lok && hok {
				return arraysIntRange(a, lo, hi), nil
			}
		case []float32:
			lo, lok := toFloat32(args[1])
			hi, hok := toFloat32(args[2])
			if lok && hok {
				return arraysRange(a, lo, hi), nil
			}
		case []float64:
			lo, lok := toFloat64(args[1])
			hi, hok := toFloat64(args[2])
			if lok && hok {
				return arraysRange(a, lo, hi), nil
			}
		}
		return nil, ErrInvalidArgument{}
	}
}

// arraysSorted returns true if a is sorted in non-decreasing order.
func arraysSorted[T cmp.Ordered](a []T) bool {
	for i := 1; i < len(a); i++ {
		if a[i] < a[i-1] {
			return false
		}
	}
	return true
}

// arraysDistinct returns true if all elements of a are unique.
func arraysDistinct[T comparable](a []T) bool {
	seen := make(map[T]bool, len(a))
	for _, v := range a {
		if seen[v] {
			return false
		}
		seen[v] = true
	}
	return true
}

// arraysPermutation returns true if a is a permutation of 1..n.
func arraysPermutation(n int64, a []int) bool {
	if int64(len(a)) != n {
		return false
	}
	seen := make([]bool, len(a)+1)
	for _, v := range a {
		if v < 1 || v > len(a) || seen[v] {
			return false
		}
		seen[v] = true
	}
	return true
}

// arraysRange returns true if all elements of a are in [lo, hi].
func arraysRange[T cmp.Ordered](a []T, lo, hi T) bool {
	for _, v := range a {
		if v < lo || v > hi {
			return false
		}
	}
	return true
}

// arraysIntRange returns true if all elements of the integer array a are in
// [lo, hi].
func arraysIntRange[T int | int64](a []T, lo, hi int64) bool {
	for _, v := range a {
		if int64(v) < lo || int64(v) > hi {
			return false
		}
	}
	return true
}
