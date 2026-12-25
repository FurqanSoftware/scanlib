// Package js generates JavaScript source code from a Scanspec AST, for the
// runtimes that read the input in different ways.
package js

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/gen/internal/code"
	"git.furqansoftware.net/toph/scanlib/gen/internal/errs"
	"git.furqansoftware.net/toph/scanlib/gen/internal/ir"
	"git.furqansoftware.net/toph/scanlib/types"
)

// convs maps the kinds of Scanspec to the functions that convert a token to
// them. A string needs none, and "bool" stands for a comparison.
var convs = map[types.Kind]string{
	types.Bool:    "bool",
	types.Int:     "Number",
	types.Int64:   "BigInt",
	types.Float32: "Number",
	types.Float64: "Number",
	types.String:  "",
}

// zeros maps the kinds of Scanspec to the values their variables start with.
var zeros = map[types.Kind]string{
	types.Bool:    "false",
	types.Int:     "0",
	types.Int64:   "0n",
	types.Float32: "0",
	types.Float64: "0",
	types.String:  `""`,
}

// reserved holds the reserved words of JavaScript, and the names that the
// generated code uses itself.
var reserved = code.Reserved(
	"arguments", "async", "await", "break", "case", "catch", "class", "const", "continue", "debugger", "default",
	"delete", "do", "else", "enum", "eval", "export", "extends", "false", "finally", "for", "function", "if",
	"implements", "import", "in", "instanceof", "interface", "let", "new", "null", "of", "package", "private",
	"protected", "public", "return", "static", "super", "switch", "this", "throw", "true", "try", "typeof",
	"var", "void", "while", "with", "yield",
	"undefined", "NaN", "Infinity", "Array", "BigInt", "Math", "Number", "require", "readline",
	"lines", "line", "tokens", "token",
)

// A runtime is a JavaScript runtime, which has its own way to read the
// standard input.
type runtime int

const (
	// node reads the whole input at once with the fs module.
	node runtime = iota

	// d8 reads the input a line at a time with its readline function.
	d8
)

// integerLit matches an integer literal as the printer writes it.
var integerLit = regexp.MustCompile(`^-?[0-9]+$`)

// errNotLines reports a read that doesn't fall into whole lines, which the
// generator can only write as reads from a stream of tokens.
var errNotLines = errors.New("reads don't fall into lines")

type generator struct {
	cw      *code.Writer
	dialect *code.Dialect
	runtime runtime

	// tokens reports that the program reads the input as a stream of
	// tokens. Otherwise it reads the input a line at a time.
	tokens bool

	// lengths holds the lengths of the arrays declared so far, as written,
	// by variable name.
	lengths map[string][]string

	// undeclared holds the names of the variables that are declared where
	// they are first read.
	undeclared map[string]bool
}

// Node generates JavaScript source code for Node.js that reads the input a
// Scanspec describes.
//
// The code reads a line at a time where the spec's reads fall into whole
// lines, and otherwise reads the input as a stream of tokens. An int64 is a
// BigInt.
//
// It returns an error wrapping gen.ErrUnsupported if the Scanspec calls a
// function other than len, toInt64 without a base, math.min, math.max and
// math.abs, or reads whole lines while its other reads don't fall into
// lines. It returns the error of the Scanspec if it doesn't type-check.
func Node(n *ast.Source) ([]byte, error) {
	return generate(n, node)
}

// D8 generates JavaScript source code for the D8 shell that reads the input
// a Scanspec describes. The code is that of Node, apart from the way it gets
// the input.
func D8(n *ast.Source) ([]byte, error) {
	return generate(n, d8)
}

func generate(n *ast.Source, rt runtime) ([]byte, error) {
	p, err := ir.Lower(n)
	if err != nil {
		return nil, err
	}

	code, err := write(p, rt, false)
	if errors.Is(err, errNotLines) {
		code, err = write(p, rt, true)
	}
	return code, err
}

