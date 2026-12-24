package eval

import (
	"regexp"

	"github.com/alecthomas/participle/v2/lexer"
	"github.com/maypok86/otter/v2"
)

func init() {
	builtins["regexp.match"] = regexpBuiltin(false, boolResult, (*regexp.Regexp).MatchString)
	builtins["regexp.fullmatch"] = regexpBuiltin(true, boolResult, (*regexp.Regexp).MatchString)
	builtins["regexp.count"] = regexpBuiltin(false, intResult(typInt), func(re *regexp.Regexp, s string) int64 {
		return int64(len(re.FindAllStringIndex(s, -1)))
	})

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

// regexpBuiltin returns the builtin for a function that takes a string and a
// pattern, and applies fn to the compiled pattern and the string. The pattern
// is anchored at both ends if full is true. A constant pattern is compiled
// once, when the call is compiled.
func regexpBuiltin[R any](full bool, res result[R], fn func(re *regexp.Regexp, s string) R) builtin {
	return func(pos lexer.Position, args []operand) (operand, error) {
		if len(args) != 2 {
			return operand{}, ErrInvalidArgument{Pos: pos}
		}
		str, ok := stringParam(args[0])
		if !ok {
			return operand{}, ErrInvalidArgument{Pos: pos}
		}
		pattern, ok := stringParam(args[1])
		if !ok {
			return operand{}, ErrInvalidArgument{Pos: pos}
		}

		if args[1].constant {
			re, err := regexpCompile(args[1].cs, full)
			if err != nil {
				return operand{}, ErrInvalidPattern{Pos: pos, Err: err}
			}
			return res(func(s *state) R { return fn(re, str(s)) }), nil
		}

		return res(func(s *state) R {
			re, err := regexpCompile(pattern(s), full)
			if err != nil {
				panic(ErrInvalidPattern{Pos: pos, Err: err})
			}
			return fn(re, str(s))
		}), nil
	}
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
