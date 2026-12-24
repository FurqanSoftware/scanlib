package eval

import (
	"math"
	"strings"
)

// kind identifies the element of a static type.
type kind uint8

const (
	kindInvalid kind = iota
	kindBool
	kindInt
	kindInt64
	kindFloat32
	kindFloat64
	kindString
	kindUntypedInt
	kindUntypedFloat
)

var kindNames = [...]string{
	kindInvalid:      "invalid",
	kindBool:         "bool",
	kindInt:          "int",
	kindInt64:        "int64",
	kindFloat32:      "float32",
	kindFloat64:      "float64",
	kindString:       "string",
	kindUntypedInt:   "untyped int",
	kindUntypedFloat: "untyped float",
}

// typ is the static type of a variable or an expression. With dims above
// zero, it is an array of that many dimensions whose innermost elements are of
// the given kind.
type typ struct {
	kind kind
	dims uint8
}

var (
	typBool         = typ{kind: kindBool}
	typInt          = typ{kind: kindInt}
	typInt64        = typ{kind: kindInt64}
	typFloat32      = typ{kind: kindFloat32}
	typFloat64      = typ{kind: kindFloat64}
	typString       = typ{kind: kindString}
	typUntypedInt   = typ{kind: kindUntypedInt}
	typUntypedFloat = typ{kind: kindUntypedFloat}
)

// basicTypes maps Scanspec type names to their static types.
var basicTypes = map[string]typ{
	"bool":    typBool,
	"int":     typInt,
	"int64":   typInt64,
	"float32": typFloat32,
	"float64": typFloat64,
	"string":  typString,
}

// maxDims is the most dimensions an array type can have.
const maxDims = math.MaxUint8

// arrayOf returns the type of an array with elements of type t, which has one
// dimension more than t.
func arrayOf(t typ) typ {
	return typ{kind: t.kind, dims: t.dims + 1}
}

// isArray reports whether t is an array type.
func (t typ) isArray() bool {
	return t.dims > 0
}

// elem returns the element type of the array type t, which has one dimension
// less than t.
func (t typ) elem() typ {
	return typ{kind: t.kind, dims: t.dims - 1}
}

func (t typ) String() string {
	return strings.Repeat("[]", int(t.dims)) + kindNames[t.kind]
}

// isInteger reports whether t is an integer type or an untyped integer
// constant.
func (t typ) isInteger() bool {
	if t.isArray() {
		return false
	}
	switch t.kind {
	case kindInt, kindInt64, kindUntypedInt:
		return true
	}
	return false
}

// isFloat reports whether t is a float type or an untyped float constant.
func (t typ) isFloat() bool {
	if t.isArray() {
		return false
	}
	switch t.kind {
	case kindFloat32, kindFloat64, kindUntypedFloat:
		return true
	}
	return false
}

// isNumeric reports whether t is an integer or a float.
func (t typ) isNumeric() bool {
	return t.isInteger() || t.isFloat()
}

// isUntyped reports whether t is the type of an untyped constant.
func (t typ) isUntyped() bool {
	return !t.isArray() && (t.kind == kindUntypedInt || t.kind == kindUntypedFloat)
}

// rank orders the typed numeric kinds from narrowest to widest.
func (t typ) rank() int {
	switch t.kind {
	case kindInt:
		return 1
	case kindInt64:
		return 2
	case kindFloat32:
		return 3
	case kindFloat64:
		return 4
	}
	return 0
}

// unify returns the type that the operands of a binary operator are converted
// to, given their types a and b. It reports false if the types can't be
// combined.
//
// Two untyped constants stay untyped. An untyped constant takes the type of a
// typed numeric operand, except that an untyped float next to an integer makes
// both float64. Two typed numeric operands take the wider of their types.
// Other types combine only with themselves, and arrays don't combine at all.
func unify(a, b typ) (typ, bool) {
	if a.isArray() || b.isArray() {
		return typ{}, false
	}
	if !a.isNumeric() || !b.isNumeric() {
		if a == b && a.kind != kindInvalid {
			return a, true
		}
		return typ{}, false
	}

	switch {
	case a.isUntyped() && b.isUntyped():
		if a.isFloat() || b.isFloat() {
			return typUntypedFloat, true
		}
		return typUntypedInt, true

	case a.isUntyped():
		a, b = b, a
		fallthrough

	case b.isUntyped():
		if b.isFloat() && a.isInteger() {
			return typFloat64, true
		}
		return a, true
	}

	if a.rank() >= b.rank() {
		return a, true
	}
	return b, true
}

// assignable reports whether a value of type from can be assigned to a
// variable, or passed for a parameter, of type to.
//
// Integers convert between int and int64 and to either float type, and floats
// convert between float32 and float64. A float is never accepted where an
// integer is wanted. Other types are assignable only to themselves.
func assignable(to, from typ) bool {
	if to.isUntyped() || to.kind == kindInvalid || from.kind == kindInvalid {
		return false
	}
	if to == from {
		return true
	}
	if to.isArray() || from.isArray() {
		return false
	}
	switch {
	case to.isInteger():
		return from.isInteger()
	case to.isFloat():
		return from.isNumeric()
	}
	return false
}

// defaultType returns the type an expression of type t takes when nothing
// else decides it. An untyped integer constant with value v becomes an int if
// v fits in 32 bits and an int64 otherwise, and an untyped float constant
// becomes a float64. Other types are returned as they are.
func defaultType(t typ, v int64) typ {
	if t.isArray() {
		return t
	}
	switch t.kind {
	case kindUntypedInt:
		if v < math.MinInt32 || v > math.MaxInt32 {
			return typInt64
		}
		return typInt
	case kindUntypedFloat:
		return typFloat64
	}
	return t
}

// storage identifies which group of slots holds the values of a type.
type storage uint8

const (
	storageInt storage = iota
	storageFloat
	storageString
	storageBool
	storageArray

	numStorages
)

// storage returns the group of slots that holds values of type t. Both
// integer types share the int slots, and both float types the float slots.
func (t typ) storage() storage {
	if t.isArray() {
		return storageArray
	}
	switch t.kind {
	case kindInt, kindInt64:
		return storageInt
	case kindFloat32, kindFloat64:
		return storageFloat
	case kindString:
		return storageString
	case kindBool:
		return storageBool
	}
	panic("no storage for " + t.String())
}