// write returns the code for p, reading the input as a stream of tokens if
// tokens is set, and a line at a time otherwise.
func write(p *ir.Program, rt runtime, tokens bool) ([]byte, error) {
	g := generator{
		cw:         code.NewWriter("\t"),
		runtime:    rt,
		tokens:     tokens,
		lengths:    map[string][]string{},
		undeclared: map[string]bool{},
	}
	g.dialect = &code.Dialect{
		Eq:   "===",
		Ne:   "!==",
		Name: reserved,
		Quotient: func(s string, operands types.Type) (string, bool) {
			if operands.Kind == types.Int64 {
				return "", false
			}
			return "Math.trunc(" + s + ")", true
		},
		Power: func(base, exp string, operands types.Type) (string, error) {
			if operands.Kind == types.Int64 {
				return "(" + operand(base) + " ** " + operand(exp) + ")", nil
			}
			return "Math.pow(" + base + ", " + exp + ")", nil
		},
		Convert: func(x string, _, to types.Type) string {
			switch {
			case to.Kind != types.Int64:
				return "Number(" + x + ")"
			case integerLit.MatchString(x):
				return x + "n"
			}
			return "BigInt(" + x + ")"
		},
		Funcs: map[string]func([]string, *ir.Call) (string, error){
			"len": func(args []string, _ *ir.Call) (string, error) {
				return operand(args[0]) + ".length", nil
			},
			"toInt64": func(args []string, _ *ir.Call) (string, error) {
				if len(args) != 1 {
					return "", fmt.Errorf("%w: toInt64 with a base", errs.ErrUnsupportedFunction)
				}
				return "BigInt(" + args[0] + ")", nil
			},
			"math.min": minMax("min", "<"),
			"math.max": minMax("max", ">"),
			"math.abs": func(args []string, call *ir.Call) (string, error) {
				if call.Typ.Kind == types.Int64 {
					a := operand(args[0])
					return "(" + a + " < 0n ? -" + a + " : " + a + ")", nil
				}
				return "Math.abs(" + args[0] + ")", nil
			},
		},
	}

	err := g.stmts(p.Body, true)
	if err != nil {
		return nil, err
	}

	r := bytes.Buffer{}
	r.WriteString(g.preamble())
	if r.Len() > 0 && g.cw.Len() > 0 {
		r.WriteString("\n")
	}
	r.Write(g.cw.Bytes())
	return r.Bytes(), nil
}

// preamble returns the code that gets the input ready for the reads.
func (g *generator) preamble() string {
	switch {
	case g.runtime == node && g.tokens:
		return `const tokens = require("fs").readFileSync(0, "utf8").match(/\S+/g) || [];
let token = 0;
`
	case g.runtime == node:
		return `const lines = require("fs").readFileSync(0, "utf8").replace(/\n$/, "").split("\n");
let line = 0;
`
	case g.tokens:
		return `const lines = [];
for (let line = readline(); line !== undefined; line = readline()) {
	lines.push(line);
}
const tokens = lines.join("\n").match(/\S+/g) || [];
let token = 0;
`
	}
	return ""
}

// nextLine returns the expression that reads the next line of the input.
func (g *generator) nextLine() string {
	if g.runtime == node {
		return "lines[line++]"
	}
	return "readline()"
}

// operand returns s, a written expression, in parentheses if an operator
// stands outside all the parentheses and brackets in it. The printer puts
// spaces around the operators of two operands.
func operand(s string) string {
	depth := 0
	for i, r := range s {
		switch r {
		case '(', '[':
			depth++
		case ')', ']':
			depth--
		case ' ', '-':
			if depth == 0 && (r == ' ' || i == 0) {
				return "(" + s + ")"
			}
		}
	}
	return s
}

// minMax returns the writer of calls to the Math function name. Math doesn't
// take a BigInt, so for an int64 it writes a choice with the operator op.
func minMax(name, op string) func([]string, *ir.Call) (string, error) {
	return func(args []string, call *ir.Call) (string, error) {
		if call.Typ.Kind == types.Int64 {
			a, b := operand(args[0]), operand(args[1])
			return "(" + a + " " + op + " " + b + " ? " + a + " : " + b + ")", nil
		}
		return "Math." + name + "(" + strings.Join(args, ", ") + ")", nil
	}
}

// big returns x as a BigInt.
func big(x ir.Expr) ir.Expr {
	if x.Type().Kind == types.Int64 {
		return x
	}
	return &ir.Convert{X: x, Typ: types.Type{Kind: types.Int64}}
}

// number returns x as a Number.
func number(x ir.Expr) ir.Expr {
	if x.Type().Kind != types.Int64 {
		return x
	}
	return &ir.Convert{X: x, Typ: types.Type{Kind: types.Int}}
}

