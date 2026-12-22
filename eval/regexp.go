package eval

import (
	"regexp"
	"sync"
)

func init() {
	Functions["regexp.match"] = regexpMatch
	Functions["regexp.fullmatch"] = regexpFullmatch
	Functions["regexp.count"] = regexpCount
}

// regexpCacheSize is the number of compiled patterns regexpCompile keeps
// before it discards them all.
const regexpCacheSize = 256

type regexpCacheKey struct {
	pattern string
	full    bool
}

var (
	regexpCacheMu sync.Mutex
	regexpCache   = map[regexpCacheKey]*regexp.Regexp{}
)

// regexpCompile returns the compiled form of pattern, anchored at both ends if
// full is true, reusing previously compiled patterns.
func regexpCompile(pattern string, full bool) (*regexp.Regexp, error) {
	key := regexpCacheKey{pattern: pattern, full: full}

	regexpCacheMu.Lock()
	re, ok := regexpCache[key]
	regexpCacheMu.Unlock()
	if ok {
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

	regexpCacheMu.Lock()
	if len(regexpCache) >= regexpCacheSize {
		clear(regexpCache)
	}
	regexpCache[key] = re
	regexpCacheMu.Unlock()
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
