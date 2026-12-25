// Copyright 2020 Furqan Software Ltd. All rights reserved.

// Package c99 generates C99 source code from a Scanspec AST.
package c99

import (
	"bytes"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/gen/internal/code"
	"git.furqansoftware.net/toph/scanlib/gen/internal/errs"
	"git.furqansoftware.net/toph/scanlib/gen/internal/ir"
	"git.furqansoftware.net/toph/scanlib/types"
)

// typeNames maps the kinds that C99 code is generated for to their C types.
var typeNames = map[types.Kind]string{
	types.Bool:    "bool",
	types.Int:     "int",
	types.Int64:   "long long",
	types.Float32: "float",
	types.Float64: "double",
}

// scanFormats maps the kinds that scanf can read to their conversions.
var scanFormats = map[types.Kind]string{
	types.Int:     "%d",
	types.Int64:   "%lld",
	types.Float32: "%f",
	types.Float64: "%lf",
}

// reserved holds the keywords of C99 and the names that the generated code
// uses itself.
var reserved = code.Reserved(
	"auto", "break", "case", "char", "const", "continue", "default", "do", "double", "else", "enum", "extern",
	"float", "goto", "inline", "int", "long", "register", "restrict", "return", "short", "signed", "sizeof",
	"static", "struct", "switch", "typedef", "union", "unsigned", "void", "volatile", "while",
	"bool", "true", "false", "main", "scanf", "calloc", "free", "pow", "ipow",
)

// ipow is the definition of the function that the generated code calls for
// an integer raised to an integer power.
const ipow = `long long ipow(long long base, long long exp) {
	long long result = 1;
	for (; exp > 0; exp >>= 1) {
		if (exp & 1) {
			result *= base;
		}
		base *= base;
	}
	return result;
}
`

type generator struct {
	cw       *code.Writer
	dialect  *code.Dialect
	includes map[string]bool
	ipow     bool
}

// Generate generates C99 source code that reads the input a Scanspec
// describes. It returns an error wrapping gen.ErrUnsupported if the
// Scanspec uses strings, reads a bool, or calls a function, and the error of
// the Scanspec if it doesn't type-check.
func Generate(n *ast.Source) ([]byte, error) {
	p, err := ir.Lower(n)
	if err != nil {
		return nil, err
	}

	g := generator{
		cw:       code.NewWriter("\t"),
		includes: map[string]bool{"stdio.h": true},
	}
	g.dialect = &code.Dialect{
		Name: reserved,
		Int: func(v int64) string {
			s := strconv.FormatInt(v, 10)
			if v > 1<<31-1 {
				s += "LL"
			}
			return s
		},
		Power: func(base, exp string, operands types.Type) (string, error) {
			if operands.Kind == types.Float64 {
				g.includes["math.h"] = true
				return "pow(" + base + ", " + exp + ")", nil
			}
			g.ipow = true
			return "ipow(" + base + ", " + exp + ")", nil
		},
	}

	g.cw.Indent(1)
	frees, err := g.stmts(p.Body)
	if err != nil {
		return nil, err
	}
	g.cw.Println()
	g.free(frees)
	g.cw.Println("return 0;")
	g.cw.Indent(-1)

	r := bytes.Buffer{}
	includes := []string{}
	for k := range g.includes {
		includes = append(includes, k)
	}
	sort.Strings(includes)
	for _, inc := range includes {
		r.WriteString("#include <" + inc + ">\n")
	}
	r.WriteString("\n")
	if g.ipow {
		r.WriteString(ipow)
		r.WriteString("\n")
	}
	r.WriteString("int main() {\n")
	r.Write(g.cw.Bytes())
	r.WriteString("}\n")

	return r.Bytes(), nil
}

// stmts writes body, and returns the names of the arrays it allocated, which
// are to be freed where their block ends.
func (g *generator) stmts(body []ir.Stmt) ([]string, error) {
	var arrays []string
	for i, s := range body {
		var err error
		switch s := s.(type) {
		case *ir.Decl:
			if s.Type.Dims > 0 {
				for _, name := range s.Names {
					arrays = append(arrays, g.dialect.VarName(name))
				}
			}
			err = g.decl(s, ir.ScannedFirst(body, i))

		case *ir.Scan:
			var call string
			call, err = g.scanf(s.Targets)
			g.cw.Println(call + ";")

		case *ir.Scanln:
			err = fmt.Errorf("%w: string", errs.ErrUnsupportedType)

		case *ir.EOL:

		case *ir.Assign:
			err = g.assign(s)

		case *ir.If:
			err = g.ifStmt(s)

		case *ir.ForRange:
			err = g.forRange(s)

		case *ir.ForScan:
			var call string
			call, err = g.scanf(s.Targets)
			if err == nil {
				err = g.block(fmt.Sprintf("while (%s == %d) {", call, len(s.Targets)), s.Body)
				g.cw.Println("}")
			}

		case *ir.ForScanln:
			err = fmt.Errorf("%w: string", errs.ErrUnsupportedType)
		}
		if err != nil {
			return nil, err
		}
	}
	return arrays, nil
}

