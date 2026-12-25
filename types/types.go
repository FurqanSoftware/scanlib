// Package types declares the types of the variables and expressions of a
// Scanspec.
package types

import (
	"strings"

	"git.furqansoftware.net/toph/scanlib/ast"
)

// Kind identifies a basic type, or the type of an untyped constant.
type Kind uint8

const (
	Invalid Kind = iota
	Bool
	Int
	Int64
	Float32
	Float64
	String
	UntypedInt
	UntypedFloat
)

var kindNames = [...]string{
	Invalid:      "invalid",
	Bool:         "bool",
	Int:          "int",
	Int64:        "int64",
	Float32:      "float32",
	Float64:      "float64",
	String:       "string",
	UntypedInt:   "untyped int",
	UntypedFloat: "untyped float",
}

func (k Kind) String() string {
	if int(k) >= len(kindNames) {
		return kindNames[Invalid]
	}
	return kindNames[k]
}

// Type is the type of a variable or an expression in a Scanspec. With Dims
// above zero, it is an array of that many dimensions whose innermost elements
// are of the given kind.
type Type struct {
	Kind Kind
	Dims int
}

func (t Type) String() string {
	return strings.Repeat("[]", t.Dims) + t.Kind.String()
}

// Info holds the types found in a Scanspec, keyed by AST node.
type Info struct {
	// Types holds the type of each expression node, from *ast.Expr down to
	// *ast.Primary. The node of a binary operator, such as *ast.OpAddition,
	// has the type of the result of applying it to everything on its left.
	//
	// It also holds the type that an *ast.Reference in a scan, scanln or
	// assignment statement refers to, the type of the variables of an
	// *ast.VarDecl, and the type of the index of an *ast.RangeClause.
	Types map[ast.Node]Type

	// Operands holds the type that both operands of a binary operator are
	// converted to before it is applied, keyed by the node of the operator.
	// The exponent operator is keyed by its *ast.Multiplication. Two untyped
	// constants are not converted and have the type of an untyped constant.
	Operands map[ast.Node]Type
}
