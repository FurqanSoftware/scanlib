package eval

import "context"

// array is the value of an array variable. The field matching the declared
// element type holds the elements, and the other fields are nil.
type array struct {
	bools    []bool
	ints     []int
	int64s   []int64
	float32s []float32
	float64s []float64
	strings  []string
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
