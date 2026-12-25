// Package gen generates code that reads the input a Scanspec describes, in
// each of the languages it supports.
package gen

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/gen/c99"
	"git.furqansoftware.net/toph/scanlib/gen/cpp14"
	"git.furqansoftware.net/toph/scanlib/gen/go1"
	"git.furqansoftware.net/toph/scanlib/gen/internal/errs"
	"git.furqansoftware.net/toph/scanlib/gen/java8"
	"git.furqansoftware.net/toph/scanlib/gen/js"
	"git.furqansoftware.net/toph/scanlib/gen/py3"
)

// ErrUnsupported is the base error for a Scanspec that uses something a
// language can't read.
var ErrUnsupported = errs.ErrUnsupported

// ErrUnsupportedType wraps ErrUnsupported for a type that a language can't
// read or represent.
var ErrUnsupportedType = errs.ErrUnsupportedType

// ErrUnsupportedFunction wraps ErrUnsupported for a function that a language
// has no counterpart of.
var ErrUnsupportedFunction = errs.ErrUnsupportedFunction

// ErrUnknownLanguage is returned by Generate for a language that is not one
// of Languages.
var ErrUnknownLanguage = errors.New("unknown language")

var generators = map[string]func(*ast.Source) ([]byte, error){
	"c99":      c99.Generate,
	"cpp14":    cpp14.Generate,
	"d8":       js.D8,
	"go1":      go1.Generate,
	"java8":    java8.Generate,
	"nodejs10": js.Node,
	"py3":      py3.Generate,
}

// Languages returns the keys of the languages that Generate can generate
// code in, sorted.
func Languages() []string {
	keys := make([]string, 0, len(generators))
	for key := range generators {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// Generate generates code in the language with the given key that reads the
// input source describes.
//
// It returns an error wrapping ErrUnknownLanguage if language is not one of
// Languages, an error wrapping ErrUnsupported if the language can't read
// what source describes, and the error of source if it doesn't type-check.
func Generate(language string, source *ast.Source) ([]byte, error) {
	generate, ok := generators[language]
	if !ok {
		return nil, fmt.Errorf("%w %q (want one of %s)", ErrUnknownLanguage, language, strings.Join(Languages(), ", "))
	}
	return generate(source)
}
