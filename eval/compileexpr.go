package eval

import (
	"math"

	"git.furqansoftware.net/toph/scanlib/ast"
	"git.furqansoftware.net/toph/scanlib/types"
	"github.com/alecthomas/participle/v2/lexer"
)

// Compiled expressions. A value of type int or int64 is computed as an int64,
// and a value of type float32 or float64 as a float64. They panic with an
// error if the evaluation fails.
type (
	intExpr    func(*state) int64
	floatExpr  func(*state) float64
	stringExpr func(*state) string
	boolExpr   func(*state) bool
	arrayExpr  func(*state) *array
)

// operand is a compiled expression: its static type and the closure that
// computes it. Only the closure for the type's storage is set. An operand of
// an untyped constant type has no closure until convert gives it a type.
type operand struct {
	typ typ

	// constant reports that the value is known at compile time. The field
	// below for the type's storage then holds it, with untyped constants
	// held like their typed counterparts.
	constant bool
	ci       int64
	cf       float64
	cs       string
	cb       bool

	i intExpr
	f floatExpr
	s stringExpr
	b boolExpr
	a arrayExpr
}

func untypedInt(v int64) operand {
	return operand{typ: typUntypedInt, constant: true, ci: v}
}

func untypedFloat(v float64) operand {
	return operand{typ: typUntypedFloat, constant: true, cf: v}
}

func constString(v string) operand {
	return operand{typ: typString, constant: true, cs: v, s: func(*state) string { return v }}
}

func constBool(v bool) operand {
	return operand{typ: typBool, constant: true, cb: v, b: func(*state) bool { return v }}
}

// floatValue returns the value of the numeric constant o as a float64.
func (o operand) floatValue() float64 {
	if o.typ.isInteger() {
		return float64(o.ci)
	}
	return o.cf
}

// round32 returns f with its result rounded to float32 precision.
func round32(f floatExpr) floatExpr {
	return func(s *state) float64 { return float64(float32(f(s))) }
}

// typed returns o with its default type if it is an untyped constant, and o
// itself otherwise.
func typed(o operand) operand {
	if !o.typ.isUntyped() {
		return o
	}
	return convert(o, defaultType(o.typ, o.ci))
}

// convert returns o as an operand of the typed numeric type t. The type of o
// must be numeric and assignable to t, or the other float type.
func convert(o operand, t typ) operand {
	if o.typ == t {
		return o
	}

	if t.isInteger() {
		if o.typ.isUntyped() {
			v := o.ci
			o.i = func(*state) int64 { return v }
		}
		o.typ = t
		return o
	}

	switch {
	case o.typ.isUntyped():
		v := o.floatValue()
		if t == typFloat32 {
			v = float64(float32(v))
		}
		o.cf = v
		o.f = func(*state) float64 { return v }

	case o.typ.isInteger():
		i := o.i
		o.f = func(s *state) float64 { return float64(i(s)) }
		o.cf = float64(o.ci)
		if t == typFloat32 {
			o.f = round32(o.f)
			o.cf = float64(float32(o.cf))
		}

	case t == typFloat32:
		o.f = round32(o.f)
		o.cf = float64(float32(o.cf))
	}
	o.i = nil
	o.typ = t
	return o
}

// compiler compiles the nodes of a spec's AST into closures, resolving names
// in scope.
type compiler struct {
	scope *scope

	// info collects the types of the nodes compiled, if it is not nil.
	info *types.Info
}

func (c *compiler) expr(n *ast.Expr) (operand, error) {
	l, err := c.logicalOr(n.Left)
	if err != nil {
		return operand{}, err
	}
	for _, x := range n.Right {
		r, err := c.logicalOr(x.LogicalOr)
		if err != nil {
			return operand{}, err
		}
		if l.typ != typBool || r.typ != typBool {
			return operand{}, ErrInvalidOperation{Pos: x.Pos}
		}
		lb, rb := l.b, r.b
		l = operand{typ: typBool, b: func(s *state) bool { return lb(s) || rb(s) }}
		c.recordOp(x, typBool, typBool)
	}
	c.record(n, l.typ)
	return l, nil
}

