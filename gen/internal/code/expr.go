package code

import (
	"fmt"
	"strconv"
	"strings"

	"git.furqansoftware.net/toph/scanlib/gen/internal/errs"
	"git.furqansoftware.net/toph/scanlib/gen/internal/ir"
	"git.furqansoftware.net/toph/scanlib/types"
)

// Dialect describes how a language writes expressions. The zero value writes
// them the way C does, without exponentiation or functions.
type Dialect struct {
	// And and Or are the logical operators. They default to "&&" and "||".
	And, Or string

	// Eq and Ne are the equality operators. They default to "==" and "!=".
	Eq, Ne string

	// True and False are the bool literals. They default to "true" and
	// "false".
	True, False string

	// IntDiv is the operator that divides two integers. It defaults to "/".
	IntDiv string

	// Quotient writes the division of two integers, given the division s
	// as written with IntDiv, for a language where that alone doesn't give
	// an integer. It reports false to keep s.
	Quotient func(s string, operands types.Type) (string, bool)

	// PowerOp is the infix exponentiation operator, which binds tighter than
	// unary minus and groups from the right. If it is empty, Power writes
	// exponentiation instead.
	PowerOp string

	// Power writes base raised to exp, both already written, where operands
	// is the type the operation works in. It is used if PowerOp is empty.
	Power func(base, exp string, operands types.Type) (string, error)

	// Convert writes the conversion of x, already written, between two
	// numeric types. If it is nil, conversions are left to the language.
	Convert func(x string, from, to types.Type) string

	// Compare writes the comparison of l and r with the operator op, for
	// operands of a type that the language doesn't compare with its
	// operators. l and r are already written, as primary expressions. It
	// reports false for the types that the operators do compare.
	Compare func(op, l, r string, operands types.Type) (string, bool)

	// Index writes the index x of an array, already written as s. If it is
	// nil, the index is s.
	Index func(s string, x ir.Expr) string

	// Int writes an integer literal. It defaults to the decimal digits.
	Int func(v int64) string

	// Name writes the name of a variable. It defaults to the name itself.
	Name func(name string) string

	// Funcs writes calls to the functions the language supports, keyed by
	// function name, with the arguments already written.
	Funcs map[string]func(args []string, call *ir.Call) (string, error)
}

// The precedence levels of expressions, from loosest to tightest binding.
const (
	precOr = iota + 1
	precAnd
	precCompare
	precAdd
	precMul
	precUnary
	precPower
	precPrimary
)

// Expr writes x in the dialect, with parentheses only where the grouping of x
// needs them. It returns an error wrapping errs.ErrUnsupported if x uses
// something the dialect has no way to write.
func (d *Dialect) Expr(x ir.Expr) (string, error) {
	s, _, err := d.expr(x)
	return s, err
}

// VarName writes the name of a variable.
func (d *Dialect) VarName(name string) string {
	if d.Name != nil {
		return d.Name(name)
	}
	return name
}

// operand writes x, in parentheses if it binds looser than min.
func (d *Dialect) operand(x ir.Expr, min int) (string, error) {
	s, prec, err := d.expr(x)
	if err != nil {
		return "", err
	}
	if prec < min {
		return "(" + s + ")", nil
	}
	return s, nil
}

// expr writes x and returns the precedence level of what it wrote.
func (d *Dialect) expr(x ir.Expr) (string, int, error) {
	switch x := x.(type) {
	case *ir.IntLit:
		if d.Int != nil {
			return d.Int(x.Value), precPrimary, nil
		}
		return strconv.FormatInt(x.Value, 10), precPrimary, nil

	case *ir.FloatLit:
		return formatFloat(x.Value), precPrimary, nil

	case *ir.StringLit:
		return strconv.Quote(x.Value), precPrimary, nil

	case *ir.BoolLit:
		if x.Value {
			return or(d.True, "true"), precPrimary, nil
		}
		return or(d.False, "false"), precPrimary, nil

	case *ir.Var:
		var b strings.Builder
		b.WriteString(d.VarName(x.Name))
		for _, i := range x.Indices {
			s, err := d.Expr(i)
			if err != nil {
				return "", 0, err
			}
			if d.Index != nil {
				s = d.Index(s, i)
			}
			b.WriteString("[" + s + "]")
		}
		return b.String(), precPrimary, nil

	case *ir.Unary:
		s, err := d.operand(x.X, precPower)
		if err != nil {
			return "", 0, err
		}
		return x.Op + s, precUnary, nil

	case *ir.Binary:
		return d.binary(x)

	case *ir.Convert:
		if d.Convert == nil {
			return d.expr(x.X)
		}
		s, err := d.Expr(x.X)
		if err != nil {
			return "", 0, err
		}
		return d.Convert(s, x.X.Type(), x.Typ), precPrimary, nil

	case *ir.Call:
		f, ok := d.Funcs[x.Func]
		if !ok {
			return "", 0, fmt.Errorf("%w: %s", errs.ErrUnsupportedFunction, x.Func)
		}
		args := make([]string, len(x.Args))
		for i, a := range x.Args {
			s, err := d.Expr(a)
			if err != nil {
				return "", 0, err
			}
			args[i] = s
		}
		s, err := f(args, x)
		if err != nil {
			return "", 0, err
		}
		return s, precPrimary, nil
	}
	panic(fmt.Sprintf("unknown expression %T", x))
}

