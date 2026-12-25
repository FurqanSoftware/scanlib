// Package ir defines the form of a Scanspec that the code generators print:
// the statements that read the input, with typed expressions.
package ir

import "git.furqansoftware.net/toph/scanlib/types"

// Program is a lowered Scanspec.
type Program struct {
	Body []Stmt
}

// Stmt is a statement: *Decl, *Scan, *Scanln, *EOL, *Assign, *If, *ForRange,
// *ForScan or *ForScanln.
type Stmt interface {
	stmt()
}

// Decl declares variables of one type, each starting at its zero value.
type Decl struct {
	Names []string

	// Type is the type of each variable. For an array, Lengths holds the
	// length of each dimension, outermost first.
	Type    types.Type
	Lengths []Expr
}

// Scan reads one whitespace-separated token into each target.
type Scan struct {
	Targets []Target
}

// Scanln reads the rest of the current line into each target, one line per
// target.
type Scanln struct {
	Targets []Target
}

// EOL marks the end of a line of input.
type EOL struct{}

// Assign sets Target to Value.
type Assign struct {
	Target Target
	Value  Expr
}

// If runs the body of the first branch whose condition holds.
type If struct {
	Branches []Branch
}

// Branch is a branch of an If. Cond is nil for a final else branch.
type Branch struct {
	Cond Expr
	Body []Stmt
}

// ForRange runs Body with the int variable Index going from Low up to, but
// not including, High.
type ForRange struct {
	Index     string
	Low, High Expr
	Body      []Stmt
}

// ForScan reads a token into each target and runs Body, until the input ends.
type ForScan struct {
	Targets []Target
	Body    []Stmt
}

// ForScanln reads a line into each target and runs Body, until the input
// ends.
type ForScanln struct {
	Targets []Target
	Body    []Stmt
}

func (*Decl) stmt()      {}
func (*Scan) stmt()      {}
func (*Scanln) stmt()    {}
func (*EOL) stmt()       {}
func (*Assign) stmt()    {}
func (*If) stmt()        {}
func (*ForRange) stmt()  {}
func (*ForScan) stmt()   {}
func (*ForScanln) stmt() {}

// Target is a variable, or an element of an array variable, that a statement
// stores a value in.
type Target struct {
	Name    string
	Indices []Expr

	// Type is the type of the variable or element.
	Type types.Type
}

// Expr is an expression: *IntLit, *FloatLit, *StringLit, *BoolLit, *Var,
// *Unary, *Binary, *Convert or *Call.
type Expr interface {
	// Type returns the type of the expression's value. An expression made
	// only of literals has the type of an untyped constant.
	Type() types.Type
}

// IntLit is an integer literal.
type IntLit struct {
	Value int64
}

// FloatLit is a floating-point literal.
type FloatLit struct {
	Value float64
}

// StringLit is a string literal.
type StringLit struct {
	Value string
}

// BoolLit is true or false.
type BoolLit struct {
	Value bool
}

// Var reads a variable. With Indices, it reads an element of an array, or an
// array of fewer dimensions if there are fewer indices than dimensions.
type Var struct {
	Name    string
	Indices []Expr
	Typ     types.Type
}

// Unary applies the operator Op, which is "-", to X.
type Unary struct {
	Op  string
	X   Expr
	Typ types.Type
}

// Binary applies the operator Op to L and R. Op is one of
// "||", "&&", "==", "!=", "<", "<=", ">", ">=", "+", "-", "*", "/" and "**".
type Binary struct {
	Op   string
	L, R Expr

	// Operands is the type the operator works in. L and R are of this type,
	// or are untyped constants. It tells integer division and integer power
	// from their floating-point forms.
	Operands types.Type
	Typ      types.Type
}

// Convert converts the numeric value of X to the numeric type Typ.
type Convert struct {
	X   Expr
	Typ types.Type
}

// Call calls the function Func with Args. A function in a module is named
// "module.function".
type Call struct {
	Func string
	Args []Expr
	Typ  types.Type
}

func (*IntLit) Type() types.Type    { return types.Type{Kind: types.UntypedInt} }
func (*FloatLit) Type() types.Type  { return types.Type{Kind: types.UntypedFloat} }
func (*StringLit) Type() types.Type { return types.Type{Kind: types.String} }
func (*BoolLit) Type() types.Type   { return types.Type{Kind: types.Bool} }
func (x *Var) Type() types.Type     { return x.Typ }
func (x *Unary) Type() types.Type   { return x.Typ }
func (x *Binary) Type() types.Type  { return x.Typ }
func (x *Convert) Type() types.Type { return x.Typ }
func (x *Call) Type() types.Type    { return x.Typ }