func (c *compiler) logicalOr(n *ast.LogicalOr) (operand, error) {
	l, err := c.logicalAnd(n.Left)
	if err != nil {
		return operand{}, err
	}
	for _, x := range n.Right {
		r, err := c.logicalAnd(x.LogicalAnd)
		if err != nil {
			return operand{}, err
		}
		if l.typ != typBool || r.typ != typBool {
			return operand{}, ErrInvalidOperation{Pos: x.Pos}
		}
		lb, rb := l.b, r.b
		l = operand{typ: typBool, b: func(s *state) bool { return lb(s) && rb(s) }}
		c.recordOp(x, typBool, typBool)
	}
	c.record(n, l.typ)
	return l, nil
}

func (c *compiler) logicalAnd(n *ast.LogicalAnd) (operand, error) {
	l, err := c.relative(n.Left)
	if err != nil {
		return operand{}, err
	}
	for _, x := range n.Right {
		r, err := c.relative(x.Relative)
		if err != nil {
			return operand{}, err
		}
		operands, _ := unify(l.typ, r.typ)
		l, err = comparison(x.Pos, x.Operator, l, r)
		if err != nil {
			return operand{}, err
		}
		c.recordOp(x, l.typ, operands)
	}
	c.record(n, l.typ)
	return l, nil
}

func (c *compiler) relative(n *ast.Relative) (operand, error) {
	l, err := c.addition(n.Left)
	if err != nil {
		return operand{}, err
	}
	for _, x := range n.Right {
		r, err := c.addition(x.Addition)
		if err != nil {
			return operand{}, err
		}
		l, err = arithmetic(x.Pos, x.Operator, l, r)
		if err != nil {
			return operand{}, err
		}
		c.recordOp(x, l.typ, l.typ)
	}
	c.record(n, l.typ)
	return l, nil
}

func (c *compiler) addition(n *ast.Addition) (operand, error) {
	l, err := c.multiplication(n.Left)
	if err != nil {
		return operand{}, err
	}
	for _, x := range n.Right {
		r, err := c.multiplication(x.Factor)
		if err != nil {
			return operand{}, err
		}
		l, err = arithmetic(x.Pos, x.Operator, l, r)
		if err != nil {
			return operand{}, err
		}
		c.recordOp(x, l.typ, l.typ)
	}
	c.record(n, l.typ)
	return l, nil
}

func (c *compiler) multiplication(n *ast.Multiplication) (operand, error) {
	v, err := c.unary(n.Unary)
	if err != nil {
		return operand{}, err
	}
	if n.Exponent == nil {
		c.record(n, v.typ)
		return v, nil
	}
	exp, err := c.primary(n.Exponent)
	if err != nil {
		return operand{}, err
	}
	o, err := power(n.Exponent.Pos, v, exp)
	if err != nil {
		return operand{}, err
	}
	c.recordOp(n, o.typ, o.typ)
	return o, nil
}

func (c *compiler) unary(n *ast.Unary) (operand, error) {
	o, err := c.unaryOperand(n)
	if err != nil {
		return operand{}, err
	}
	c.record(n, o.typ)
	return o, nil
}

func (c *compiler) unaryOperand(n *ast.Unary) (operand, error) {
	if n.Negated == nil {
		return c.primary(n.Value)
	}

	v, err := c.primary(n.Negated)
	if err != nil {
		return operand{}, err
	}
	switch {
	case v.typ == typUntypedInt:
		return untypedInt(-v.ci), nil
	case v.typ == typUntypedFloat:
		return untypedFloat(-v.cf), nil
	case v.typ.isInteger():
		i := v.i
		return operand{typ: v.typ, i: func(s *state) int64 { return -i(s) }}, nil
	case v.typ.isFloat():
		f := v.f
		return operand{typ: v.typ, f: func(s *state) float64 { return -f(s) }}, nil
	}
	return operand{}, ErrInvalidOperation{Pos: n.Negated.Pos}
}

