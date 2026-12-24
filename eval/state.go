package eval

import "context"

// array is the value of an array variable. The field matching the declared
// element type holds the elements, and the other fields are nil.
//
// An array of more than one dimension holds its elements in row-major order,
// and dims holds the length of each dimension. dims is nil for an array of one
// dimension, whose length is that of its elements.
type array struct {
	bools    []bool
	ints     []int
	int64s   []int64
	float32s []float32
	float64s []float64
	strings  []string

	dims []int
}

// newArray returns an array of n zero elements of kind k. dims holds the
// lengths of its dimensions, whose product is n, or is nil for an array of
// one dimension.
func newArray(k kind, n int, dims []int) array {
	a := array{dims: dims}
	switch k {
	case kindBool:
		a.bools = make([]bool, n)
	case kindInt:
		a.ints = make([]int, n)
	case kindInt64:
		a.int64s = make([]int64, n)
	case kindFloat32:
		a.float32s = make([]float32, n)
	case kindFloat64:
		a.float64s = make([]float64, n)
	case kindString:
		a.strings = make([]string, n)
	default:
		panic("no array of " + kindNames[k])
	}
	return a
}

// sub returns the array that indexing the first n dimensions of a selects,
// where a holds elements of kind k and has more than n dimensions. off is the
// row-major offset of the indices within those n dimensions. The result
// shares its elements with a.
func (a *array) sub(k kind, n, off int) *array {
	size := 1
	for _, d := range a.dims[n:] {
		size *= d
	}
	lo, hi := off*size, (off+1)*size

	sub := &array{}
	if len(a.dims)-n > 1 {
		sub.dims = a.dims[n:]
	}
	switch k {
	case kindBool:
		sub.bools = a.bools[lo:hi:hi]
	case kindInt:
		sub.ints = a.ints[lo:hi:hi]
	case kindInt64:
		sub.int64s = a.int64s[lo:hi:hi]
	case kindFloat32:
		sub.float32s = a.float32s[lo:hi:hi]
	case kindFloat64:
		sub.float64s = a.float64s[lo:hi:hi]
	case kindString:
		sub.strings = a.strings[lo:hi:hi]
	}
	return sub
}

// state holds the values of a spec's variables during an evaluation. Each
// variable's symbol gives its index into the slice for its type's storage.
type state struct {
	ints    []int64
	floats  []float64
	strings []string
	bools   []bool
	arrays  []array

	input *Input

	// ctx stops the evaluation when it is done. done is its Done channel,
	// which is nil if the context can never be done.
	ctx  context.Context
	done <-chan struct{}
}

// newState returns a state with zeroed slots for the variables counted in l.
func newState(l *layout) *state {
	return &state{
		ints:    make([]int64, l[storageInt]),
		floats:  make([]float64, l[storageFloat]),
		strings: make([]string, l[storageString]),
		bools:   make([]bool, l[storageBool]),
		arrays:  make([]array, l[storageArray]),
	}
}
