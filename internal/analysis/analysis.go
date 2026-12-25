// Package analysis connects package check to the type checker, which is part
// of the compiler in package eval.
package analysis

import (
	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/types"
)

// Analyze type-checks source and returns the first error in it. It records
// the types it finds in info, if info is not nil. Package eval sets it.
var Analyze func(source *ast.Source, info *types.Info) error

// aliases maps the deprecated names of functions to the names of the functions
// they stand for.
var aliases = map[string]string{
	"pow": "math.pow",
	"re":  "regexp.match",
	"sum": "math.sum",
}

// Canonical returns the name of the function that name refers to.
func Canonical(name string) string {
	if to, ok := aliases[name]; ok {
		return to
	}
	return name
}
