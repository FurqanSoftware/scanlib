package eval

import (
	"strings"

	"git.furqansoftware.net/toph/scanlib/ast"
)

// Kind identifies a basic type, or the type of an untyped constant.
type Kind uint8

const (
	Invalid      = Kind(kindInvalid)
	Bool         = Kind(kindBool)
	Int          = Kind(kindInt)
	Int64        = Kind(kindInt64)
	Float32      = Kind(kindFloat32)
	Float64      = Kind(kindFloat64)
	String       = Kind(kindString)
	UntypedInt   = Kind(kindUntypedInt)
	UntypedFloat = Kind(kindUntypedFloat)
)

func (k Kind) String() string {
	if int(k) >= len(kindNames) {
		return kindNames[kindInvalid]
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

// Info holds the types that Analyze finds in a Scanspec, keyed by AST node.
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

// Analyze type-checks a Scanspec AST as Check does, and returns the types of
// its expressions and variables.
func Analyze(source *ast.Source) (*Info, error) {
	info := &Info{
		Types:    map[ast.Node]Type{},
		Operands: map[ast.Node]Type{},
	}
	c := compiler{scope: newScope(), info: info}
	_, err := c.block(&source.Block)
	if err != nil {
		return nil, err
	}
	return info, nil
}

// record notes t as the type of n, if the compiler is collecting types.
func (c *compiler) record(n ast.Node, t typ) {
	if c.info != nil {
		c.info.Types[n] = Type{Kind: Kind(t.kind), Dims: int(t.dims)}
	}
}

// recordOp notes result as the type of the binary operator node n, and
// operands as the type its operands are converted to, if the compiler is
// collecting types.
func (c *compiler) recordOp(n ast.Node, result, operands typ) {
	if c.info != nil {
		c.info.Types[n] = Type{Kind: Kind(result.kind), Dims: int(result.dims)}
		c.info.Operands[n] = Type{Kind: Kind(operands.kind), Dims: int(operands.dims)}
	}
}
