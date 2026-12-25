package types

import "testing"

func TestTypeString(t *testing.T) {
	tests := []struct {
		t    Type
		want string
	}{
		{Type{Kind: Int}, "int"},
		{Type{Kind: Float32, Dims: 1}, "[]float32"},
		{Type{Kind: String, Dims: 3}, "[][][]string"},
		{Type{Kind: UntypedFloat}, "untyped float"},
		{Type{}, "invalid"},
		{Type{Kind: Kind(200)}, "invalid"},
	}
	for _, tt := range tests {
		if got := tt.t.String(); got != tt.want {
			t.Errorf("%#v: String() = %q, want %q", tt.t, got, tt.want)
		}
	}
}
