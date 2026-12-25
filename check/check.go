// Package check finds the errors in a Scanspec that don't depend on an
// input.
package check

import (
	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/internal/analysis"
	"git.furqansoftware.net/toph/scanlib/types"

	// Package eval provides the type checker.
	_ "git.furqansoftware.net/toph/scanlib/eval"
)

// Check reports the first error in a Scanspec AST that can be found without
// evaluating it against an input: an undefined or redeclared name, an
// undefined function, or an operation, argument, assignment or scan that the
// types involved don't allow. It returns nil if there is none.
//
// The errors are of the types that package eval declares, such as
// eval.ErrUndefined.
func Check(source *ast.Source) error {
	return analysis.Analyze(source, nil)
}

// Analyze type-checks a Scanspec AST as Check does, and returns the types of
// its expressions and variables.
func Analyze(source *ast.Source) (*types.Info, error) {
	info := &types.Info{
		Types:    map[ast.Node]types.Type{},
		Operands: map[ast.Node]types.Type{},
	}
	err := analysis.Analyze(source, info)
	if err != nil {
		return nil, err
	}
	return info, nil
}