func (c *compiler) primary(n *ast.Primary) (operand, error) {
	o, err := c.primaryOperand(n)
	if err != nil {
		return operand{}, err
	}
	c.record(n, o.typ)
	return o, nil
}

func (c *compiler) primaryOperand(n *ast.Primary) (operand, error) {
	switch {
	case n.BasicLit != nil:
		switch {
		case n.BasicLit.FloatLit != nil:
			return untypedFloat(*n.BasicLit.FloatLit), nil
		case n.BasicLit.IntLit != nil:
			return untypedInt(*n.BasicLit.IntLit), nil
		case n.BasicLit.StringLit != nil:
			return constString(*n.BasicLit.StringLit), nil
		}

	case n.ModuleCallExpr != nil:
		return c.call(n.Pos, n.ModuleCallExpr.Module+"."+n.ModuleCallExpr.Ident, n.ModuleCallExpr.Args)

	case n.CallExpr != nil:
		return c.call(n.Pos, n.CallExpr.Ident, n.CallExpr.Args)

	case n.Variable != nil:
		return c.variable(n.Pos, n.Variable)

	case n.SubExpr != nil:
		return c.expr(n.SubExpr)
	}

	panic("unreachable")
}

func (c *compiler) variable(pos lexer.Position, n *ast.Variable) (operand, error) {
	sym := c.scope.lookup(n.Ident)
	if sym == nil {
		return operand{}, ErrUndefined{Pos: pos, Name: n.Ident}
	}

	idx, err := c.indices(sym.typ, n.Indices)
	if err != nil {
		return operand{}, err
	}

	switch {
	case sym.constant:
		return constBool(sym.value), nil
	case !sym.typ.isArray():
		return scalar(sym), nil
	}

	slot := sym.slot
	o := operand{typ: sym.typ, a: func(s *state) *array { return &s.arrays[slot] }}
	switch {
	case len(idx) == 0:
		return o, nil
	case sym.typ.dims == 1:
		return element(idx[0].pos, o, idx[0].expr), nil
	}

	t := sym.typ
	for range idx {
		t = t.elem()
	}
	off := offset(slot, idx)
	if t.isArray() {
		k, n := t.kind, len(idx)
		return operand{typ: t, a: func(s *state) *array { return s.arrays[slot].sub(k, n, off(s)) }}, nil
	}

	o = operand{typ: t}
	switch t.kind {
	case kindBool:
		o.b = func(s *state) bool { return s.arrays[slot].bools[off(s)] }
	case kindInt:
		o.i = func(s *state) int64 { return int64(s.arrays[slot].ints[off(s)]) }
	case kindInt64:
		o.i = func(s *state) int64 { return s.arrays[slot].int64s[off(s)] }
	case kindFloat32:
		o.f = func(s *state) float64 { return float64(s.arrays[slot].float32s[off(s)]) }
	case kindFloat64:
		o.f = func(s *state) float64 { return s.arrays[slot].float64s[off(s)] }
	case kindString:
		o.s = func(s *state) string { return s.arrays[slot].strings[off(s)] }
	}
	return o, nil
}

// index is a compiled index expression and its position.
type index struct {
	pos  lexer.Position
	expr intExpr
}

// indices compiles the index expressions xs, which apply to a value of type
// t. It returns an error if there are more of them than t has dimensions, or
// if one is not an integer.
func (c *compiler) indices(t typ, xs []ast.Expr) ([]index, error) {
	if len(xs) == 0 {
		return nil, nil
	}
	idx := make([]index, 0, len(xs))
	for k := range xs {
		x := &xs[k]
		if k >= int(t.dims) {
			return nil, ErrInvalidOperation{Pos: x.Pos}
		}
		o, err := c.expr(x)
		if err != nil {
			return nil, err
		}
		if !o.typ.isInteger() {
			return nil, ErrNonIntegerIndex{Pos: x.Pos}
		}
		idx = append(idx, index{pos: x.Pos, expr: convert(o, typInt64).i})
	}
	return idx, nil
}

