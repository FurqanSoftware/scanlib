// Copyright 2020 Furqan Software Ltd. All rights reserved.

// Package go1 generates Go source code from a Scanspec AST.
package go1

import (
	"bytes"
	"fmt"
	"sort"

	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/gen"
	"git.furqansoftware.net/toph/scanlib/gen/code"
)

// Generator walks a Scanspec AST and emits Go source code.
type Generator struct {
	ctx *Context
}

// Generate generates Go source code from a Scanspec AST.
func Generate(n *ast.Source) ([]byte, error) {
	err := gen.CheckArrays(n)
	if err != nil {
		return nil, err
	}

	ctx := Context{
		types:   map[string]string{},
		imports: map[string]bool{},
		cw:      code.NewWriter("\t"),
	}

	g := Generator{
		ctx: &ctx,
	}

	ctx.cw.Indent(1)
	ast.Walk(&g, n)
	ctx.cw.Indent(-1)

	r := bytes.Buffer{}
	r.WriteString("package main\n")
	r.WriteString("\n")
	imports := []string{}
	for k := range ctx.imports {
		imports = append(imports, k)
	}
	sort.Strings(imports)
	if len(imports) == 1 {
		r.WriteString("import \"" + imports[0] + "\"\n")
		r.WriteString("\n")
	} else if len(imports) > 1 {
		r.WriteString("import (\n")
		for _, imp := range imports {
			r.WriteString("\t\"" + imp + "\"\n")
		}
		r.WriteString(")\n")
		r.WriteString("\n")
	}
	r.WriteString("func main() {\n")
	r.Write(ctx.cw.Bytes())
	r.WriteString("\t\n")
	r.WriteString("}\n")

	return r.Bytes(), nil
}

func (g *Generator) Visit(n ast.Node) (w ast.Visitor) {
	if n == nil {
		return nil
	}

	switch n := n.(type) {
	case *ast.Source, *ast.Block, *ast.Statement:
		return g

	case *ast.CheckStmt, *ast.EOLStmt, *ast.EOFStmt:
		return nil

	case *ast.VarDecl:
		g.varDecl(n)
		return nil

	case *ast.ScanStmt:
		g.scanStmt(n, false)
		return nil

	case *ast.ScanlnStmt:
		g.scanlnStmt(n, false)
		return nil

	case *ast.IfStmt:
		g.ifStmt(n)
		return nil

	case *ast.ForStmt:
		g.forStmt(n)
		return nil

	case *ast.AssignStmt:
		g.assignStmt(n)
		return nil
	}

	panic(fmt.Errorf("unreachable, with %T", n))
}

func (g *Generator) varDecl(n *ast.VarDecl) error {
	g.ctx.cw.Print("var")

	switch {
	case n.VarSpec.Type.TypeName != nil:
		t := ASTType[*n.VarSpec.Type.TypeName]

		for i, x := range n.VarSpec.IdentList {
			g.ctx.types[x] = t

			if i > 0 {
				g.ctx.cw.Printf(",")
			}
			g.ctx.cw.Printf(" %s", x)
		}
		g.ctx.cw.Printf(" %s", t)
		g.ctx.cw.Println()

	case n.VarSpec.Type.TypeLit != nil:
		t := ASTType[*n.VarSpec.Type.TypeLit.ArrayType.ElementType.TypeName]

		for i, x := range n.VarSpec.IdentList {
			g.ctx.types[x] = "array"
			g.ctx.types[x+"[]"] = t

			if i > 0 {
				g.ctx.cw.Printf(",")
			}
			g.ctx.cw.Printf(" %s", x)
		}
		g.ctx.cw.Print(" [")
		err := genExpr(g.ctx, &n.VarSpec.Type.TypeLit.ArrayType.ArrayLength)
		if err != nil {
			return err
		}
		g.ctx.cw.Printf("]%s", t)
		g.ctx.cw.Println()
	}
	return nil
}

func (g *Generator) assignStmt(n *ast.AssignStmt) error {
	g.ctx.cw.Printf("%s", n.Ref.Ident)
	for _, i := range n.Ref.Indices {
		g.ctx.cw.Print("[")
		err := genExpr(g.ctx, &i)
		if err != nil {
			return err
		}
		g.ctx.cw.Print("]")
	}
	g.ctx.cw.Print(" = ")
	err := genExpr(g.ctx, &n.Value)
	if err != nil {
		return err
	}
	g.ctx.cw.Println()
	return nil
}

