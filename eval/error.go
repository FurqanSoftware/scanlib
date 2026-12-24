package eval

import (
	"fmt"
	"reflect"

	"git.furqansoftware.net/toph/scanlib/ast"
	"github.com/alecthomas/participle/v2/lexer"
)

type ErrUndefined struct {
	Pos  lexer.Position
	Name string
}

func (e ErrUndefined) Error() string {
	return fmt.Sprintf("%d:%d: undefined: "+e.Name, e.Pos.Line, e.Pos.Column)
}

// ErrRedeclared is returned when a Scanspec declares a name that the same
// block already declares.
type ErrRedeclared struct {
	Pos  lexer.Position
	Name string
}

func (e ErrRedeclared) Error() string {
	return fmt.Sprintf("%d:%d: redeclared: %s", e.Pos.Line, e.Pos.Column, e.Name)
}

// ErrUndefinedFunction is returned when a Scanspec calls a function that does not exist.
type ErrUndefinedFunction struct {
	Pos  lexer.Position
	Name string
}

func (e ErrUndefinedFunction) Error() string {
	return fmt.Sprintf("%d:%d: undefined function: %s", e.Pos.Line, e.Pos.Column, e.Name)
}

// ErrCantScanType is returned when a Scanspec scans into something other than
// a variable or array element of a basic type. Pos is the position of the
// statement, if known.
type ErrCantScanType struct {
	Pos lexer.Position
}

func (e ErrCantScanType) Error() string {
	if e.Pos.Line == 0 {
		return "can't scan type"
	}
	return fmt.Sprintf("%d:%d: can't scan type", e.Pos.Line, e.Pos.Column)
}

// ErrUnsupportedType is returned when a Scanspec declares a variable of a type
// that can't be evaluated, such as an array of arrays.
type ErrUnsupportedType struct {
	Pos lexer.Position
}

func (e ErrUnsupportedType) Error() string {
	return fmt.Sprintf("%d:%d: unsupported type", e.Pos.Line, e.Pos.Column)
}

// ErrInvalidArrayLength is returned when the length of an array is not an
// integer, or is negative.
type ErrInvalidArrayLength struct {
	Pos lexer.Position
}

func (e ErrInvalidArrayLength) Error() string {
	return fmt.Sprintf("%d:%d: invalid array bound", e.Pos.Line, e.Pos.Column)
}

// ErrInvalidArgument is returned when a function is called with the wrong
// number or types of arguments. Pos is the position of the call, if known.
type ErrInvalidArgument struct {
	Pos lexer.Position
}

func (e ErrInvalidArgument) Error() string {
	if e.Pos.Line == 0 {
		return "invalid argument"
	}
	return fmt.Sprintf("%d:%d: invalid argument", e.Pos.Line, e.Pos.Column)
}

// ErrInvalidPattern is returned when the pattern passed to a regexp function
// is not a valid regular expression.
type ErrInvalidPattern struct {
	Pos lexer.Position
	Err error
}

func (e ErrInvalidPattern) Error() string {
	return fmt.Sprintf("%d:%d: %s", e.Pos.Line, e.Pos.Column, e.Err)
}

func (e ErrInvalidPattern) Unwrap() error {
	return e.Err
}

type ErrInvalidOperation struct {
	Pos lexer.Position
}

func (e ErrInvalidOperation) Error() string {
	return fmt.Sprintf("%d:%d: invalid operation", e.Pos.Line, e.Pos.Column)
}

// ErrDivisionByZero is returned when an integer is divided by zero.
type ErrDivisionByZero struct {
	Pos lexer.Position
}

func (e ErrDivisionByZero) Error() string {
	return fmt.Sprintf("%d:%d: division by zero", e.Pos.Line, e.Pos.Column)
}

// ErrNegativeExponent is returned when an integer is raised to a negative
// integer power.
type ErrNegativeExponent struct {
	Pos lexer.Position
}

