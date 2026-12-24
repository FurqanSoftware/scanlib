package eval

import "reflect"

// Values holds the values of variables, keyed by variable name. An array is
// held as a slice of its element type, and any other variable as a pointer to
// its value.
type Values map[string]reflect.Value
