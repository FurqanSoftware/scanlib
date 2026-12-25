// Copyright 2020 Furqan Software Ltd. All rights reserved.

// Package cpp14 generates C++14 source code from a Scanspec AST.
package cpp14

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

// typeNames maps the kinds of Scanspec to their C++ types.
var typeNames = map[types.Kind]string{
	types.Bool:    "bool",
	types.Int:     "int",
	types.Int64:   "long long",
	types.Float32: "float",
	types.Float64: "double",
	types.String:  "string",
}

// reserved holds the keywords of C++14 and the names from the standard
// library that the generated code uses itself.
var reserved = code.Reserved(
	"alignas", "alignof", "and", "and_eq", "asm", "auto", "bitand", "bitor", "bool", "break", "case", "catch",
	"char", "char16_t", "char32_t", "class", "compl", "const", "constexpr", "const_cast", "continue", "decltype",
	"default", "delete", "do", "double", "dynamic_cast", "else", "enum", "explicit", "export", "extern", "false",
	"float", "for", "friend", "goto", "if", "inline", "int", "long", "mutable", "namespace", "new", "noexcept",
	"not", "not_eq", "nullptr", "operator", "or", "or_eq", "private", "protected", "public", "register",
	"reinterpret_cast", "return", "short", "signed", "sizeof", "static", "static_assert", "static_cast", "struct",
	"switch", "template", "this", "thread_local", "throw", "true", "try", "typedef", "typeid", "typename",
	"union", "unsigned", "using", "virtual", "void", "volatile", "wchar_t", "while", "xor", "xor_eq",
	"main", "std", "cin", "getline", "string", "vector", "min", "max", "abs", "pow", "ipow",
	"numeric_limits", "streamsize",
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

	// lines reports that the program reads whole lines, so the rest of a
	// line has to be skipped where the spec says it ends.
	lines bool
}

// Generate generates C++14 source code that reads the input a Scanspec
// describes. It returns an error wrapping gen.ErrUnsupported if the
// Scanspec reads a bool or calls a function other than len, math.min,
// math.max and math.abs, and the error of the Scanspec if it doesn't
// type-check.
func Generate(n *ast.Source) ([]byte, error) {
	p, err := ir.Lower(n)
	if err != nil {
		return nil, err
	}

	g := generator{
		cw:       code.NewWriter("\t"),
		includes: map[string]bool{"iostream": true},
		lines:    readsLines(p.Body),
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
				g.includes["cmath"] = true
				return "pow(" + base + ", " + exp + ")", nil
			}
			g.ipow = true
			return "ipow(" + base + ", " + exp + ")", nil
		},
		Funcs: map[string]func([]string, *ir.Call) (string, error){
			"len": func(args []string, _ *ir.Call) (string, error) {
				return "(int)" + args[0] + ".size()", nil
			},
			"math.min": g.minMax("min"),
			"math.max": g.minMax("max"),
			"math.abs": func(args []string, _ *ir.Call) (string, error) {
				g.includes["cmath"] = true
				g.includes["cstdlib"] = true
				return "abs(" + args[0] + ")", nil
			},
		},
	}

	g.cw.Indent(1)
	err = g.stmts(p.Body)
	if err != nil {
		return nil, err
	}
	g.cw.Println()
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
	r.WriteString("using namespace std;\n")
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

// minMax returns the writer of calls to the function name, which is min or
// max. The template argument is spelled out when the arguments are not both
// of the type of the result, since the compiler can't deduce it then.
func (g *generator) minMax(name string) func([]string, *ir.Call) (string, error) {
	return func(args []string, call *ir.Call) (string, error) {
		g.includes["algorithm"] = true
		f := name
		for _, a := range call.Args {
			if a.Type() != call.Typ {
				f += "<" + typeNames[call.Typ.Kind] + ">"
				break
			}
		}
		return f + "(" + strings.Join(args, ", ") + ")", nil
	}
}