func (e ErrNegativeExponent) Error() string {
	return fmt.Sprintf("%d:%d: negative exponent", e.Pos.Line, e.Pos.Column)
}

type ErrNonIntegerIndex struct {
	Pos lexer.Position
}

func (e ErrNonIntegerIndex) Error() string {
	return fmt.Sprintf("%d:%d: non-integer index", e.Pos.Line, e.Pos.Column)
}

type ErrInvalidIndex struct {
	Pos    lexer.Position
	Index  int
	Length int
}

func (e ErrInvalidIndex) Error() string {
	if e.Index >= 0 {
		return fmt.Sprintf("%d:%d: invalid array index %d (out of bounds for %d-element array)", e.Pos.Line, e.Pos.Column, e.Index, e.Length)
	} else {
		return fmt.Sprintf("%d:%d: invalid array index %d (index must be non-negative)", e.Pos.Line, e.Pos.Column, e.Index)
	}
}

type ErrCheckError struct {
	Pos    lexer.Position
	Cursor Cursor
	Expr   *ast.Expr
	Values Values
}

func (e ErrCheckError) Error() string {
	vars := []string{}
	varsseen := map[string]bool{}
	ast.Inspect(e.Expr, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Variable:
			if varsseen[n.Ident] || len(n.Indices) > 0 {
				return true
			}
			varsseen[n.Ident] = true
			vars = append(vars, n.Ident)
		}
		return len(vars) < 3
	})
	s := []byte{}
	for _, t := range e.Expr.Tokens {
		s = append(s, []byte(t.Value)...)
	}
	msg := fmt.Sprintf("%d:%d~%d:%d: check error %s", e.Pos.Line, e.Pos.Column, e.Cursor.Ln, e.Cursor.Col, ellipsize(s, 20))
	if len(vars) > 0 {
		msg += " ("
		for i, k := range vars {
			if i > 0 {
				msg += ", "
			}
			v := e.Values[k]
			if v.Kind() == reflect.Ptr {
				v = v.Elem()
			}
			msg += fmt.Sprintf("%s=%#v", k, v.Interface())
		}
		msg += ")"
	}
	return msg
}

type ErrExpectedEOL struct {
	Pos    lexer.Position
	Got    []byte
	Cursor Cursor
}

func (e ErrExpectedEOL) Error() string {
	return fmt.Sprintf("%d:%d~%d:%d: want EOL, got %q", e.Pos.Line, e.Pos.Column, e.Cursor.Ln, e.Cursor.Col, e.Got)

}

type ErrUnexpectedEOL struct {
	Pos lexer.Position
}

func (e ErrUnexpectedEOL) Error() string {
	return fmt.Sprintf("%d:%d: unwanted EOL", e.Pos.Line, e.Pos.Column)
}

type ErrExpectedEOF struct {
	Pos lexer.Position
	Got []byte
}

func (e ErrExpectedEOF) Error() string {
	return fmt.Sprintf("%d:%d: want EOF, got trailing %q", e.Pos.Line, e.Pos.Column, e.Got)
}

type ErrUnexpectedEOF struct {
	Pos lexer.Position
}

func (e ErrUnexpectedEOF) Error() string {
	return fmt.Sprintf("%d:%d: unwanted EOF", e.Pos.Line, e.Pos.Column)
}

type ErrBadParse struct {
	Pos    lexer.Position
	Want   string
	Got    []byte
	Cursor Cursor
}

func (e ErrBadParse) Error() string {
	return fmt.Sprintf("%d:%d~%d:%d: parse error: want %s, got %q", e.Pos.Line, e.Pos.Column, e.Cursor.Ln, e.Cursor.Col, e.Want, e.Got)
}

// Cursor represents a position in the input stream.
type Cursor struct {
	Ln, Col int
}

func ellipsize(b []byte, n int) string {
	r := []rune(string(b))
	if len(r) > n {
		return string(r[:n]) + "..."
	}
	return string(r)
}

func catch(err error) {
	if err != nil {
		panic(err)
	}
}