// block writes head, then body indented with the arrays it allocated freed
// at its end. The caller closes the block.
func (g *generator) block(head string, body []ir.Stmt) error {
	g.cw.Println(head)
	g.cw.Indent(1)
	frees, err := g.stmts(body)
	if err != nil {
		return err
	}
	g.free(frees)
	g.cw.Indent(-1)
	return nil
}

// free writes the calls that free arrays, last allocated first.
func (g *generator) free(arrays []string) {
	for i := len(arrays) - 1; i >= 0; i-- {
		g.cw.Println("free(" + arrays[i] + ");")
	}
}

// decl writes the declaration s. The variables in scanned are left without
// an initial value.
func (g *generator) decl(s *ir.Decl, scanned map[string]bool) error {
	t, ok := typeNames[s.Type.Kind]
	if !ok {
		return fmt.Errorf("%w: %s", errs.ErrUnsupportedType, s.Type.Kind)
	}
	if s.Type.Kind == types.Bool {
		g.includes["stdbool.h"] = true
	}

	if s.Type.Dims == 0 {
		zero := "0"
		if s.Type.Kind == types.Bool {
			zero = "false"
		}
		vars := make([]string, len(s.Names))
		for i, name := range s.Names {
			vars[i] = g.dialect.VarName(name)
			if !scanned[name] {
				vars[i] += " = " + zero
			}
		}
		g.cw.Println(t + " " + strings.Join(vars, ", ") + ";")
		return nil
	}

	// An array is a pointer to its first element. For an array of more than
	// one dimension, that element is itself an array, whose lengths are part
	// of the pointer's type.
	g.includes["stdlib.h"] = true
	lengths := make([]string, len(s.Lengths))
	for i, x := range s.Lengths {
		l, err := g.expr(x)
		if err != nil {
			return err
		}
		lengths[i] = l
	}
	for _, name := range s.Names {
		name = g.dialect.VarName(name)
		declarator := "*" + name
		if len(lengths) > 1 {
			declarator = "(*" + name + ")[" + strings.Join(lengths[1:], "][") + "]"
		}
		g.cw.Printf("%s %s = calloc(%s, sizeof *%s);", t, declarator, lengths[0], name)
		g.cw.Println()
	}
	return nil
}

// scanf returns the call to scanf that reads targets.
func (g *generator) scanf(targets []ir.Target) (string, error) {
	formats := make([]string, len(targets))
	args := make([]string, len(targets))
	for i, t := range targets {
		f, ok := scanFormats[t.Type.Kind]
		if !ok || t.Type.Dims > 0 {
			return "", fmt.Errorf("%w: %s", errs.ErrUnsupportedType, t.Type)
		}
		formats[i] = f
		ref, err := g.target(t)
		if err != nil {
			return "", err
		}
		args[i] = "&" + ref
	}
	return `scanf("` + strings.Join(formats, " ") + `", ` + strings.Join(args, ", ") + ")", nil
}

func (g *generator) target(t ir.Target) (string, error) {
	return g.expr(&ir.Var{Name: t.Name, Indices: t.Indices, Typ: t.Type})
}

func (g *generator) assign(s *ir.Assign) error {
	ref, err := g.target(s.Target)
	if err != nil {
		return err
	}
	v, err := g.expr(s.Value)
	if err != nil {
		return err
	}
	g.cw.Println(ref + " = " + v + ";")
	return nil
}

func (g *generator) ifStmt(s *ir.If) error {
	for i, b := range s.Branches {
		head := "{"
		if b.Cond != nil {
			cond, err := g.expr(b.Cond)
			if err != nil {
				return err
			}
			head = "if (" + cond + ") {"
		}
		if i > 0 {
			head = "} else " + head
		}
		err := g.block(head, b.Body)
		if err != nil {
			return err
		}
	}
	g.cw.Println("}")
	return nil
}

func (g *generator) forRange(s *ir.ForRange) error {
	low, err := g.expr(s.Low)
	if err != nil {
		return err
	}
	high, err := g.expr(s.High)
	if err != nil {
		return err
	}
	index := g.dialect.VarName(s.Index)
	err = g.block(fmt.Sprintf("for (int %s = %s; %s < %s; ++%s) {", index, low, index, high, index), s.Body)
	if err != nil {
		return err
	}
	g.cw.Println("}")
	return nil
}

// expr writes x. Strings have no counterpart that C's operators work on, so
// an expression with a string in it is unsupported.
func (g *generator) expr(x ir.Expr) (string, error) {
	var err error
	ir.Inspect(x, func(x ir.Expr) bool {
		if x.Type().Kind == types.String {
			err = fmt.Errorf("%w: %s", errs.ErrUnsupportedType, types.String)
		}
		if _, ok := x.(*ir.BoolLit); ok {
			g.includes["stdbool.h"] = true
		}
		return err == nil
	})
	if err != nil {
		return "", err
	}
	return g.dialect.Expr(x)
}
