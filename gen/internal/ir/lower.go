package ir

import (
	"math"

	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/check"
	"git.furqansoftware.net/toph/scanlib/internal/analysis"
	"git.furqansoftware.net/toph/scanlib/types"
)

// Lower type-checks a Scanspec AST and returns the program that reads its
// input. Check and eof statements have no part in reading and are left out,
// and so are the blocks, if statements and counting loops that do nothing
// without them.
// It returns the error of the Scanspec if it doesn't type-check.
func Lower(source *ast.Source) (*Program, error) {
	info, err := check.Analyze(source)
	if err != nil {
		return nil, err
	}
	l := lowerer{info: info}
	return &Program{Body: l.block(&source.Block)}, nil
}

type lowerer struct {
	info *types.Info
}

func (l *lowerer) block(n *ast.Block) []Stmt {
	stmts := make([]Stmt, 0, len(n.Statements))
	for _, x := range n.Statements {
		switch {
		case x.VarDecl != nil:
			stmts = append(stmts, l.decl(x.VarDecl))
		case x.ScanStmt != nil:
			stmts = append(stmts, &Scan{Targets: l.targets(x.ScanStmt.RefList)})
		case x.ScanlnStmt != nil:
			stmts = append(stmts, &Scanln{Targets: l.targets(x.ScanlnStmt.RefList)})
		case x.EOLStmt != nil:
			stmts = append(stmts, &EOL{})
		case x.AssignStmt != nil:
			t := l.target(&x.AssignStmt.Ref)
			stmts = append(stmts, &Assign{Target: t, Value: convert(l.expr(&x.AssignStmt.Value), t.Type)})
		case x.IfStmt != nil:
			if s := l.ifStmt(x.IfStmt); s != nil {
				stmts = append(stmts, s)
			}
		case x.ForStmt != nil:
			if s := l.forStmt(x.ForStmt); s != nil {
				stmts = append(stmts, s)
			}
		}
	}
	return stmts
}

// body lowers the block of an if statement or a loop. It returns nil if the
// block does nothing but declare variables.
func (l *lowerer) body(n *ast.Block) []Stmt {
	stmts := l.block(n)
	for _, s := range stmts {
		if _, ok := s.(*Decl); !ok {
			return stmts
		}
	}
	return nil
}

func (l *lowerer) decl(n *ast.VarDecl) *Decl {
	d := &Decl{
		Names: n.VarSpec.IdentList,
		Type:  l.info.Types[n],
	}
	for t := &n.VarSpec.Type; t.TypeLit != nil; t = &t.TypeLit.ArrayType.ElementType {
		d.Lengths = append(d.Lengths, l.expr(&t.TypeLit.ArrayType.ArrayLength))
	}
	return d
}

func (l *lowerer) targets(refs []ast.Reference) []Target {
	targets := make([]Target, len(refs))
	for i := range refs {
		targets[i] = l.target(&refs[i])
	}
	return targets
}

func (l *lowerer) target(n *ast.Reference) Target {
	return Target{
		Name:    n.Ident,
		Indices: l.exprs(n.Indices),
		Type:    l.info.Types[n],
	}
}

// ifStmt lowers an if statement, without the branches at its end that do
// nothing. It returns nil if no branch is left.
func (l *lowerer) ifStmt(n *ast.IfStmt) Stmt {
	s := &If{Branches: make([]Branch, len(n.Branches))}
	for i := range n.Branches {
		b := &n.Branches[i]
		if b.Condition != nil {
			s.Branches[i].Cond = l.expr(b.Condition)
		}
		s.Branches[i].Body = l.body(&b.Block)
	}
	for len(s.Branches) > 0 && len(s.Branches[len(s.Branches)-1].Body) == 0 {
		s.Branches = s.Branches[:len(s.Branches)-1]
	}
	if len(s.Branches) == 0 {
		return nil
	}
	return s
}

// forStmt lowers a loop. It returns nil for a counting loop that does
// nothing; a loop that scans reads input even if its body does nothing.
func (l *lowerer) forStmt(n *ast.ForStmt) Stmt {
	body := l.body(&n.Block)
	switch {
	case n.Scan != nil:
		return &ForScan{Targets: l.targets(n.Scan.RefList), Body: body}
	case n.Scanln != nil:
		return &ForScanln{Targets: l.targets(n.Scanln.RefList), Body: body}
	}
	if len(body) == 0 {
		return nil
	}
	index := l.info.Types[n.Range]
	return &ForRange{
		Index: n.Range.Index,
		Low:   convert(l.expr(&n.Range.Low), index),
		High:  convert(l.expr(&n.Range.High), index),
		Body:  body,
	}
}

func (l *lowerer) exprs(xs []ast.Expr) []Expr {
	if len(xs) == 0 {
		return nil
	}
	exprs := make([]Expr, len(xs))
	for i := range xs {
		exprs[i] = l.expr(&xs[i])
	}
	return exprs
}

