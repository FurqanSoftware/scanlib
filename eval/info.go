package eval

import (
	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/internal/analysis"
	"git.furqansoftware.net/toph/scanlib/types"
)

func init() {
	analysis.Analyze = analyze
}

// analyze type-checks source by compiling it, and returns the first error in
// it. It records the types of the nodes compiled in info, if info is not nil.
func analyze(source *ast.Source, info *types.Info) error {
	c := compiler{scope: newScope(), info: info}
	_, err := c.block(&source.Block)
	return err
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
