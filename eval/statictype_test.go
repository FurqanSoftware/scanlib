package eval

import (
	"math"
	"testing"
)

func TestUnify(t *testing.T) {
	tests := []struct {
		a, b typ
		want typ
		ok   bool
	}{
		// Untyped constants stay untyped.
		{typUntypedInt, typUntypedInt, typUntypedInt, true},
		{typUntypedInt, typUntypedFloat, typUntypedFloat, true},
		{typUntypedFloat, typUntypedFloat, typUntypedFloat, true},

		// An untyped constant takes the type of the typed operand.
		{typInt, typUntypedInt, typInt, true},
		{typInt64, typUntypedInt, typInt64, true},
		{typFloat32, typUntypedInt, typFloat32, true},
		{typFloat64, typUntypedInt, typFloat64, true},
		{typFloat32, typUntypedFloat, typFloat32, true},
		{typFloat64, typUntypedFloat, typFloat64, true},

		// An untyped float widens an integer operand.
		{typInt, typUntypedFloat, typFloat64, true},
		{typInt64, typUntypedFloat, typFloat64, true},

		// Typed operands widen.
		{typInt, typInt, typInt, true},
		{typInt, typInt64, typInt64, true},
		{typInt, typFloat32, typFloat32, true},
		{typInt, typFloat64, typFloat64, true},
		{typInt64, typFloat32, typFloat32, true},
		{typInt64, typFloat64, typFloat64, true},
		{typFloat32, typFloat64, typFloat64, true},

		// Other types combine only with themselves.
		{typBool, typBool, typBool, true},
		{typString, typString, typString, true},
		{typBool, typString, typ{}, false},
		{typBool, typInt, typ{}, false},
		{typString, typInt, typ{}, false},
		{typString, typUntypedInt, typ{}, false},
		{typBool, typUntypedFloat, typ{}, false},

		// Arrays don't combine.
		{arrayOf(typInt), arrayOf(typInt), typ{}, false},
		{arrayOf(typInt), typInt, typ{}, false},
		{arrayOf(typString), typString, typ{}, false},
		{arrayOf(arrayOf(typInt)), arrayOf(arrayOf(typInt)), typ{}, false},
		{arrayOf(arrayOf(typInt)), arrayOf(typInt), typ{}, false},

		{typ{}, typ{}, typ{}, false},
	}
	for _, tt := range tests {
		for _, p := range [][2]typ{{tt.a, tt.b}, {tt.b, tt.a}} {
			got, ok := unify(p[0], p[1])
			if got != tt.want || ok != tt.ok {
				t.Errorf("unify(%s, %s) = %s, %v, want %s, %v", p[0], p[1], got, ok, tt.want, tt.ok)
			}
		}
	}
}

func TestAssignable(t *testing.T) {
	tests := []struct {
		to, from typ
		want     bool
	}{
		{typInt, typInt, true},
		{typInt, typInt64, true},
		{typInt64, typInt, true},
		{typInt, typUntypedInt, true},
		{typInt64, typUntypedInt, true},

		{typFloat32, typInt, true},
		{typFloat64, typInt64, true},
		{typFloat32, typFloat64, true},
		{typFloat64, typFloat32, true},
		{typFloat32, typUntypedInt, true},
		{typFloat64, typUntypedFloat, true},

		// A float is never accepted where an integer is wanted.
		{typInt, typFloat32, false},
		{typInt, typFloat64, false},
		{typInt64, typFloat64, false},
		{typInt, typUntypedFloat, false},
		{typInt64, typUntypedFloat, false},

		{typString, typString, true},
		{typBool, typBool, true},
		{typString, typInt, false},
		{typInt, typString, false},
		{typBool, typInt, false},
		{typInt, typBool, false},
		{typString, typUntypedInt, false},
		{typBool, typUntypedInt, false},

		// Arrays must match exactly.
		{arrayOf(typInt), arrayOf(typInt), true},
		{arrayOf(typInt), arrayOf(typInt64), false},
		{arrayOf(typFloat64), arrayOf(typInt), false},
		{arrayOf(typInt), typInt, false},
		{typInt, arrayOf(typInt), false},
		{arrayOf(arrayOf(typInt)), arrayOf(arrayOf(typInt)), true},
		{arrayOf(arrayOf(typInt)), arrayOf(typInt), false},
		{arrayOf(typInt), arrayOf(arrayOf(typInt)), false},
		{arrayOf(arrayOf(typInt)).elem(), arrayOf(typInt), true},

		// Nothing is assigned to an untyped constant or an invalid type.
		{typUntypedInt, typInt, false},
		{typUntypedInt, typUntypedInt, false},
		{typ{}, typ{}, false},
	}
	for _, tt := range tests {
		got := assignable(tt.to, tt.from)
		if got != tt.want {
			t.Errorf("assignable(%s, %s) = %v, want %v", tt.to, tt.from, got, tt.want)
		}
	}
}

func TestDefaultType(t *testing.T) {
	tests := []struct {
		t    typ
		v    int64
		want typ
	}{
		{typUntypedInt, 0, typInt},
		{typUntypedInt, math.MaxInt32, typInt},
		{typUntypedInt, math.MinInt32, typInt},
		{typUntypedInt, math.MaxInt32 + 1, typInt64},
		{typUntypedInt, math.MinInt32 - 1, typInt64},
		{typUntypedInt, 1000000000000000000, typInt64},
		{typUntypedFloat, 0, typFloat64},

		// Typed values keep their type, whatever the value.
		{typInt, math.MaxInt32 + 1, typInt},
		{typFloat32, 0, typFloat32},
		{typString, 0, typString},
		{arrayOf(typInt), 0, arrayOf(typInt)},
	}
	for _, tt := range tests {
		got := defaultType(tt.t, tt.v)
		if got != tt.want {
			t.Errorf("defaultType(%s, %d) = %s, want %s", tt.t, tt.v, got, tt.want)
		}
	}
}

func TestTypString(t *testing.T) {
	tests := []struct {
		t    typ
		want string
	}{
		{typInt, "int"},
		{typFloat32, "float32"},
		{typUntypedFloat, "untyped float"},
		{arrayOf(typString), "[]string"},
		{arrayOf(typInt64).elem(), "int64"},
		{arrayOf(arrayOf(typInt)), "[][]int"},
		{arrayOf(arrayOf(arrayOf(typBool))).elem(), "[][]bool"},
	}
	for _, tt := range tests {
		if got := tt.t.String(); got != tt.want {
			t.Errorf("String() = %q, want %q", got, tt.want)
		}
	}
}