func (d *Dialect) binary(x *ir.Binary) (string, int, error) {
	op, prec := x.Op, 0
	// A left operand at the level of the operator needs no parentheses, and
	// a right operand does, because the operators group from the left.
	left, right := 0, 1

	switch x.Op {
	case "||":
		op, prec = or(d.Or, "||"), precOr
	case "&&":
		op, prec = or(d.And, "&&"), precAnd
	case "==", "!=", "<", "<=", ">", ">=":
		// Languages disagree on what a < b < c means, so a comparison of
		// a comparison is always parenthesized.
		prec, left = precCompare, 1
		switch x.Op {
		case "==":
			op = or(d.Eq, "==")
		case "!=":
			op = or(d.Ne, "!=")
		}
		if d.Compare != nil {
			s, ok, err := d.compare(x)
			if ok || err != nil {
				return s, precCompare, err
			}
		}
	case "+", "-":
		prec = precAdd
	case "*":
		prec = precMul
	case "/":
		prec = precMul
		if isInteger(x.Operands) {
			op = or(d.IntDiv, "/")
		}
	case "**":
		if d.PowerOp == "" {
			return d.power(x)
		}
		op, prec, left, right = d.PowerOp, precPower, 1, 0
	default:
		panic("unknown operator " + x.Op)
	}

	l, err := d.operand(x.L, prec+left)
	if err != nil {
		return "", 0, err
	}
	r, err := d.operand(x.R, prec+right)
	if err != nil {
		return "", 0, err
	}
	s := l + " " + op + " " + r
	if x.Op == "/" && d.Quotient != nil && isInteger(x.Operands) {
		if q, ok := d.Quotient(s, x.Operands); ok {
			return q, precPrimary, nil
		}
	}
	return s, prec, nil
}

// compare writes x with the Compare function of the dialect. It reports false
// if the function leaves x to the operators.
func (d *Dialect) compare(x *ir.Binary) (string, bool, error) {
	l, err := d.operand(x.L, precPrimary)
	if err != nil {
		return "", false, err
	}
	r, err := d.operand(x.R, precPrimary)
	if err != nil {
		return "", false, err
	}
	s, ok := d.Compare(x.Op, l, r, x.Operands)
	return s, ok, nil
}

func (d *Dialect) power(x *ir.Binary) (string, int, error) {
	if d.Power == nil {
		return "", 0, fmt.Errorf("%w operator: **", errs.ErrUnsupported)
	}
	base, err := d.Expr(x.L)
	if err != nil {
		return "", 0, err
	}
	exp, err := d.Expr(x.R)
	if err != nil {
		return "", 0, err
	}
	s, err := d.Power(base, exp, x.Operands)
	if err != nil {
		return "", 0, err
	}
	return s, precPrimary, nil
}

func isInteger(t types.Type) bool {
	if t.Dims > 0 {
		return false
	}
	switch t.Kind {
	case types.Int, types.Int64, types.UntypedInt:
		return true
	}
	return false
}

// formatFloat writes v in the shortest form that reads back as v, and that
// the target language reads as a floating-point number.
func formatFloat(v float64) string {
	s := strconv.FormatFloat(v, 'g', -1, 64)
	if strings.ContainsAny(s, ".eE") {
		return s
	}
	return s + ".0"
}

func or(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

// Reserved returns a function for Dialect.Name that appends an underscore to
// the names in words, which the language reserves.
func Reserved(words ...string) func(string) string {
	reserved := make(map[string]bool, len(words))
	for _, w := range words {
		reserved[w] = true
	}
	return func(name string) string {
		if reserved[name] {
			return name + "_"
		}
		return name
	}
}
