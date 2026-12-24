package eval

import (
	"reflect"
	"testing"
)

func TestNewArray(t *testing.T) {
	tests := []struct {
		kind kind
		n    int
		dims []int
		want array
	}{
		{kindBool, 2, nil, array{bools: []bool{false, false}}},
		{kindInt, 3, nil, array{ints: []int{0, 0, 0}}},
		{kindInt64, 1, nil, array{int64s: []int64{0}}},
		{kindFloat32, 1, nil, array{float32s: []float32{0}}},
		{kindFloat64, 2, nil, array{float64s: []float64{0, 0}}},
		{kindString, 2, nil, array{strings: []string{"", ""}}},
		{kindInt, 0, nil, array{ints: []int{}}},
		{kindInt, 6, []int{2, 3}, array{ints: []int{0, 0, 0, 0, 0, 0}, dims: []int{2, 3}}},
		{kindString, 0, []int{4, 0}, array{strings: []string{}, dims: []int{4, 0}}},
	}
	for _, tt := range tests {
		got := newArray(tt.kind, tt.n, tt.dims)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("newArray(%s, %d, %v) = %+v, want %+v", kindNames[tt.kind], tt.n, tt.dims, got, tt.want)
		}
	}
}

func TestArraySub(t *testing.T) {
	// A 2 by 3 by 2 array whose elements are their own offsets.
	cube := array{ints: []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}, dims: []int{2, 3, 2}}

	tests := []struct {
		name   string
		a      array
		kind   kind
		n, off int
		want   array
	}{
		{"first index", cube, kindInt, 1, 1, array{ints: []int{6, 7, 8, 9, 10, 11}, dims: []int{3, 2}}},
		{"two indices", cube, kindInt, 2, 4, array{ints: []int{8, 9}}},
		{"first row", cube, kindInt, 2, 0, array{ints: []int{0, 1}}},
		{
			"row of strings",
			array{strings: []string{"a", "b", "c", "d"}, dims: []int{2, 2}}, kindString, 1, 1,
			array{strings: []string{"c", "d"}},
		},
		{
			"row of float64s",
			array{float64s: []float64{1.5, 2.5, 3.5}, dims: []int{3, 1}}, kindFloat64, 1, 2,
			array{float64s: []float64{3.5}},
		},
		{
			"empty row",
			array{bools: []bool{}, dims: []int{3, 0}}, kindBool, 1, 2,
			array{bools: []bool{}},
		},
	}
	for _, tt := range tests {
		got := tt.a.sub(tt.kind, tt.n, tt.off)
		if !reflect.DeepEqual(*got, tt.want) {
			t.Errorf("%s: got %+v, want %+v", tt.name, *got, tt.want)
		}
	}
}

func TestArraySubSharesElements(t *testing.T) {
	a := newArray(kindInt, 6, []int{2, 3})
	row := a.sub(kindInt, 1, 1)
	row.ints[2] = 7
	if a.ints[5] != 7 {
		t.Errorf("a.ints = %v, want the write to the row at offset 5", a.ints)
	}

	// A row can't grow into the row after it.
	first := a.sub(kindInt, 1, 0)
	_ = append(first.ints, 9)
	if a.ints[3] != 0 {
		t.Errorf("a.ints = %v, want the second row untouched by an append to the first", a.ints)
	}
}
