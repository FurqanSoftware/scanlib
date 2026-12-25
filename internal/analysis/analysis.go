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