// The lists of each level of the grammar are applied from left to right, as
// the evaluator does.

func (l *lowerer) expr(n *ast.Expr) Expr {
	x := l.logicalOr(n.Left)
	for _, op := range n.Right {
		x = l.binary("||", x, l.logicalOr(op.LogicalOr), op)
	}
	return x
}

func (l *lowerer) logicalOr(n *ast.LogicalOr) Expr {
	x := l.logicalAnd(n.Left)
	for _, op := range n.Right {
		x = l.binary("&&", x, l.logicalAnd(op.LogicalAnd), op)
	}
	return x
}

func (l *lowerer) logicalAnd(n *ast.LogicalAnd) Expr {
	x := l.relative(n.Left)
	for _, op := range n.Right {
		x = l.binary(string(op.Operator), x, l.relative(op.Relative), op)
	}
	return x
}

func (l *lowerer) relative(n *ast.Relative) Expr {
	x := l.addition(n.Left)
	for _, op := range n.Right {
		x = l.binary(string(op.Operator), x, l.addition(op.Addition), op)
	}
	return x
}

func (l *lowerer) addition(n *ast.Addition) Expr {
	x := l.multiplication(n.Left)
	for _, op := range n.Right {
		x = l.binary(string(op.Operator), x, l.multiplication(op.Factor), op)
	}
	return x
}

func (l *lowerer) multiplication(n *ast.Multiplication) Expr {
	x := l.unary(n.Unary)
	if n.Exponent == nil {
		return x
	}
	exp := l.primary(n.Exponent)
	if v, ok := foldPower(x, exp); ok {
		return &IntLit{Value: v}
	}
	return l.binary("**", x, exp, n)
}

// foldPower returns base raised to exp if both are integer literals and the
// result fits in an int64. Few languages can write an integer power as a
// constant, so a power of literals is lowered to its value.
func foldPower(base, exp Expr) (int64, bool) {
	b, ok := base.(*IntLit)
	if !ok {
		return 0, false
	}
	e, ok := exp.(*IntLit)
	if !ok {
		return 0, false
	}
	v := int64(1)
	for range e.Value {
		if b.Value != 0 && v > math.MaxInt64/b.Value {
			return 0, false
		}
		v *= b.Value
		if v == 0 || v == 1 {
			break
		}
	}
	return v, true
}

func (l *lowerer) unary(n *ast.Unary) Expr {
	if n.Negated == nil {
		return l.primary(n.Value)
	}
	return &Unary{Op: "-", X: l.primary(n.Negated), Typ: l.info.Types[n]}
}

func (l *lowerer) primary(n *ast.Primary) Expr {
	switch {
	case n.BasicLit != nil:
		switch {
		case n.BasicLit.FloatLit != nil:
			return &FloatLit{Value: *n.BasicLit.FloatLit}
		case n.BasicLit.IntLit != nil:
			return &IntLit{Value: *n.BasicLit.IntLit}
		default:
			return &StringLit{Value: *n.BasicLit.StringLit}
		}

	case n.ModuleCallExpr != nil:
		c := n.ModuleCallExpr
		return &Call{Func: c.Module + "." + c.Ident, Args: l.exprs(c.Args), Typ: l.info.Types[n]}

	case n.CallExpr != nil:
		return &Call{Func: analysis.Canonical(n.CallExpr.Ident), Args: l.exprs(n.CallExpr.Args), Typ: l.info.Types[n]}

	case n.Variable != nil:
		v := n.Variable
		if len(v.Indices) == 0 && l.info.Types[n].Kind == types.Bool {
			switch v.Ident {
			case "true":
				return &BoolLit{Value: true}
			case "false":
				return &BoolLit{Value: false}
			}
		}
		return &Var{Name: v.Ident, Indices: l.exprs(v.Indices), Typ: l.info.Types[n]}
	}
	return l.expr(n.SubExpr)
}

// binary returns the application of op to x and y, where node is the AST node
// that the types of the operation are recorded for.
func (l *lowerer) binary(op string, x, y Expr, node ast.Node) Expr {
	operands := l.info.Operands[node]
	return &Binary{
		Op:       op,
		L:        convert(x, operands),
		R:        convert(y, operands),
		Operands: operands,
		Typ:      l.info.Types[node],
	}
}

// convert returns x as a value of type t. It wraps x in a Convert if both
// types are numeric, typed and different. An untyped constant takes the type
// that its place needs without a conversion.
func convert(x Expr, t types.Type) Expr {
	from := x.Type()
	if from == t || !typedNumeric(from) || !typedNumeric(t) {
		return x
	}
	return &Convert{X: x, Typ: t}
}

func typedNumeric(t types.Type) bool {
	if t.Dims > 0 {
		return false
	}
	switch t.Kind {
	case types.Int, types.Int64, types.Float32, types.Float64:
		return true
	}
	return false
}