// offset returns a closure that evaluates idx as the indices of the first
// dimensions of the array in slot, which has more than one dimension, and
// returns their row-major offset within those dimensions. The closure panics
// with ErrInvalidIndex if an index is out of range for its dimension.
func offset(slot int, idx []index) func(*state) int {
	if len(idx) == 2 {
		i, j := idx[0], idx[1]
		return func(s *state) int {
			dims := s.arrays[slot].dims
			return checkIndex(i.pos, i.expr(s), dims[0])*dims[1] + checkIndex(j.pos, j.expr(s), dims[1])
		}
	}
	return func(s *state) int {
		dims := s.arrays[slot].dims
		off := 0
		for k, x := range idx {
			off = off*dims[k] + checkIndex(x.pos, x.expr(s), dims[k])
		}
		return off
	}
}

// scalar returns an operand that reads the non-array variable sym.
func scalar(sym *symbol) operand {
	slot := sym.slot
	o := operand{typ: sym.typ}
	switch sym.typ.storage() {
	case storageInt:
		o.i = func(s *state) int64 { return s.ints[slot] }
	case storageFloat:
		o.f = func(s *state) float64 { return s.floats[slot] }
	case storageString:
		o.s = func(s *state) string { return s.strings[slot] }
	case storageBool:
		o.b = func(s *state) bool { return s.bools[slot] }
	}
	return o
}

// at returns a[i], or panics with ErrInvalidIndex if i is out of range.
func at[T any](pos lexer.Position, a []T, i int64) T {
	if i < 0 || i >= int64(len(a)) {
		panic(ErrInvalidIndex{Pos: pos, Index: int(i), Length: len(a)})
	}
	return a[i]
}

// element returns an operand that reads the element of the array operand arr
// at index idx. The index expression is at pos.
func element(pos lexer.Position, arr operand, idx intExpr) operand {
	a := arr.a
	o := operand{typ: arr.typ.elem()}
	switch arr.typ.kind {
	case kindBool:
		o.b = func(s *state) bool { return at(pos, a(s).bools, idx(s)) }
	case kindInt:
		o.i = func(s *state) int64 { return int64(at(pos, a(s).ints, idx(s))) }
	case kindInt64:
		o.i = func(s *state) int64 { return at(pos, a(s).int64s, idx(s)) }
	case kindFloat32:
		o.f = func(s *state) float64 { return float64(at(pos, a(s).float32s, idx(s))) }
	case kindFloat64:
		o.f = func(s *state) float64 { return at(pos, a(s).float64s, idx(s)) }
	case kindString:
		o.s = func(s *state) string { return at(pos, a(s).strings, idx(s)) }
	}
	return o
}

// comparison returns the operand for l op r, where op is a relational
// operator at pos.
func comparison(pos lexer.Position, op ast.Operator, l, r operand) (operand, error) {
	t, ok := unify(l.typ, r.typ)
	if !ok {
		return operand{}, ErrInvalidOperation{Pos: pos}
	}

	var b boolExpr
	switch {
	case t.isInteger():
		b = compare(op, convert(l, typInt64).i, convert(r, typInt64).i)

	case t.isFloat():
		if t.isUntyped() {
			t = typFloat64
		}
		b = compare(op, convert(l, t).f, convert(r, t).f)

	case t == typString:
		if op == "==" || op == "!=" {
			b = compare(op, l.s, r.s)
		}

	case t == typBool:
		lb, rb := l.b, r.b
		switch op {
		case "==":
			b = func(s *state) bool { return lb(s) == rb(s) }
		case "!=":
			b = func(s *state) bool { return lb(s) != rb(s) }
		}
	}
	if b == nil {
		return operand{}, ErrInvalidOperation{Pos: pos}
	}
	return operand{typ: typBool, b: b}, nil
}

