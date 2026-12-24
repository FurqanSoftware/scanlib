package eval

import "git.furqansoftware.net/toph/scanlib/ast"

// Check reports the first error in a Scanspec AST that can be found without
// evaluating it against an input: an undefined or redeclared name, an
// undefined function, or an operation, argument, assignment or scan that the
// types involved don't allow. It returns nil if there is none.
func Check(source *ast.Source) error {
	_, err := compile(source)
	return err
}
