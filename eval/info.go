package eval

import (
	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/types"
)

// Analyze type-checks a Scanspec AST as Check does, and returns the types of
// its expressions and variables.
func Analyze(source *ast.Source) (*types.Info, error) {
	info := &types.Info{
		Types:    map[ast.Node]types.Type{},
		Operands: map[ast.Node]types.Type{},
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
		c.info.Types[n] = types.Type{Kind: t.kind, Dims: int(t.dims)}
	}
}

// recordOp notes result as the type of the binary operator node n, and
// operands as the type its operands are converted to, if the compiler is
// collecting types.
func (c *compiler) recordOp(n ast.Node, result, operands typ) {
	if c.info != nil {
		c.info.Types[n] = types.Type{Kind: result.kind, Dims: int(result.dims)}
		c.info.Operands[n] = types.Type{Kind: operands.kind, Dims: int(operands.dims)}
	}
}
