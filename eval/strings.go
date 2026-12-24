package eval

func init() {
	predicates := map[string]func(string) bool{
		"strings.distinct":     stringsDistinct,
		"strings.sorted":       stringsSorted,
		"strings.palindrome":   stringsPalindrome,
		"strings.lowercase":    stringsLowercase,
		"strings.uppercase":    stringsUppercase,
		"strings.alpha":        stringsAlpha,
		"strings.digit":        stringsDigit,
		"strings.alphanumeric": stringsAlphanumeric,
		"strings.binary":       stringsBinary,
	}
	for name, fn := range predicates {
		builtins[name] = builtin1(stringParam, boolResult, fn)
		Functions[name] = func(args ...interface{}) (interface{}, error) {
			if len(args) != 1 {
				return nil, ErrInvalidArgument{}
			}
			s, ok := toString(args[0])
			if !ok {
				return nil, ErrInvalidArgument{}
			}
			return fn(s), nil
		}
	}

	builtins["strings.contains"] = builtin2(stringParam, stringParam, boolResult, stringsContains)
	Functions["strings.contains"] = func(args ...interface{}) (interface{}, error) {
		if len(args) != 2 {
			return nil, ErrInvalidArgument{}
		}
		s, ok := toString(args[0])
		if !ok {
			return nil, ErrInvalidArgument{}
		}
		sub, ok := toString(args[1])
		if !ok {
			return nil, ErrInvalidArgument{}
		}
		return stringsContains(s, sub), nil
	}
}

// stringsDistinct returns true if all characters in s are unique.
func stringsDistinct(s string) bool {
	seen := map[rune]bool{}
	for _, r := range s {
		if seen[r] {
			return false
		}
		seen[r] = true
	}
	return true
}

// stringsSorted returns true if s is sorted in non-decreasing order.
func stringsSorted(s string) bool {
	for i := 1; i < len(s); i++ {
		if s[i] < s[i-1] {
			return false
		}
	}
	return true
}

// stringsPalindrome returns true if s is a palindrome.
func stringsPalindrome(s string) bool {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		if r[i] != r[j] {
			return false
		}
	}
	return true
}

// stringsLowercase returns true if s contains only lowercase letters.
func stringsLowercase(s string) bool {
	for _, r := range s {
		if r < 'a' || r > 'z' {
			return false
		}
	}
	return true
}

// stringsUppercase returns true if s contains only uppercase letters.
func stringsUppercase(s string) bool {
	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

// stringsAlpha returns true if s contains only letters.
func stringsAlpha(s string) bool {
	for _, r := range s {
		if !('a' <= r && r <= 'z') && !('A' <= r && r <= 'Z') {
			return false
		}
	}
	return true
}

// stringsDigit returns true if s contains only digits.
func stringsDigit(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// stringsAlphanumeric returns true if s contains only letters and digits.
func stringsAlphanumeric(s string) bool {
	for _, r := range s {
		if !('a' <= r && r <= 'z') && !('A' <= r && r <= 'Z') && !('0' <= r && r <= '9') {
			return false
		}
	}
	return true
}

// stringsBinary returns true if s contains only '0' and '1'.
func stringsBinary(s string) bool {
	for _, r := range s {
		if r != '0' && r != '1' {
			return false
		}
	}
	return true
}

// stringsContains returns true if s contains the substring sub.
func stringsContains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
