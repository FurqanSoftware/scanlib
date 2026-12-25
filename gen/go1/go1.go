// Copyright 2020 Furqan Software Ltd. All rights reserved.

// Package go1 generates Go source code from a Scanspec AST.
package go1

import (
	"bytes"
	"fmt"
	"go/format"
	"sort"
	"strings"

	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/gen/internal/code"
	"git.furqansoftware.net/toph/scanlib/gen/internal/errs"
	"git.furqansoftware.net/toph/scanlib/gen/internal/ir"
	"git.furqansoftware.net/toph/scanlib/types"
)

// reserved holds the keywords of Go, and the predeclared and other names
// that the generated code uses itself.
var reserved = code.Reserved(
	"break", "case", "chan", "const", "continue", "default", "defer", "else", "fallthrough", "for", "func", "go",
	"goto", "if", "import", "interface", "map", "package", "range", "return", "select", "struct", "switch", "type",
	"var",
	"bool", "int", "int64", "float32", "float64", "string", "error", "true", "false", "len", "make", "min", "max",
	"main", "bufio", "fmt", "math", "os", "strings", "in", "err", "ipow", "abs", "readLine",
)

// helpers holds the definitions of the functions that the generated code
// calls for what Go has no operator or function for.
var helpers = map[string]string{
	"ipow": `func ipow[T int | int64](base, exp T) T {
	result := T(1)
	for ; exp > 0; exp >>= 1 {
		if exp&1 == 1 {
			result *= base
		}
		base *= base
	}
	return result
}
`,
	"abs": `func abs[T int | int64 | float32 | float64](x T) T {
	if x < 0 {
		return -x
	}
	return x
}
`,
	"readLine": `func readLine(in *bufio.Reader) (string, error) {
	line, err := in.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimSuffix(line, "\n"), nil
}
`,
}

type generator struct {
	cw      *code.Writer
	dialect *code.Dialect
	imports map[string]bool
	helpers map[string]bool

	// reads reports that the program reads input, and so needs its reader.
	reads bool

	// lines reports that the program reads whole lines, so the rest of a
	// line has to be skipped where the spec says it ends.
	lines bool
}