// fix returns x with the conversions that JavaScript needs and no others:
// those between a BigInt, which an int64 is, and a Number, which every other
// number is. The two don't mix in an operation, and only a Number is an
// index.
func fix(x ir.Expr) ir.Expr {
	switch x := x.(type) {
	case *ir.Var:
		v := *x
		v.Indices = make([]ir.Expr, len(x.Indices))
		for i, index := range x.Indices {
			v.Indices[i] = number(fix(index))
		}
		return &v

	case *ir.Unary:
		u := *x
		u.X = fix(x.X)
		return &u

	case *ir.Binary:
		b := *x
		b.L, b.R = fix(x.L), fix(x.R)
		if x.Operands.Kind == types.Int64 && x.Operands.Dims == 0 {
			b.L, b.R = big(b.L), big(b.R)
		}
		return &b

	case *ir.Convert:
		inner := fix(x.X)
		if (x.Typ.Kind == types.Int64) != (inner.Type().Kind == types.Int64) {
			return &ir.Convert{X: inner, Typ: x.Typ}
		}
		return inner

	case *ir.Call:
		c := *x
		c.Args = make([]ir.Expr, len(x.Args))
		for i, a := range x.Args {
			c.Args[i] = fix(a)
			switch x.Func {
			case "math.min", "math.max", "math.abs":
				if x.Typ.Kind == types.Int64 {
					c.Args[i] = big(c.Args[i])
				}
			}
		}
		return &c
	}
	return x
}

func (g *generator) expr(x ir.Expr) (string, error) {
	return g.dialect.Expr(fix(x))
}

func (g *generator) exprs(xs []ir.Expr) ([]string, error) {
	out := make([]string, len(xs))
	for i, x := range xs {
		s, err := g.expr(number(fix(x)))
		if err != nil {
			return nil, err
		}
		out[i] = s
	}
	return out, nil
}

func (g *generator) target(t ir.Target) (string, error) {
	return g.expr(&ir.Var{Name: t.Name, Indices: t.Indices, Typ: t.Type})
}

// let returns "let " if every one of targets is a variable that is yet to be
// declared, for the statement that reads them all to declare them. Otherwise
// it declares the ones that are and returns "".
func (g *generator) let(targets ...ir.Target) string {
	pending := func(t ir.Target) bool { return len(t.Indices) == 0 && g.undeclared[t.Name] }
	all := true
	for _, t := range targets {
		all = all && pending(t)
	}
	for _, t := range targets {
		if !pending(t) {
			continue
		}
		delete(g.undeclared, t.Name)
		if !all {
			g.cw.Println("let " + g.dialect.VarName(t.Name) + ";")
		}
	}
	if all {
		return "let "
	}
	return ""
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
			err = g.nextLines(s.Targets)

		case *ir.EOL:
			if !g.tokens {
				g.cw.Println(g.nextLine() + ";")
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
			g.cw.Println("while (token < tokens.length) {")
			g.cw.Indent(1)
			err = g.next(s.Targets)
			if err == nil {
				err = g.stmts(s.Body, false)
			}
			g.cw.Indent(-1)
			g.cw.Println("}")

		case *ir.ForScanln:
			if g.tokens {
				err = fmt.Errorf("%w: scanln among reads that don't fall into lines", errs.ErrUnsupported)
				break
			}
			err = g.forScanln(s)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// block writes head, then body indented, then the closing brace.
func (g *generator) block(head string, body []ir.Stmt) error {
	g.cw.Println(head)
	g.cw.Indent(1)
	err := g.stmts(body, false)
	g.cw.Indent(-1)
	g.cw.Println("}")
	return err
}

// forScanln writes the loop that reads a line into each target of s and runs
// its body, until the input ends.
func (g *generator) forScanln(s *ir.ForScanln) error {
	rest := s.Targets
	if g.runtime == node {
		g.cw.Println("while (line < lines.length) {")
	} else {
		ref, err := g.target(s.Targets[0])
		if err != nil {
			return err
		}
		g.cw.Println("while ((" + ref + " = readline()) !== undefined) {")
		rest = rest[1:]
	}
	g.cw.Indent(1)
	err := g.nextLines(rest)
	if err == nil {
		err = g.stmts(s.Body, false)
	}
	g.cw.Indent(-1)
	g.cw.Println("}")
	return err
}

// decl writes the declaration s. The variables in scanned are declared where
// they are read instead.
func (g *generator) decl(s *ir.Decl, scanned map[string]bool) error {
	zero := zeros[s.Type.Kind]
	if s.Type.Dims == 0 {
		var vars []string
		for _, name := range s.Names {
			if scanned[name] {
				g.undeclared[name] = true
				continue
			}
			vars = append(vars, g.dialect.VarName(name)+" = "+zero)
		}
		if len(vars) > 0 {
			g.cw.Println("let " + strings.Join(vars, ", ") + ";")
		}
		return nil
	}

	lengths, err := g.exprs(s.Lengths)
	if err != nil {
		return err
	}
	init := "new Array(" + lengths[len(lengths)-1] + ").fill(" + zero + ")"
	for i := len(lengths) - 2; i >= 0; i-- {
		init = "Array.from({ length: " + lengths[i] + " }, () => " + init + ")"
	}
	for _, name := range s.Names {
		g.lengths[name] = lengths
		g.cw.Println("let " + g.dialect.VarName(name) + " = " + init + ";")
	}
	return nil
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
		return token + ` === "true"`
	}
	return c + "(" + token + ")"
}

// all returns the expression that reads a line and converts each of its
// tokens with c.
func (g *generator) all(c string) string {
	split := g.nextLine() + `.trim().split(/\s+/)`
	switch c {
	case "":
		return split
	case "bool":
		return split + `.map((token) => token === "true")`
	}
	return split + ".map(" + c + ")"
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
		g.cw.Println(g.let(t) + ref + " = " + one(c, "tokens[token++]") + ";")
	}
	return nil
}

