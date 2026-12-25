// Package java8 generates Java 8 source code from a Scanspec AST.
package java8

import (
	"bytes"
	"fmt"
	"math"
	"strconv"

	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/gen/internal/code"
	"git.furqansoftware.net/toph/scanlib/gen/internal/ir"
	"git.furqansoftware.net/toph/scanlib/types"
)

// typeNames maps the kinds of Scanspec to their Java types.
var typeNames = map[types.Kind]string{
	types.Bool:    "boolean",
	types.Int:     "int",
	types.Int64:   "long",
	types.Float32: "float",
	types.Float64: "double",
	types.String:  "String",
}

// zeros maps the kinds of Scanspec to the values their variables start with.
var zeros = map[types.Kind]string{
	types.Bool:    "false",
	types.Int:     "0",
	types.Int64:   "0",
	types.Float32: "0",
	types.Float64: "0",
	types.String:  `""`,
}

// readers maps the kinds of Scanspec to the Scanner methods that read them.
var readers = map[types.Kind]string{
	types.Bool:    "nextBoolean",
	types.Int:     "nextInt",
	types.Int64:   "nextLong",
	types.Float32: "nextFloat",
	types.Float64: "nextDouble",
	types.String:  "next",
}

// ranks orders the numeric types of Java by the direction in which it
// converts between them without a cast.
var ranks = map[types.Kind]int{
	types.Int:     1,
	types.Int64:   2,
	types.Float32: 3,
	types.Float64: 4,
}

// reserved holds the keywords and literals of Java 8, and the names that the
// generated code uses itself.
var reserved = code.Reserved(
	"abstract", "assert", "boolean", "break", "byte", "case", "catch", "char", "class", "const", "continue",
	"default", "do", "double", "else", "enum", "extends", "false", "final", "finally", "float", "for", "goto",
	"if", "implements", "import", "instanceof", "int", "interface", "long", "native", "new", "null", "package",
	"private", "protected", "public", "return", "short", "static", "strictfp", "super", "switch",
	"synchronized", "this", "throw", "throws", "transient", "true", "try", "void", "volatile", "while",
	"Solution", "Scanner", "String", "Math", "Long", "System", "main", "args", "in", "ipow",
)

// ipow is the definition of the method that the generated code calls for an
// integer raised to an integer power.
const ipow = `	static long ipow(long base, long exp) {
		long result = 1;
		for (; exp > 0; exp >>= 1) {
			if ((exp & 1) == 1) {
				result *= base;
			}
			base *= base;
		}
		return result;
	}
`

type generator struct {
	cw      *code.Writer
	dialect *code.Dialect
	ipow    bool

	// lines reports that the program reads whole lines, so the rest of a
	// line has to be skipped where the spec says it ends.
	lines bool

	// scopes maps the names of the variables in each open block, outermost
	// first, to their names in Java. The names differ where Java reserves
	// a name, or doesn't let a variable hide one of an enclosing block.
	scopes []map[string]string

	// undeclared maps the Java names of the variables that are declared
	// where they are first read to their types.
	undeclared map[string]string
}

