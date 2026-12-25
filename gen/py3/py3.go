// Copyright 2020 Furqan Software Ltd. All rights reserved.

// Package py3 generates Python 3 source code from a Scanspec AST.
package py3

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/gen/internal/code"
	"git.furqansoftware.net/toph/scanlib/gen/internal/errs"
	"git.furqansoftware.net/toph/scanlib/gen/internal/ir"
	"git.furqansoftware.net/toph/scanlib/types"
)

// convs maps each kind to the Python function that converts a token to it. A
// string needs no conversion, and a bool is read by comparing the token to
// "true".
var convs = map[types.Kind]string{
	types.Bool:    "bool",
	types.Int:     "int",
	types.Int64:   "int",
	types.Float32: "float",
	types.Float64: "float",
	types.String:  "",
}

// zeros maps each kind to the Python literal of its zero value.
var zeros = map[types.Kind]string{
	types.Bool:    "False",
	types.Int:     "0",
	types.Int64:   "0",
	types.Float32: "0.0",
	types.Float64: "0.0",
	types.String:  `""`,
}

// reserved holds the keywords of Python 3, and the builtin and other names
// that the generated code uses itself.
var reserved = code.Reserved(
	"False", "None", "True", "and", "as", "assert", "async", "await", "break", "class", "continue", "def", "del",
	"elif", "else", "except", "finally", "for", "from", "global", "if", "import", "in", "is", "lambda",
	"nonlocal", "not", "or", "pass", "raise", "return", "try", "while", "with", "yield",
	"int", "float", "str", "input", "map", "list", "range", "len", "min", "max", "abs", "iter", "next", "sys",
	"tokens", "_",
)

// errNotLines is returned while generating line by line for a spec whose
// reads don't fall into whole lines.
var errNotLines = errors.New("input is not read in whole lines")

type generator struct {
	cw      *code.Writer
	dialect *code.Dialect

	// tokens reports that the program reads the whole input as a stream of
	// tokens. Otherwise it reads the input a line at a time.
	tokens bool

	// lengths holds the lengths of the arrays declared so far, as written,
	// by variable name.
	lengths map[string][]string
}

// Generate generates Python 3 source code that reads the input a Scanspec
// describes.
//
// The code reads a line at a time where the spec's reads fall into whole
// lines, and otherwise reads the input as a stream of tokens.
//
// It returns an error wrapping gen.ErrUnsupported if the Scanspec calls a
// function other than len, toInt64, math.min, math.max and math.abs, or
// reads whole lines while its other reads don't fall into lines. It returns the error of the Scanspec if it doesn't type-check.
func Generate(n *ast.Source) ([]byte, error) {
	p, err := ir.Lower(n)
	if err != nil {
		return nil, err
	}

	code, err := write(p, false)
	if errors.Is(err, errNotLines) {
		code, err = write(p, true)
	}
	return code, err
}

// write returns the code for p, reading the input as a stream of tokens if
// tokens is set, and a line at a time otherwise.
func write(p *ir.Program, tokens bool) ([]byte, error) {
	g := generator{
		cw:      code.NewWriter("\t"),
		tokens:  tokens,
		lengths: map[string][]string{},
	}
	g.dialect = &code.Dialect{
		And:     "and",
		Or:      "or",
		True:    "True",
		False:   "False",
		IntDiv:  "//",
		PowerOp: "**",
		Name:    reserved,
		Funcs: map[string]func([]string, *ir.Call) (string, error){
			"len":      call("len"),
			"toInt64":  call("int"),
			"math.min": call("min"),
			"math.max": call("max"),
			"math.abs": call("abs"),
		},
	}

	err := g.stmts(p.Body, true)
	if err != nil {
		return nil, err
	}

	r := bytes.Buffer{}
	if tokens {
		r.WriteString("import sys\n\ntokens = iter(sys.stdin.read().split())\n\n")
	}
	r.Write(g.cw.Bytes())
	return r.Bytes(), nil
}

// call returns the writer of calls to the Python function name.
func call(name string) func([]string, *ir.Call) (string, error) {
	return func(args []string, _ *ir.Call) (string, error) {
		return name + "(" + strings.Join(args, ", ") + ")", nil
	}
}