// nextLines writes the statements that read the next line into each of
// targets.
func (g *generator) nextLines(targets []ir.Target) error {
	for _, t := range targets {
		ref, err := g.target(t)
		if err != nil {
			return err
		}
		g.cw.Println(g.let(t) + ref + " = " + g.nextLine() + ";")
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
		case len(scalars) == 1 && cs[0] == "":
			g.cw.Println(g.let(scalars...) + refs[0] + " = " + g.nextLine() + ".trim();")
		case len(scalars) == 1:
			g.cw.Println(g.let(scalars...) + refs[0] + " = " + one(cs[0], g.nextLine()) + ";")
		case same:
			g.cw.Println(g.let(scalars...) + "[" + strings.Join(refs, ", ") + "] = " + g.all(cs[0]) + ";")
		default:
			g.cw.Println(g.let(scalars...) + "[" + strings.Join(refs, ", ") + "] = " + g.all("") + ";")
			for i, c := range cs {
				if c != "" {
					g.cw.Println(refs[i] + " = " + one(c, refs[i]) + ";")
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
	low, err := g.expr(loop.low)
	if err != nil {
		return false, err
	}
	high, err := g.expr(loop.high)
	if err != nil {
		return false, err
	}

	// The read replaces the whole array, so the loop has to fill all of it.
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
	if len(scalars) > 0 && (!whole || !same || cs[0] != c) {
		return false, errNotLines
	}
	if !whole {
		return false, nil
	}
	if decl != nil {
		g.lengths[decl.Names[0]] = []string{high}
		g.undeclared[decl.Names[0]] = true
	}

	if len(scalars) > 0 {
		let := g.let(append(append([]ir.Target{}, scalars...), loop.target)...)
		g.cw.Println(let + "[" + strings.Join(refs, ", ") + ", ..." + ref + "] = " + g.all(c) + ";")
		return true, nil
	}
	g.cw.Println(g.let(loop.target) + ref + " = " + g.all(c) + ";")
	return true, nil
}

func (g *generator) assign(s *ir.Assign) error {
	ref, err := g.target(s.Target)
	if err != nil {
		return err
	}
	value := fix(s.Value)
	if s.Target.Type.Kind == types.Int64 {
		value = big(value)
	}
	v, err := g.dialect.Expr(value)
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
		g.cw.Println(head)
		g.cw.Indent(1)
		err := g.stmts(b.Body, false)
		g.cw.Indent(-1)
		if err != nil {
			return err
		}
	}
	g.cw.Println("}")
	return nil
}

func (g *generator) forRange(s *ir.ForRange) error {
	low, err := g.expr(number(fix(s.Low)))
	if err != nil {
		return err
	}
	high, err := g.expr(number(fix(s.High)))
	if err != nil {
		return err
	}
	index := g.dialect.VarName(s.Index)
	return g.block(fmt.Sprintf("for (let %s = %s; %s < %s; %s++) {", index, low, index, high, index), s.Body)
}