// Generate generates Java 8 source code that reads the input a Scanspec
// describes, as a class called Solution. It returns an error wrapping
// gen.ErrUnsupported if the Scanspec calls a function other than len,
// toInt64, math.min, math.max and math.abs, and the error of the Scanspec if
// it doesn't type-check.
func Generate(n *ast.Source) ([]byte, error) {
	p, err := ir.Lower(n)
	if err != nil {
		return nil, err
	}

	g := generator{
		cw:         code.NewWriter("\t"),
		lines:      readsLines(p.Body),
		undeclared: map[string]string{},
	}
	g.dialect = &code.Dialect{
		Name: g.name,
		Int: func(v int64) string {
			s := strconv.FormatInt(v, 10)
			if v > math.MaxInt32 || v < math.MinInt32 {
				s += "L"
			}
			return s
		},
		Power: func(base, exp string, operands types.Type) (string, error) {
			if integer(operands.Kind) {
				g.ipow = true
				return "ipow(" + base + ", " + exp + ")", nil
			}
			return "Math.pow(" + base + ", " + exp + ")", nil
		},
		Compare: func(op, l, r string, operands types.Type) (string, bool) {
			if operands.Kind != types.String {
				return "", false
			}
			if op == "!=" {
				return "!" + l + ".equals(" + r + ")", true
			}
			return l + ".equals(" + r + ")", true
		},
		Index: func(s string, x ir.Expr) string {
			return narrow(s, x, types.Int)
		},
		Funcs: map[string]func([]string, *ir.Call) (string, error){
			"len": func(args []string, call *ir.Call) (string, error) {
				s := primary(args[0], call.Args[0])
				if call.Args[0].Type().Dims > 0 {
					return s + ".length", nil
				}
				return s + ".length()", nil
			},
			"toInt64": func(args []string, call *ir.Call) (string, error) {
				if call.Args[0].Type().Kind != types.String {
					return "((long) " + primary(args[0], call.Args[0]) + ")", nil
				}
				if len(args) == 2 {
					return "Long.parseLong(" + args[0] + ", " + narrow(args[1], call.Args[1], types.Int) + ")", nil
				}
				return "Long.parseLong(" + args[0] + ")", nil
			},
			"math.min": func(args []string, _ *ir.Call) (string, error) {
				return "Math.min(" + args[0] + ", " + args[1] + ")", nil
			},
			"math.max": func(args []string, _ *ir.Call) (string, error) {
				return "Math.max(" + args[0] + ", " + args[1] + ")", nil
			},
			"math.abs": func(args []string, _ *ir.Call) (string, error) {
				return "Math.abs(" + args[0] + ")", nil
			},
		},
	}

	g.cw.Indent(2)
	err = g.block(p.Body)
	if err != nil {
		return nil, err
	}

	r := bytes.Buffer{}
	r.WriteString("import java.util.Scanner;\n")
	r.WriteString("\n")
	r.WriteString("public class Solution {\n")
	if g.ipow {
		r.WriteString(ipow)
		r.WriteString("\n")
	}
	r.WriteString("\tpublic static void main(String[] args) {\n")
	r.WriteString("\t\tScanner in = new Scanner(System.in);\n")
	if g.cw.Len() > 0 {
		r.WriteString("\n")
	}
	r.Write(g.cw.Bytes())
	r.WriteString("\t}\n")
	r.WriteString("}\n")

	return r.Bytes(), nil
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

func integer(k types.Kind) bool {
	return k == types.Int || k == types.Int64 || k == types.UntypedInt
}

// kind returns the kind of the type that x has in Java, which is wider than
// its type in Scanspec where Java has no narrower way to write x.
func kind(x ir.Expr) types.Kind {
	switch x := x.(type) {
	case *ir.IntLit:
		if x.Value > math.MaxInt32 || x.Value < math.MinInt32 {
			return types.Int64
		}
		return types.Int
	case *ir.FloatLit:
		return types.Float64
	case *ir.StringLit:
		return types.String
	case *ir.BoolLit:
		return types.Bool
	case *ir.Var:
		return x.Typ.Kind
	case *ir.Unary:
		return kind(x.X)
	case *ir.Convert:
		return kind(x.X)
	case *ir.Binary:
		switch x.Op {
		case "+", "-", "*", "/":
			return wider(kind(x.L), kind(x.R))
		case "**":
			if integer(x.Operands.Kind) {
				return types.Int64
			}
			return types.Float64
		}
		return types.Bool
	case *ir.Call:
		switch x.Func {
		case "len":
			return types.Int
		case "toInt64":
			return types.Int64
		case "math.abs":
			return kind(x.Args[0])
		case "math.min", "math.max":
			return wider(kind(x.Args[0]), kind(x.Args[1]))
		}
	}
	return types.Invalid
}

// wider returns the one of a and b that Java converts the other to.
func wider(a, b types.Kind) types.Kind {
	if ranks[b] > ranks[a] {
		return b
	}
	return a
}

// primary returns s, which is x written in Java, in parentheses if x is not
// a primary expression there.
func primary(s string, x ir.Expr) string {
	switch x := x.(type) {
	case *ir.Convert:
		return primary(s, x.X)
	case *ir.Unary:
		return "(" + s + ")"
	case *ir.Binary:
		if x.Op != "**" {
			return "(" + s + ")"
		}
	}
	return s
}

// narrow returns s, which is x written in Java, with a cast to the type of
// kind to if Java doesn't convert x to it otherwise.
func narrow(s string, x ir.Expr, to types.Kind) string {
	if ranks[to] == 0 || ranks[kind(x)] <= ranks[to] {
		return s
	}
	return "(" + typeNames[to] + ") " + primary(s, x)
}

// name returns the Java name of the variable called name in the innermost
// open block that has one.
func (g *generator) name(name string) string {
	for i := len(g.scopes) - 1; i >= 0; i-- {
		if j, ok := g.scopes[i][name]; ok {
			return j
		}
	}
	return reserved(name)
}

// declare adds the variable called name to the innermost open block and
// returns its Java name, which no variable of an open block has.
func (g *generator) declare(name string) string {
	base := reserved(name)
	j := base
	for n := 2; g.taken(j); n++ {
		j = base + strconv.Itoa(n)
	}
	g.scopes[len(g.scopes)-1][name] = j
	return j
}

// taken reports whether a variable of an open block has the Java name j.
func (g *generator) taken(j string) bool {
	for _, scope := range g.scopes {
		for _, v := range scope {
			if v == j {
				return true
			}
		}
	}
	return false
}

// block writes body as the statements of a block of its own.
func (g *generator) block(body []ir.Stmt) error {
	g.scopes = append(g.scopes, map[string]string{})
	defer func() { g.scopes = g.scopes[:len(g.scopes)-1] }()

	for i, s := range body {
		var err error
		switch s := s.(type) {
		case *ir.Decl:
			err = g.decl(s, ir.ScannedFirst(body, i))

		case *ir.Scan:
			for _, t := range s.Targets {
				err = g.read(t, readers[t.Type.Kind])
				if err != nil {
					break
				}
			}

		case *ir.Scanln:
			for _, t := range s.Targets {
				err = g.read(t, "nextLine")
				if err != nil {
					break
				}
			}

		case *ir.EOL:
			if g.lines {
				g.cw.Println("in.nextLine();")
			}

		case *ir.Assign:
			err = g.assign(s)

		case *ir.If:
			err = g.ifStmt(s)

		case *ir.ForRange:
			err = g.forRange(s)

		case *ir.ForScan:
			err = g.until("hasNext", s.Targets, func(t ir.Target) string { return readers[t.Type.Kind] }, s.Body)

		case *ir.ForScanln:
			err = g.until("hasNextLine", s.Targets, func(ir.Target) string { return "nextLine" }, s.Body)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// nested writes head, then body indented as a block of its own. The caller
// closes the block.
func (g *generator) nested(head string, body []ir.Stmt) error {
	g.cw.Println(head)
	g.cw.Indent(1)
	err := g.block(body)
	g.cw.Indent(-1)
	return err
}

// decl writes the declaration s. The variables in scanned are declared where
// they are read instead.
func (g *generator) decl(s *ir.Decl, scanned map[string]bool) error {
	t := typeNames[s.Type.Kind]

	if s.Type.Dims == 0 {
		line := ""
		for _, name := range s.Names {
			j := g.declare(name)
			if scanned[name] {
				g.undeclared[j] = t
				continue
			}
			if line != "" {
				line += ", "
			}
			line += j + " = " + zeros[s.Type.Kind]
		}
		if line != "" {
			g.cw.Println(t + " " + line + ";")
		}
		return nil
	}

	// The lengths are written before the names are declared, since they
	// can't refer to the variables being declared.
	init := "new " + t
	for _, x := range s.Lengths {
		l, err := g.dialect.Expr(x)
		if err != nil {
			return err
		}
		init += "[" + narrow(l, x, types.Int) + "]"
		t += "[]"
	}
	line := ""
	for _, name := range s.Names {
		if line != "" {
			line += ", "
		}
		line += g.declare(name) + " = " + init
	}
	g.cw.Println(t + " " + line + ";")
	return nil
}

// read writes the statement that reads t with the Scanner method called
// method, declaring t there if it is not declared yet.
func (g *generator) read(t ir.Target, method string) error {
	ref, err := g.target(t)
	if err != nil {
		return err
	}
	if typ, ok := g.undeclared[ref]; ok && len(t.Indices) == 0 {
		delete(g.undeclared, ref)
		ref = typ + " " + ref
	}
	g.cw.Println(ref + " = in." + method + "();")
	return nil
}

// until writes the loop that reads targets, each with the Scanner method
// that method returns for it, and runs body for as long as the Scanner
// method called more reports input.
func (g *generator) until(more string, targets []ir.Target, method func(ir.Target) string, body []ir.Stmt) error {
	g.cw.Println("while (in." + more + "()) {")
	g.cw.Indent(1)
	for _, t := range targets {
		err := g.read(t, method(t))
		if err != nil {
			return err
		}
	}
	err := g.block(body)
	g.cw.Indent(-1)
	g.cw.Println("}")
	return err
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
	g.cw.Println(ref + " = " + narrow(v, s.Value, s.Target.Type.Kind) + ";")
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
			head = "if (" + cond + ") {"
		}
		if i > 0 {
			head = "} else " + head
		}
		err := g.nested(head, b.Body)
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

	g.scopes = append(g.scopes, map[string]string{})
	defer func() { g.scopes = g.scopes[:len(g.scopes)-1] }()
	index := g.declare(s.Index)
	err = g.nested(fmt.Sprintf("for (int %s = %s; %s < %s; ++%s) {", index, narrow(low, s.Low, types.Int), index, high, index), s.Body)
	if err != nil {
		return err
	}
	g.cw.Println("}")
	return nil
}
