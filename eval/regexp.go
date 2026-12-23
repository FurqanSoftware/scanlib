package eval

import (
	"regexp"

	"github.com/maypok86/otter/v2"
)

func init() {
	Functions["regexp.match"] = regexpMatch
	Functions["regexp.fullmatch"] = regexpFullmatch
	Functions["regexp.count"] = regexpCount
}

type regexpCacheKey struct {
	pattern string
	full    bool
}

// regexpCache holds up to 256 compiled patterns.
var regexpCache = otter.Must(&otter.Options[regexpCacheKey, *regexp.Regexp]{
	MaximumSize: 256,
})

// regexpCompile returns the compiled form of pattern, anchored at both ends if
// full is true, reusing previously compiled patterns.
func regexpCompile(pattern string, full bool) (*regexp.Regexp, error) {
	key := regexpCacheKey{pattern: pattern, full: full}
	if re, ok := regexpCache.GetIfPresent(key); ok {
		return re, nil
	}

	expr := pattern
	if full {
		expr = "^(?:" + pattern + ")$"
	}
	re, err := regexp.Compile(expr)
	if err != nil {
		return nil, err
	}
	regexpCache.Set(key, re)
	return re, nil
}

// regexpMatch returns true if s matches the regular expression pattern.
func regexpMatch(args ...interface{}) (interface{}, error) {
	if len(args) != 2 {
		return nil, ErrInvalidArgument{}
	}
	s, ok := toString(args[0])
	if !ok {
		return nil, ErrInvalidArgument{}
	}
	pattern, ok := toString(args[1])
	if !ok {
		return nil, ErrInvalidArgument{}
	}
	re, err := regexpCompile(pattern, false)
	if err != nil {
		return nil, err
	}
	return re.MatchString(s), nil
}

// regexpFullmatch returns true if the entire string s matches the pattern.
func regexpFullmatch(args ...interface{}) (interface{}, error) {
	if len(args) != 2 {
		return nil, ErrInvalidArgument{}
	}
	s, ok := toString(args[0])
	if !ok {
		return nil, ErrInvalidArgument{}
	}
	pattern, ok := toString(args[1])
	if !ok {
		return nil, ErrInvalidArgument{}
	}
	re, err := regexpCompile(pattern, true)
	if err != nil {
		return nil, err
	}
	return re.MatchString(s), nil
}

// regexpCount returns the number of non-overlapping matches of pattern in s.
func regexpCount(args ...interface{}) (interface{}, error) {
	if len(args) != 2 {
		return nil, ErrInvalidArgument{}
	}
	s, ok := toString(args[0])
	if !ok {
		return nil, ErrInvalidArgument{}
	}
	pattern, ok := toString(args[1])
	if !ok {
		return nil, ErrInvalidArgument{}
	}
	re, err := regexpCompile(pattern, false)
	if err != nil {
		return nil, err
	}
	return len(re.FindAllStringIndex(s, -1)), nil
}