func (g *Generator) scanStmt(n *ast.ScanStmt, asexpr bool) error {
	g.ctx.imports["fmt"] = true
	g.ctx.cw.Print("fmt.Scan(")
	for i, f := range n.RefList {
		if i > 0 {
			g.ctx.cw.Print(", ")
		}
		g.ctx.cw.Printf("&%s", f.Ident)
		for _, i := range f.Indices {
			g.ctx.cw.Print("[")
			err := genExpr(g.ctx, &i)
			if err != nil {
				return err
			}
			g.ctx.cw.Print("]")
		}
	}
	g.ctx.cw.Print(")")
	if !asexpr {
		g.ctx.cw.Println()
	}
	return nil
}

func (g *Generator) scanlnStmt(n *ast.ScanlnStmt, asexpr bool) error {
	g.ctx.imports["fmt"] = true
	g.ctx.cw.Print("fmt.Scanln(")
	for i, f := range n.RefList {
		if i > 0 {
			g.ctx.cw.Print(", ")
		}
		g.ctx.cw.Printf("&%s", f.Ident)
		for _, i := range f.Indices {
			g.ctx.cw.Print("[")
			err := genExpr(g.ctx, &i)
			if err != nil {
				return err
			}
			g.ctx.cw.Print("]")
		}
	}
	g.ctx.cw.Print(")")
	if !asexpr {
		g.ctx.cw.Println()
	}
	return nil
}

func (g *Generator) ifStmt(n *ast.IfStmt) error {
	for i, n := range n.Branches {
		if i > 0 {
			g.ctx.cw.Print(" else ")
		}
		if n.Condition != nil {
			g.ctx.cw.Print("if ")
			err := genExpr(g.ctx, n.Condition)
			if err != nil {
				return err
			}
			g.ctx.cw.Print(" {")
		} else {
			g.ctx.cw.Print("{")
		}
		g.ctx.cw.Println()
		g.ctx.cw.Indent(1)
		ast.Walk(g, &n.Block)
		g.ctx.cw.Indent(-1)
		g.ctx.cw.Print("}")
	}
	g.ctx.cw.Println()
	return nil
}

func (g *Generator) forStmt(n *ast.ForStmt) error {
	switch {
	case n.Range != nil:
		return g.forRangeStmt(n)
	case n.Scan != nil:
		return g.forScanStmt(n)
	case n.Scanln != nil:
		return g.forScanlnStmt(n)
	}
	panic("unreachable")
}

func (g *Generator) forRangeStmt(n *ast.ForStmt) error {
	g.ctx.cw.Printf("for %s := ", n.Range.Index)
	err := genExpr(g.ctx, &n.Range.Low)
	if err != nil {
		return err
	}
	g.ctx.cw.Printf("; %s < ", n.Range.Index)
	err = genExpr(g.ctx, &n.Range.High)
	if err != nil {
		return err
	}
	g.ctx.cw.Print("; i++ {")
	g.ctx.cw.Println()
	g.ctx.cw.Indent(1)
	ast.Walk(g, &n.Block)
	g.ctx.cw.Indent(-1)
	g.ctx.cw.Print("}")
	g.ctx.cw.Println()
	return nil
}

func (g *Generator) forScanStmt(n *ast.ForStmt) error {
	g.ctx.imports["io"] = true
	g.ctx.cw.Println("for {")
	g.ctx.cw.Indent(1)
	g.ctx.cw.Print("if _, err := ")
	g.scanStmt(n.Scan, true)
	g.ctx.cw.Println("; err == io.EOF {")
	g.ctx.cw.Indent(1)
	g.ctx.cw.Println("break")
	g.ctx.cw.Indent(-1)
	g.ctx.cw.Println("}")
	ast.Walk(g, &n.Block)
	g.ctx.cw.Indent(-1)
	g.ctx.cw.Print("}")
	g.ctx.cw.Println()
	return nil
}

func (g *Generator) forScanlnStmt(n *ast.ForStmt) error {
	g.ctx.imports["io"] = true
	g.ctx.cw.Println("for {")
	g.ctx.cw.Indent(1)
	g.ctx.cw.Print("if _, err := ")
	g.scanlnStmt(n.Scanln, true)
	g.ctx.cw.Println("; err == io.EOF {")
	g.ctx.cw.Indent(1)
	g.ctx.cw.Println("break")
	g.ctx.cw.Indent(-1)
	g.ctx.cw.Println("}")
	ast.Walk(g, &n.Block)
	g.ctx.cw.Indent(-1)
	g.ctx.cw.Print("}")
	g.ctx.cw.Println()
	return nil
}

func genExpr(ctx *Context, n *ast.Expr) error {
	err := genLogicalOr(ctx, n.Left)
	if err != nil {
		return err
	}
	for _, c := range n.Right {
		err := genOpLogicalOr(ctx, c)
		if err != nil {
			return err
		}
	}
	return nil
}

func genLogicalOr(ctx *Context, n *ast.LogicalOr) error {
	err := genLogicalAnd(ctx, n.Left)
	if err != nil {
		return err
	}
	for _, c := range n.Right {
		err := genOpLogicalAnd(ctx, c)
		if err != nil {
			return err
		}
	}
	return nil
}

