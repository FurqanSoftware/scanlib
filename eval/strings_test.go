package eval

import (
	"testing"

	"github.com/alecthomas/participle/v2/lexer"
)

func TestStringsDistinct(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{"abc", true},
		{"abca", false},
		{"", true},
		{"a", true},
	}
	for _, tt := range tests {
		got := stringsDistinct(tt.s)
		if got != tt.want {
			t.Errorf("strings.distinct(%q) = %v, want %v", tt.s, got, tt.want)
		}
	}
}

func TestStringsSorted(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{"abc", true},
		{"cba", false},
		{"aab", true},
		{"", true},
		{"a", true},
	}
	for _, tt := range tests {
		got := stringsSorted(tt.s)
		if got != tt.want {
			t.Errorf("strings.sorted(%q) = %v, want %v", tt.s, got, tt.want)
		}
	}
}

func TestStringsPalindrome(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{"racecar", true},
		{"hello", false},
		{"aba", true},
		{"ab", false},
		{"a", true},
		{"", true},
	}
	for _, tt := range tests {
		got := stringsPalindrome(tt.s)
		if got != tt.want {
			t.Errorf("strings.palindrome(%q) = %v, want %v", tt.s, got, tt.want)
		}
	}
}

func TestStringsLowercase(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{"abc", true},
		{"ABC", false},
		{"aBc", false},
		{"abc1", false},
		{"", true},
	}
	for _, tt := range tests {
		got := stringsLowercase(tt.s)
		if got != tt.want {
			t.Errorf("strings.lowercase(%q) = %v, want %v", tt.s, got, tt.want)
		}
	}
}

func TestStringsUppercase(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{"ABC", true},
		{"abc", false},
		{"ABc", false},
		{"AB1", false},
		{"", true},
	}
	for _, tt := range tests {
		got := stringsUppercase(tt.s)
		if got != tt.want {
			t.Errorf("strings.uppercase(%q) = %v, want %v", tt.s, got, tt.want)
		}
	}
}

func TestStringsAlpha(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{"abcXYZ", true},
		{"abc123", false},
		{"abc xyz", false},
		{"", true},
	}
	for _, tt := range tests {
		got := stringsAlpha(tt.s)
		if got != tt.want {
			t.Errorf("strings.alpha(%q) = %v, want %v", tt.s, got, tt.want)
		}
	}
}

func TestStringsDigit(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{"12345", true},
		{"123a5", false},
		{"", true},
	}
	for _, tt := range tests {
		got := stringsDigit(tt.s)
		if got != tt.want {
			t.Errorf("strings.digit(%q) = %v, want %v", tt.s, got, tt.want)
		}
	}
}

func TestStringsAlphanumeric(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{"abc123", true},
		{"abc 123", false},
		{"abc!123", false},
		{"", true},
	}
	for _, tt := range tests {
		got := stringsAlphanumeric(tt.s)
		if got != tt.want {
			t.Errorf("strings.alphanumeric(%q) = %v, want %v", tt.s, got, tt.want)
		}
	}
}

func TestStringsBinary(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{"0101", true},
		{"0102", false},
		{"", true},
	}
	for _, tt := range tests {
		got := stringsBinary(tt.s)
		if got != tt.want {
			t.Errorf("strings.binary(%q) = %v, want %v", tt.s, got, tt.want)
		}
	}
}

func TestStringsContains(t *testing.T) {
	tests := []struct {
		s, sub string
		want   bool
	}{
		{"hello world", "world", true},
		{"hello world", "xyz", false},
		{"abc", "abc", true},
		{"abc", "abcd", false},
		{"", "", true},
	}
	for _, tt := range tests {
		got := stringsContains(tt.s, tt.sub)
		if got != tt.want {
			t.Errorf("strings.contains(%q, %q) = %v, want %v", tt.s, tt.sub, got, tt.want)
		}
	}
}

func TestStringsBuiltins(t *testing.T) {
	// Each call is true for the first string and false for the second.
	tests := []struct {
		call    string
		yes, no string
	}{
		{call: `strings.distinct(S)`, yes: "abc", no: "abca"},
		{call: `strings.sorted(S)`, yes: "aab", no: "cba"},
		{call: `strings.palindrome(S)`, yes: "racecar", no: "hello"},
		{call: `strings.lowercase(S)`, yes: "abc", no: "aBc"},
		{call: `strings.uppercase(S)`, yes: "ABC", no: "AbC"},
		{call: `strings.alpha(S)`, yes: "aBc", no: "ab1"},
		{call: `strings.digit(S)`, yes: "123", no: "12a"},
		{call: `strings.alphanumeric(S)`, yes: "aB1", no: "aB1!"},
		{call: `strings.binary(S)`, yes: "0101", no: "0121"},
		{call: `strings.contains(S, "ell")`, yes: "hello", no: "help"},
		{call: `strings.contains("hello", S)`, yes: "lo", no: "ol"},
	}
	for _, tt := range tests {
		env := newExprEnv(t)
		o, err := env.compile(t, tt.call)
		if err != nil {
			t.Errorf("%s: %v", tt.call, err)
			continue
		}
		if o.typ != typBool {
			t.Errorf("%s: type = %s, want bool", tt.call, o.typ)
			continue
		}
		for s, want := range map[string]bool{tt.yes: true, tt.no: false} {
			env.state.strings[env.scope.lookup("S").slot] = s
			got, err := env.value(o)
			if err != nil || got != want {
				t.Errorf("%s with S = %q: got %v, %v, want %v", tt.call, s, got, err, want)
			}
		}
	}
}

func TestStringsBuiltinsInvalidArguments(t *testing.T) {
	pos := lexer.Position{Filename: "test", Offset: 6, Line: 1, Column: 7}

	names := []string{
		"strings.distinct", "strings.sorted", "strings.palindrome",
		"strings.lowercase", "strings.uppercase", "strings.alpha",
		"strings.digit", "strings.alphanumeric", "strings.binary",
	}
	for _, name := range names {
		for _, args := range []string{``, `N`, `W`, `1`, `S, S`} {
			src := name + "(" + args + ")"
			_, err := newExprEnv(t).compile(t, src)
			if err != (ErrInvalidArgument{Pos: pos}) {
				t.Errorf("%s: err = %#v, want ErrInvalidArgument", src, err)
			}
		}
	}
	for _, args := range []string{``, `S`, `S, N`, `N, S`, `S, S, S`} {
		src := "strings.contains(" + args + ")"
		_, err := newExprEnv(t).compile(t, src)
		if err != (ErrInvalidArgument{Pos: pos}) {
			t.Errorf("%s: err = %#v, want ErrInvalidArgument", src, err)
		}
	}
}
