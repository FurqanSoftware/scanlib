// Package gen provides shared types and errors for Scanspec code generators.
package gen

import (
	"errors"
	"fmt"

	"git.furqansoftware.net/toph/scanlib/ast"
)

// ErrUnsupported is the base error for unsupported features in a generator.
var ErrUnsupported = errors.New("unsupported")

// ErrUnsupportedType is returned when a generator encounters a Scanspec type
// it cannot represent in the target language.
var ErrUnsupportedType = fmt.Errorf("%w type", ErrUnsupported)

// ErrUnsupportedFunction is returned when a generator encounters a function
// call it cannot represent in the target language.
var ErrUnsupportedFunction = fmt.Errorf("%w function", ErrUnsupported)

// CheckArrays returns ErrUnsupportedType if source declares an array of more
// than one dimension.
func CheckArrays(source *ast.Source) error {
	var err error
	ast.Inspect(source, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Source, *ast.Block, *ast.Statement, *ast.ForStmt, *ast.IfStmt, *ast.IfBranch:
			return err == nil
		case *ast.VarDecl:
			t := n.VarSpec.Type.TypeLit
			if t != nil && t.ArrayType.ElementType.TypeLit != nil {
				err = fmt.Errorf("%w: multi-dimensional array", ErrUnsupportedType)
			}
		}
		return false
	})
	return err
}