func genOpLogicalOr(ctx *Context, n *ast.OpLogicalOr) error {
	ctx.cw.Print("||")
	return genLogicalOr(ctx, n.LogicalOr)
}

func genLogicalAnd(ctx *Context, n *ast.LogicalAnd) error {
	err := genRelative(ctx, n.Left)
	if err != nil {
		return err
	}
	for _, c := range n.Right {
		err := genOpRelative(ctx, c)
		if err != nil {
			return err
		}
	}
	return nil
}

func genOpLogicalAnd(ctx *Context, n *ast.OpLogicalAnd) error {
	ctx.cw.Print("&&")
	return genLogicalAnd(ctx, n.LogicalAnd)
}

func genRelative(ctx *Context, n *ast.Relative) error {
	err := genAddition(ctx, n.Left)
	if err != nil {
		return err
	}
	for _, c := range n.Right {
		err := genOpAddition(ctx, c)
		if err != nil {
			return err
		}
	}
	return nil
}

func genOpRelative(ctx *Context, n *ast.OpRelative) error {
	ctx.cw.Print(string(n.Operator))
	return genRelative(ctx, n.Relative)
}

func genAddition(ctx *Context, n *ast.Addition) error {
	err := genMultiplication(ctx, n.Left)
	if err != nil {
		return err
	}
	for _, c := range n.Right {
		err := genOpMultiplication(ctx, c)
		if err != nil {
			return err
		}
	}
	return nil
}

func genOpAddition(ctx *Context, n *ast.OpAddition) error {
	ctx.cw.Print(string(n.Operator))
	return genAddition(ctx, n.Addition)
}

func genMultiplication(ctx *Context, n *ast.Multiplication) error {
	if n.Exponent != nil {
		ctx.imports["math"] = true
		ctx.cw.Print("math.Pow(float64(")
		err := genUnary(ctx, n.Unary)
		if err != nil {
			return err
		}
		ctx.cw.Print("), float64(")
		err = genPrimary(ctx, n.Exponent)
		if err != nil {
			return err
		}
		ctx.cw.Print("))")
		return nil
	}
	return genUnary(ctx, n.Unary)
}

func genOpMultiplication(ctx *Context, n *ast.OpMultiplication) error {
	ctx.cw.Print(string(n.Operator))
	return genMultiplication(ctx, n.Factor)
}

func genUnary(ctx *Context, n *ast.Unary) error {
	switch {
	case n.Value != nil:
		return genPrimary(ctx, n.Value)

	case n.Negated != nil:
		ctx.cw.Print("-")
		return genPrimary(ctx, n.Negated)
	}
	panic("unreachable")
}

func genPrimary(ctx *Context, n *ast.Primary) error {
	switch {
	case n.ModuleCallExpr != nil:
		return genModuleCallExpr(ctx, n.ModuleCallExpr)

	case n.CallExpr != nil:
		return fmt.Errorf("%w: %s", gen.ErrUnsupportedFunction, n.CallExpr.Ident)

	case n.Variable != nil:
		ctx.cw.Print(n.Variable.Ident)
		for _, i := range n.Variable.Indices {
			ctx.cw.Print("[")
			err := genExpr(ctx, &i)
			if err != nil {
				return err
			}
			ctx.cw.Print("]")
		}
		return nil

	case n.BasicLit != nil:
		return genBasicLit(ctx, n.BasicLit)

	case n.SubExpr != nil:
		return genExpr(ctx, n.SubExpr)
	}
	panic("unreachable")
}

func genBasicLit(ctx *Context, n *ast.BasicLit) error {
	switch {
	case n.FloatLit != nil:
		ctx.cw.Printf("%f", *n.FloatLit)
		return nil

	case n.IntLit != nil:
		ctx.cw.Printf("%d", *n.IntLit)
		return nil

	case n.StringLit != nil:
		ctx.cw.Printf("%q", *n.StringLit)
		return nil
	}

	panic("unreachable")
}

var moduleCallExprs = map[string]string{
	"math.min": "min",
	"math.max": "max",
}

func genModuleCallExpr(ctx *Context, n *ast.ModuleCallExpr) error {
	key := n.Module + "." + n.Ident
	name, ok := moduleCallExprs[key]
	if !ok {
		return fmt.Errorf("%w: %s", gen.ErrUnsupportedFunction, key)
	}
	ctx.cw.Print(name + "(")
	for i := range n.Args {
		if i > 0 {
			ctx.cw.Print(", ")
		}
		if err := genExpr(ctx, &n.Args[i]); err != nil {
			return err
		}
	}
	ctx.cw.Print(")")
	return nil
}