// Generate generates Go source code that reads the input a Scanspec
// describes. It returns an error wrapping gen.ErrUnsupported if the
// Scanspec calls a function other than len, math.min, math.max and math.abs,
// or raises a constant expression to a power, and the error of the Scanspec
// if it doesn't type-check.
func Generate(n *ast.Source) ([]byte, error) {
	p, err := ir.Lower(n)
	if err != nil {
		return nil, err
	}

	g := generator{
		cw:      code.NewWriter("\t"),
		imports: map[string]bool{},
		helpers: map[string]bool{},
		lines:   readsLines(p.Body),
	}
	g.dialect = &code.Dialect{
		Name: reserved,
		Convert: func(x string, _, to types.Type) string {
			return to.Kind.String() + "(" + x + ")"
		},
		Power: func(base, exp string, operands types.Type) (string, error) {
			switch operands.Kind {
			case types.Float64:
				g.imports["math"] = true
				return "math.Pow(" + base + ", " + exp + ")", nil
			case types.Int, types.Int64:
				g.helpers["ipow"] = true
				return "ipow(" + base + ", " + exp + ")", nil
			}
			// A function can't take part in a constant expression.
			return "", fmt.Errorf("%w operator: ** on constants", errs.ErrUnsupported)
		},
		Funcs: map[string]func([]string, *ir.Call) (string, error){
			"len": func(args []string, _ *ir.Call) (string, error) {
				return "len(" + args[0] + ")", nil
			},
			"math.min": minMax("min"),
			"math.max": minMax("max"),
			"math.abs": func(args []string, _ *ir.Call) (string, error) {
				g.helpers["abs"] = true
				return "abs(" + args[0] + ")", nil
			},
		},
	}

	g.cw.Indent(1)
	err = g.stmts(p.Body)
	if err != nil {
		return nil, err
	}
	g.cw.Indent(-1)

	if g.reads {
		g.imports["bufio"] = true
		g.imports["os"] = true
	}
	if g.helpers["readLine"] {
		g.imports["strings"] = true
	}

	r := bytes.Buffer{}
	r.WriteString("package main\n\n")
	if len(g.imports) > 0 {
		imports := []string{}
		for k := range g.imports {
			imports = append(imports, k)
		}
		sort.Strings(imports)
		r.WriteString("import (\n")
		for _, imp := range imports {
			r.WriteString("\t\"" + imp + "\"\n")
		}
		r.WriteString(")\n\n")
	}
	names := []string{}
	for k := range g.helpers {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, name := range names {
		r.WriteString(helpers[name])
		r.WriteString("\n")
	}
	r.WriteString("func main() {\n")
	if g.reads {
		r.WriteString("\tin := bufio.NewReader(os.Stdin)\n\n")
	}
	r.Write(g.cw.Bytes())
	r.WriteString("}\n")

	src, err := format.Source(r.Bytes())
	if err != nil {
		return nil, fmt.Errorf("generated code is not valid Go: %w", err)
	}
	return src, nil
}

// readsLines reports whether body has a scanln statement or a for scanln
// loop anywhere in it.
func readsLines(body []ir.Stmt) bool {
	for _, s := range body {
		switch s := s.(type) {
		case *ir.Scanln, *ir.ForScanln:
			return true
		case *ir.If:
			for _, b := range s.Branches {
				if readsLines(b.Body) {
					return true
				}
			}
		case *ir.ForRange:
			if readsLines(s.Body) {
				return true
			}
		case *ir.ForScan:
			if readsLines(s.Body) {
				return true
			}
		}
	}
	return false
}

// minMax returns the writer of calls to the builtin name, which is min or
// max. Go wants the arguments to be of one type, so an argument of another
// type than the result is converted to it. An untyped constant needs no
// conversion.
func minMax(name string) func([]string, *ir.Call) (string, error) {
	return func(args []string, call *ir.Call) (string, error) {
		args = append([]string(nil), args...)
		for i, a := range call.Args {
			switch t := a.Type(); t.Kind {
			case call.Typ.Kind, types.UntypedInt, types.UntypedFloat:
			default:
				args[i] = call.Typ.Kind.String() + "(" + args[i] + ")"
			}
		}
		return name + "(" + strings.Join(args, ", ") + ")", nil
	}
}

func (g *generator) stmts(body []ir.Stmt) error {
	for i, s := range body {
		var err error
		switch s := s.(type) {
		case *ir.Decl:
			err = g.decl(s, body[i+1:])

		case *ir.Scan:
			var call string
			call, err = g.fscan(s.Targets)
			g.cw.Println(call)

		case *ir.Scanln:
			g.helpers["readLine"] = true
			g.reads = true
			for _, t := range s.Targets {
				var ref string
				ref, err = g.target(t)
				if err != nil {
					break
				}
				g.cw.Println(ref + ", _ = readLine(in)")
			}

		case *ir.EOL:
			if g.lines {
				g.reads = true
				g.cw.Println(`in.ReadString('\n')`)
			}

		case *ir.Assign:
			err = g.assign(s)

		case *ir.If:
			err = g.ifStmt(s)

		case *ir.ForRange:
			err = g.forRange(s)

		case *ir.ForScan:
			var call string
			call, err = g.fscan(s.Targets)
			if err != nil {
				break
			}
			g.cw.Println("for {")
			g.cw.Indent(1)
			g.cw.Println("if _, err := " + call + "; err != nil {")
			g.cw.Println("\tbreak")
			g.cw.Println("}")
			err = g.stmts(s.Body)
			g.cw.Indent(-1)
			g.cw.Println("}")

		case *ir.ForScanln:
			g.helpers["readLine"] = true
			g.reads = true
			g.cw.Println("for {")
			g.cw.Indent(1)
			g.cw.Println("var err error")
			for _, t := range s.Targets {
				var ref string
				ref, err = g.target(t)
				if err != nil {
					break
				}
				g.cw.Println("if " + ref + ", err = readLine(in); err != nil {")
				g.cw.Println("\tbreak")
				g.cw.Println("}")
			}
			if err == nil {
				err = g.stmts(s.Body)
			}
			g.cw.Indent(-1)
			g.cw.Println("}")
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// block writes head, then body indented. The caller closes the block.
func (g *generator) block(head string, body []ir.Stmt) error {
	g.cw.Println(head)
	g.cw.Indent(1)
	err := g.stmts(body)
	g.cw.Indent(-1)
	return err
}

// decl writes the declaration s, which the statements in rest follow in its
// block. Go doesn't compile a variable that is never used, so one that rest
// doesn't use is used in an assignment to the blank identifier.
func (g *generator) decl(s *ir.Decl, rest []ir.Stmt) error {
	t := s.Type.Kind.String()
	names := make([]string, len(s.Names))
	for i, name := range s.Names {
		names[i] = g.dialect.VarName(name)
	}

	if s.Type.Dims == 0 {
		g.cw.Println("var " + strings.Join(names, ", ") + " " + t)
	} else {
		lengths := make([]string, len(s.Lengths))
		for i, x := range s.Lengths {
			l, err := g.dialect.Expr(x)
			if err != nil {
				return err
			}
			lengths[i] = l
		}
		for _, name := range names {
			g.makeArray(name, t, lengths, indexNames(s.Lengths))
		}
	}

	for i, name := range s.Names {
		if !uses(rest, name) {
			g.cw.Println("_ = " + names[i])
		}
	}
	return nil
}

// makeArray writes the statements that set the variable or element ref to a
// new array of elements of type t, with a dimension for each of lengths.
// Each dimension after the first is made in a loop over the one before it,
// with the next of indices as its index.
func (g *generator) makeArray(ref, t string, lengths, indices []string) {
	op := " = "
	if !strings.Contains(ref, "[") {
		op = " := "
	}
	slice := strings.Repeat("[]", len(lengths)) + t
	g.cw.Println(ref + op + "make(" + slice + ", " + lengths[0] + ")")
	if len(lengths) == 1 {
		return
	}
	g.cw.Println("for " + indices[0] + " := range " + ref + " {")
	g.cw.Indent(1)
	g.makeArray(ref+"["+indices[0]+"]", t, lengths[1:], indices[1:])
	g.cw.Indent(-1)
	g.cw.Println("}")
}

// indexNames returns a name for the index of each dimension of an array with
// the given lengths, none of which is a name that a length reads.
func indexNames(lengths []ir.Expr) []string {
	taken := map[string]bool{}
	for _, x := range lengths {
		ir.Inspect(x, func(x ir.Expr) bool {
			if v, ok := x.(*ir.Var); ok {
				taken[reserved(v.Name)] = true
			}
			return true
		})
	}
	names := make([]string, 0, len(lengths))
	for c := 'i'; len(names) < len(lengths); c++ {
		name := string(c)
		if c > 'z' {
			name = fmt.Sprintf("i%d", c-'z')
		}
		if !taken[name] {
			names = append(names, name)
		}
	}
	return names
}

// uses reports whether the statements in body, or in the blocks inside them,
// use the variable name in the sense of the Go compiler: they read it, scan a
// token into it, or store into one of its elements. Assigning to the variable
// itself is not a use.
func uses(body []ir.Stmt, name string) bool {
	used := false
	expr := func(xs ...ir.Expr) {
		for _, x := range xs {
			if x == nil {
				continue
			}
			ir.Inspect(x, func(x ir.Expr) bool {
				if v, ok := x.(*ir.Var); ok && v.Name == name {
					used = true
				}
				return !used
			})
		}
	}
	// Scanning a token takes the address of its target, which is a use.
	// Reading a line assigns to its target, which is a use only if the
	// target is an element.
	scanned := func(targets []ir.Target, line bool) {
		for _, t := range targets {
			if t.Name == name && (!line || len(t.Indices) > 0) {
				used = true
			}
			expr(t.Indices...)
		}
	}
	for _, s := range body {
		switch s := s.(type) {
		case *ir.Decl:
			expr(s.Lengths...)
		case *ir.Scan:
			scanned(s.Targets, false)
		case *ir.Scanln:
			scanned(s.Targets, true)
		case *ir.Assign:
			if s.Target.Name == name && len(s.Target.Indices) > 0 {
				used = true
			}
			expr(s.Target.Indices...)
			expr(s.Value)
		case *ir.If:
			for _, b := range s.Branches {
				expr(b.Cond)
				used = used || uses(b.Body, name)
			}
		case *ir.ForRange:
			expr(s.Low, s.High)
			used = used || uses(s.Body, name)
		case *ir.ForScan:
			scanned(s.Targets, false)
			used = used || uses(s.Body, name)
		case *ir.ForScanln:
			scanned(s.Targets, true)
			used = used || uses(s.Body, name)
		}
		if used {
			return true
		}
	}
	return false
}

// fscan returns the call that reads targets from the input.
func (g *generator) fscan(targets []ir.Target) (string, error) {
	g.imports["fmt"] = true
	g.reads = true
	args := make([]string, len(targets))
	for i, t := range targets {
		ref, err := g.target(t)
		if err != nil {
			return "", err
		}
		args[i] = "&" + ref
	}
	return "fmt.Fscan(in, " + strings.Join(args, ", ") + ")", nil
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
		head := "{"
		if b.Cond != nil {
			cond, err := g.dialect.Expr(b.Cond)
			if err != nil {
				return err
			}
			head = "if " + cond + " {"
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
	low, err := g.dialect.Expr(s.Low)
	if err != nil {
		return err
	}
	high, err := g.dialect.Expr(s.High)
	if err != nil {
		return err
	}
	index := g.dialect.VarName(s.Index)
	err = g.block(fmt.Sprintf("for %s := %s; %s < %s; %s++ {", index, low, index, high, index), s.Body)
	if err != nil {
		return err
	}
	g.cw.Println("}")
	return nil
}