func (g *generator) stmts(body []ir.Stmt) error {
	for i, s := range body {
		var err error
		switch s := s.(type) {
		case *ir.Decl:
			err = g.decl(s, ir.ScannedFirst(body, i))

		case *ir.Scan:
			var cin string
			cin, err = g.cin(s.Targets)
			g.cw.Println(cin + ";")

		case *ir.Scanln:
			for _, t := range s.Targets {
				var call string
				call, err = g.getline(t)
				if err != nil {
					break
				}
				g.cw.Println(call + ";")
			}

		case *ir.EOL:
			if g.lines {
				g.includes["limits"] = true
				g.cw.Println(`cin.ignore(numeric_limits<streamsize>::max(), '\n');`)
			}

		case *ir.Assign:
			err = g.assign(s)

		case *ir.If:
			err = g.ifStmt(s)

		case *ir.ForRange:
			err = g.forRange(s)

		case *ir.ForScan:
			var cin string
			cin, err = g.cin(s.Targets)
			if err == nil {
				err = g.block("while ("+cin+") {", s.Body)
				g.cw.Println("}")
			}

		case *ir.ForScanln:
			calls := make([]string, len(s.Targets))
			for i, t := range s.Targets {
				calls[i], err = g.getline(t)
				if err != nil {
					break
				}
			}
			if err == nil {
				err = g.block("while ("+strings.Join(calls, " && ")+") {", s.Body)
				g.cw.Println("}")
			}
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

// decl writes the declaration s. The variables in scanned are left without
// an initial value.
func (g *generator) decl(s *ir.Decl, scanned map[string]bool) error {
	t := typeNames[s.Type.Kind]
	if s.Type.Kind == types.String {
		g.includes["string"] = true
	}

	if s.Type.Dims == 0 {
		zero := " = 0"
		switch s.Type.Kind {
		case types.Bool:
			zero = " = false"
		case types.String:
			zero = ""
		}
		vars := make([]string, len(s.Names))
		for i, name := range s.Names {
			vars[i] = g.dialect.VarName(name)
			if !scanned[name] {
				vars[i] += zero
			}
		}
		g.cw.Println(t + " " + strings.Join(vars, ", ") + ";")
		return nil
	}

	// A vector of n elements is vector<T>(n), and an array of more
	// dimensions is a vector of that many copies of the array one dimension
	// down.
	g.includes["vector"] = true
	init := ""
	for i := len(s.Lengths) - 1; i >= 0; i-- {
		l, err := g.dialect.Expr(s.Lengths[i])
		if err != nil {
			return err
		}
		if init == "" {
			init = l
		} else {
			init = l + ", " + t + "(" + init + ")"
		}
		t = "vector<" + t + ">"
	}
	vars := make([]string, len(s.Names))
	for i, name := range s.Names {
		vars[i] = g.dialect.VarName(name) + "(" + init + ")"
	}
	g.cw.Println(t + " " + strings.Join(vars, ", ") + ";")
	return nil
}

// cin returns the expression that reads targets from the input.
func (g *generator) cin(targets []ir.Target) (string, error) {
	s := "cin"
	for _, t := range targets {
		if t.Type.Kind == types.Bool || t.Type.Dims > 0 {
			return "", fmt.Errorf("%w: %s", errs.ErrUnsupportedType, t.Type)
		}
		ref, err := g.target(t)
		if err != nil {
			return "", err
		}
		s += " >> " + ref
	}
	return s, nil
}

// getline returns the call that reads a line into t.
func (g *generator) getline(t ir.Target) (string, error) {
	ref, err := g.target(t)
	if err != nil {
		return "", err
	}
	g.includes["string"] = true
	return "getline(cin, " + ref + ")", nil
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
	g.cw.Println(ref + " = " + v + ";")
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
	err = g.block(fmt.Sprintf("for (int %s = %s; %s < %s; ++%s) {", index, low, index, high, index), s.Body)
	if err != nil {
		return err
	}
	g.cw.Println("}")
	return nil
}