// compare returns the closure for l op r, or nil if op is not a relational
// operator.
func compare[T int64 | float64 | string](op ast.Operator, l, r func(*state) T) boolExpr {
	switch op {
	case "==":
		return func(s *state) bool { return l(s) == r(s) }
	case "!=":
		return func(s *state) bool { return l(s) != r(s) }
	case "<=":
		return func(s *state) bool { return l(s) <= r(s) }
	case ">=":
		return func(s *state) bool { return l(s) >= r(s) }
	case "<":
		return func(s *state) bool { return l(s) < r(s) }
	case ">":
		return func(s *state) bool { return l(s) > r(s) }
	}
	return nil
}

// arithmetic returns the operand for l op r, where op is one of + - * / at
// pos.
func arithmetic(pos lexer.Position, op ast.Operator, l, r operand) (operand, error) {
	t, ok := unify(l.typ, r.typ)
	if !ok || !t.isNumeric() {
		return operand{}, ErrInvalidOperation{Pos: pos}
	}

	switch {
	case t == typUntypedInt:
		if op == "/" && r.ci == 0 {
			return operand{}, ErrDivisionByZero{Pos: pos}
		}
		return untypedInt(fold(op, l.ci, r.ci)), nil

	case t == typUntypedFloat:
		return untypedFloat(fold(op, l.floatValue(), r.floatValue())), nil

	case t.isInteger():
		l, r = convert(l, t), convert(r, t)
		if op != "/" {
			return operand{typ: t, i: arith(op, l.i, r.i)}, nil
		}
		if r.constant && r.ci == 0 {
			return operand{}, ErrDivisionByZero{Pos: pos}
		}
		li, ri := l.i, r.i
		return operand{typ: t, i: func(s *state) int64 {
			d := ri(s)
			if d == 0 {
				panic(ErrDivisionByZero{Pos: pos})
			}
			return li(s) / d
		}}, nil
	}

	l, r = convert(l, t), convert(r, t)
	f := arith(op, l.f, r.f)
	if t == typFloat32 {
		f = round32(f)
	}
	return operand{typ: t, f: f}, nil
}

// fold returns the value of the constant expression l op r.
func fold[T int64 | float64](op ast.Operator, l, r T) T {
	switch op {
	case "+":
		return l + r
	case "-":
		return l - r
	case "*":
		return l * r
	case "/":
		return l / r
	}
	panic("unreachable")
}

// arith returns the closure for l op r. Integer division is not handled here,
// since it needs a check for a zero divisor.
func arith[T int64 | float64](op ast.Operator, l, r func(*state) T) func(*state) T {
	switch op {
	case "+":
		return func(s *state) T { return l(s) + r(s) }
	case "-":
		return func(s *state) T { return l(s) - r(s) }
	case "*":
		return func(s *state) T { return l(s) * r(s) }
	case "/":
		return func(s *state) T { return l(s) / r(s) }
	}
	panic("unreachable")
}

// power returns the operand for base ** exp, where the exponent is at pos. An
// integer raised to an integer is an integer, and the exponent must not be
// negative. With a float on either side the result is a float64.
func power(pos lexer.Position, base, exp operand) (operand, error) {
	t, ok := unify(base.typ, exp.typ)
	if !ok || !t.isNumeric() {
		return operand{}, ErrInvalidOperation{Pos: pos}
	}

	switch {
	case t == typUntypedInt:
		if exp.ci < 0 {
			return operand{}, ErrNegativeExponent{Pos: pos}
		}
		return untypedInt(powInt64(base.ci, exp.ci)), nil

	case t == typUntypedFloat:
		return untypedFloat(math.Pow(base.floatValue(), exp.floatValue())), nil

	case t.isInteger():
		base, exp = convert(base, t), convert(exp, t)
		if exp.constant && exp.ci < 0 {
			return operand{}, ErrNegativeExponent{Pos: pos}
		}
		bi, ei := base.i, exp.i
		return operand{typ: t, i: func(s *state) int64 {
			e := ei(s)
			if e < 0 {
				panic(ErrNegativeExponent{Pos: pos})
			}
			return powInt64(bi(s), e)
		}}, nil
	}

	bf, ef := convert(base, typFloat64).f, convert(exp, typFloat64).f
	return operand{typ: typFloat64, f: func(s *state) float64 { return math.Pow(bf(s), ef(s)) }}, nil
}