// stmts writes body. top reports that body is the program itself, where the
// end of the input can stand for the end of the last line.
func (g *generator) stmts(body []ir.Stmt, top bool) error {
	for i := 0; i < len(body); i++ {
		var err error
		switch s := body[i].(type) {
		case *ir.Decl:
			if n, lerr := g.line(body[i:], top); n > 0 || lerr != nil {
				i, err = i+n-1, lerr
				break
			}
			err = g.decl(s, ir.ScannedFirst(body, i))

		case *ir.Scan:
			if g.tokens {
				err = g.next(s.Targets)
				break
			}
			var n int
			n, err = g.line(body[i:], top)
			if n == 0 && err == nil {
				err = errNotLines
			}
			i += n - 1

		case *ir.Scanln:
			if g.tokens {
				err = fmt.Errorf("%w: scanln among reads that don't fall into lines", errs.ErrUnsupported)
				break
			}
			for _, t := range s.Targets {
				var ref string
				ref, err = g.target(t)
				if err != nil {
					break
				}
				g.cw.Println(ref + " = input()")
			}

		case *ir.EOL:
			if !g.tokens {
				g.cw.Println("input()")
			}

		case *ir.Assign:
			err = g.assign(s)

		case *ir.If:
			err = g.ifStmt(s)

		case *ir.ForRange:
			if !g.tokens {
				var n int
				n, err = g.line(body[i:], top)
				if n > 0 || err != nil {
					i += n - 1
					break
				}
			}
			err = g.forRange(s)

		case *ir.ForScan:
			if !g.tokens {
				err = errNotLines
				break
			}
			err = g.until("StopIteration", func() error { return g.next(s.Targets) }, s.Body)

		case *ir.ForScanln:
			if g.tokens {
				err = fmt.Errorf("%w: scanln among reads that don't fall into lines", errs.ErrUnsupported)
				break
			}
			err = g.until("EOFError", func() error {
				for _, t := range s.Targets {
					ref, err := g.target(t)
					if err != nil {
						return err
					}
					g.cw.Println(ref + " = input()")
				}
				return nil
			}, s.Body)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// block writes head, then body indented, or pass if body writes nothing.
func (g *generator) block(head string, body []ir.Stmt) error {
	g.cw.Println(head)
	g.cw.Indent(1)
	before := g.cw.Len()
	err := g.stmts(body, false)
	if g.cw.Len() == before {
		g.cw.Println("pass")
	}
	g.cw.Indent(-1)
	return err
}

// until writes a loop that runs read and then body until read raises the
// exception named exc.
func (g *generator) until(exc string, read func() error, body []ir.Stmt) error {
	g.cw.Println("while True:")
	g.cw.Indent(1)
	g.cw.Println("try:")
	g.cw.Indent(1)
	err := read()
	g.cw.Indent(-1)
	if err != nil {
		return err
	}
	g.cw.Println("except " + exc + ":")
	g.cw.Println("\tbreak")
	err = g.stmts(body, false)
	g.cw.Indent(-1)
	return err
}

// decl writes the declaration s. A variable needs no declaration in Python,
// so the variables in scanned, which are read before they are used, are left
// out.
func (g *generator) decl(s *ir.Decl, scanned map[string]bool) error {
	zero := zeros[s.Type.Kind]
	if s.Type.Dims == 0 {
		for _, name := range s.Names {
			if !scanned[name] {
				g.cw.Println(g.dialect.VarName(name) + " = " + zero)
			}
		}
		return nil
	}

	lengths, err := g.exprs(s.Lengths)
	if err != nil {
		return err
	}
	last := lengths[len(lengths)-1]
	switch s.Lengths[len(lengths)-1].(type) {
	case *ir.IntLit, *ir.Var, *ir.Call:
	default:
		last = "(" + last + ")"
	}
	init := "[" + zero + "] * " + last
	for i := len(lengths) - 2; i >= 0; i-- {
		init = "[" + init + " for _ in range(" + lengths[i] + ")]"
	}
	for _, name := range s.Names {
		g.lengths[name] = lengths
		g.cw.Println(g.dialect.VarName(name) + " = " + init)
	}
	return nil
}

func (g *generator) exprs(xs []ir.Expr) ([]string, error) {
	out := make([]string, len(xs))
	for i, x := range xs {
		s, err := g.dialect.Expr(x)
		if err != nil {
			return nil, err
		}
		out[i] = s
	}
	return out, nil
}

// conv returns the entry of convs for the type of t.
func conv(t ir.Target) (string, error) {
	c, ok := convs[t.Type.Kind]
	if !ok || t.Type.Dims > 0 {
		return "", fmt.Errorf("%w: %s", errs.ErrUnsupportedType, t.Type)
	}
	return c, nil
}

// one returns the expression that converts the token that the expression
// token holds with c.
func one(c, token string) string {
	switch c {
	case "":
		return token
	case "bool":
		return token + ` == "true"`
	}
	return c + "(" + token + ")"
}

// all returns the expression that reads a line and converts each of its
// tokens with c. The expression is a list if list is set, and otherwise can
// be any iterable.
func all(c string, list bool) string {
	switch {
	case c == "":
		return "input().split()"
	case c == "bool":
		return `[token == "true" for token in input().split()]`
	case list:
		return "list(map(" + c + ", input().split()))"
	}
	return "map(" + c + ", input().split())"
}

// next writes the statements that read the next token into each of targets.
func (g *generator) next(targets []ir.Target) error {
	for _, t := range targets {
		c, err := conv(t)
		if err != nil {
			return err
		}
		ref, err := g.target(t)
		if err != nil {
			return err
		}
		g.cw.Println(ref + " = " + one(c, "next(tokens)"))
	}
	return nil
}

// row is the part of a line that a loop reads into an array: one element per
// token, from index low up to high.
type row struct {
	// target is the array, or the row of an array of more dimensions, that
	// the elements belong to.
	target    ir.Target
	low, high ir.Expr
}

// arrayLoop returns the row that the loop s reads, if all its body does is
// scan one token into the element of an array at the loop's index.
func arrayLoop(s *ir.ForRange) (row, bool) {
	if len(s.Body) != 1 {
		return row{}, false
	}
	scan, ok := s.Body[0].(*ir.Scan)
	if !ok || len(scan.Targets) != 1 {
		return row{}, false
	}
	t := scan.Targets[0]
	if len(t.Indices) == 0 || t.Name == s.Index {
		return row{}, false
	}
	last, ok := t.Indices[len(t.Indices)-1].(*ir.Var)
	if !ok || last.Name != s.Index || len(last.Indices) > 0 {
		return row{}, false
	}
	outer := t.Indices[:len(t.Indices)-1]
	indexed := false
	for _, x := range outer {
		ir.Inspect(x, func(x ir.Expr) bool {
			if v, ok := x.(*ir.Var); ok && v.Name == s.Index {
				indexed = true
			}
			return true
		})
	}
	if indexed {
		return row{}, false
	}
	t.Indices = outer
	return row{target: t, low: s.Low, high: s.High}, true
}

// line writes the statement that reads one line of input, if body starts
// with the statements that read one: scans of single tokens, then possibly a
// loop that reads the rest of the line into an array, then the end of the
// line. The array can be declared among them, in which case the read creates
// it. line returns the number of statements of body that it wrote, which is
// zero if body doesn't start with a line.
func (g *generator) line(body []ir.Stmt, top bool) (int, error) {
	if g.tokens {
		return 0, nil
	}

	var scalars []ir.Target
	var decl *ir.Decl
	var loop *row

	n := 0
scan:
	for ; n < len(body); n++ {
		switch s := body[n].(type) {
		case *ir.Scan:
			if loop != nil {
				return 0, nil
			}
			scalars = append(scalars, s.Targets...)
		case *ir.Decl:
			if decl != nil || loop != nil || s.Type.Dims != 1 || len(s.Names) != 1 {
				return 0, nil
			}
			decl = s
		case *ir.ForRange:
			r, ok := arrayLoop(s)
			if !ok || loop != nil {
				return 0, nil
			}
			loop = &r
		default:
			break scan
		}
	}
	if len(scalars) == 0 && loop == nil {
		return 0, nil
	}
	if n < len(body) {
		if _, ok := body[n].(*ir.EOL); !ok {
			return 0, nil
		}
		n++
	} else if !top {
		return 0, nil
	}

	// A declaration among the statements has to be of the array that the
	// loop fills from its start to its end, and nothing else on the line
	// can refer to the array.
	if decl != nil {
		if loop == nil || loop.target.Name != decl.Names[0] || len(loop.target.Indices) > 0 {
			return 0, nil
		}
		for _, t := range scalars {
			if t.Name == decl.Names[0] {
				return 0, nil
			}
		}
	}

	ok, err := g.read(scalars, loop, decl)
	if !ok || err != nil {
		return 0, err
	}
	return n, nil
}

// read writes the statement that reads a line holding a token for each of
// scalars, followed by the elements of loop if it is not nil. decl is the
// declaration of the array of loop, if the line includes it. read writes
// nothing and returns false if the line can't be read in one statement.
func (g *generator) read(scalars []ir.Target, loop *row, decl *ir.Decl) (bool, error) {
	refs := make([]string, len(scalars))
	cs := make([]string, len(scalars))
	same := true
	for i, t := range scalars {
		var err error
		cs[i], err = conv(t)
		if err != nil {
			return false, err
		}
		refs[i], err = g.target(t)
		if err != nil {
			return false, err
		}
		same = same && cs[i] == cs[0]
	}

	if loop == nil {
		switch {
		case len(scalars) == 1:
			g.cw.Println(refs[0] + " = " + one(cs[0], "input()"))
		case same:
			g.cw.Println(strings.Join(refs, ", ") + " = " + all(cs[0], false))
		default:
			g.cw.Println(strings.Join(refs, ", ") + " = input().split()")
			for i, c := range cs {
				if c != "" {
					g.cw.Println(refs[i] + " = " + one(c, refs[i]))
				}
			}
		}
		return true, nil
	}

	c, err := conv(ir.Target{Type: types.Type{Kind: loop.target.Type.Kind}})
	if err != nil {
		return false, err
	}
	ref, err := g.target(loop.target)
	if err != nil {
		return false, err
	}
	low, err := g.dialect.Expr(loop.low)
	if err != nil {
		return false, err
	}
	high, err := g.dialect.Expr(loop.high)
	if err != nil {
		return false, err
	}

	// The read can replace the whole array if the loop fills all of it.
	whole := false
	if _, ok := loop.low.(*ir.IntLit); ok && low == "0" {
		lengths := g.lengths[loop.target.Name]
		if decl != nil {
			lengths, err = g.exprs(decl.Lengths)
			if err != nil {
				return false, err
			}
		}
		at := len(loop.target.Indices)
		whole = at < len(lengths) && lengths[at] == high
	}
	if decl != nil {
		if !whole {
			return false, nil
		}
		g.lengths[decl.Names[0]] = []string{high}
	}

	if len(scalars) > 0 {
		if !whole || !same || cs[0] != c {
			return false, errNotLines
		}
		g.cw.Println(strings.Join(refs, ", ") + ", *" + ref + " = " + all(c, false))
		return true, nil
	}

	if !whole {
		ref += "[" + low + ":" + high + "]"
	}
	g.cw.Println(ref + " = " + all(c, true))
	return true, nil
}

func (g *generator) target(t ir.Target) (string, error) {
	return g.dialect.Expr(&ir.Var{Name: t.Name, Indices: t.Indices, Typ: t.Type})
}

func (g *generator) assign(s *ir.Assign) error {
	ref, err := g.target(s.Target)
	if err != nil {
		return err
	}
	v, err := g.dialect.Expr(s.Value)
	if err != nil {
		return err
	}
	g.cw.Println(ref + " = " + v)
	return nil
}

func (g *generator) ifStmt(s *ir.If) error {
	for i, b := range s.Branches {
		head := "else:"
		if b.Cond != nil {
			cond, err := g.dialect.Expr(b.Cond)
			if err != nil {
				return err
			}
			head = "if " + cond + ":"
			if i > 0 {
				head = "el" + head
			}
		}
		err := g.block(head, b.Body)
		if err != nil {
			return err
		}
	}
	return nil
}

func (g *generator) forRange(s *ir.ForRange) error {
	high, err := g.dialect.Expr(s.High)
	if err != nil {
		return err
	}
	bounds := high
	if low, ok := s.Low.(*ir.IntLit); !ok || low.Value != 0 {
		l, err := g.dialect.Expr(s.Low)
		if err != nil {
			return err
		}
		bounds = l + ", " + high
	}
	return g.block("for "+g.dialect.VarName(s.Index)+" in range("+bounds+"):", s.Body)
}
