package eval

import (
	"errors"
	"io"
	"math"

	"git.furqansoftware.net/toph/scanlib/ast"
	"github.com/alecthomas/participle/v2/lexer"
)

// stmt is a compiled statement. It panics with an error if the evaluation
// fails.
type stmt func(*state)

// sequence returns a statement that runs stmts in order.
func sequence(stmts []stmt) stmt {
	if len(stmts) == 1 {
		return stmts[0]
	}
	return func(s *state) {
		for _, st := range stmts {
			st(s)
		}
	}
}

// block compiles the statements of n in the current scope.
func (c *compiler) block(n *ast.Block) (stmt, error) {
	stmts := make([]stmt, 0, len(n.Statements))
	for _, x := range n.Statements {
		st, err := c.statement(x)
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, st)
	}
	return func(s *state) {
		for _, st := range stmts {
			if s.done != nil {
				select {
				case <-s.done:
					panic(s.ctx.Err())
				default:
				}
			}
			st(s)
		}
	}, nil
}

// nested compiles the statements of n in a new scope enclosed by the current
// one.
func (c *compiler) nested(n *ast.Block) (stmt, error) {
	outer := c.scope
	c.scope = outer.child()
	defer func() { c.scope = outer }()
	return c.block(n)
}

func (c *compiler) statement(n *ast.Statement) (stmt, error) {
	switch {
	case n.VarDecl != nil:
		return c.varDecl(n.Pos, n.VarDecl)

	case n.ScanStmt != nil:
		scan, err := c.scan(n.ScanStmt.Pos, n.ScanStmt.RefList, false)
		if err != nil {
			return nil, err
		}
		return scan.stmt(), nil

	case n.ScanlnStmt != nil:
		scan, err := c.scan(n.ScanlnStmt.Pos, n.ScanlnStmt.RefList, true)
		if err != nil {
			return nil, err
		}
		return scan.stmt(), nil

	case n.CheckStmt != nil:
		return c.check(n.CheckStmt)

	case n.IfStmt != nil:
		return c.ifStmt(n.IfStmt)

	case n.ForStmt != nil:
		return c.forStmt(n.Pos, n.ForStmt)

	case n.EOLStmt != nil:
		pos := n.EOLStmt.Pos
		return func(s *state) {
			eol, err := s.input.isAtEOL()
			if err != nil {
				panic(err)
			}
			if !eol {
				panic(ErrExpectedEOL{Pos: pos, Got: s.input.token, Cursor: s.input.cur})
			}
		}, nil

	case n.EOFStmt != nil:
		pos := n.EOFStmt.Pos
		return func(s *state) {
			eof, err := s.input.isAtEOF()
			if err != nil {
				panic(err)
			}
			if !eof {
				panic(ErrExpectedEOF{Pos: pos, Got: s.input.token})
			}
		}, nil

	case n.AssignStmt != nil:
		return c.assign(n.AssignStmt)
	}

	panic("unreachable")
}

// varDecl compiles a variable declaration at pos. The statement gives each
// variable its zero value, or a new array, every time it runs.
func (c *compiler) varDecl(pos lexer.Position, n *ast.VarDecl) (stmt, error) {
	spec := &n.VarSpec
	stmts := make([]stmt, 0, len(spec.IdentList))

	if spec.Type.TypeName != nil {
		t, ok := basicTypes[*spec.Type.TypeName]
		if !ok {
			return nil, ErrUnsupportedType{Pos: pos}
		}
		for _, name := range spec.IdentList {
			sym, err := c.scope.declare(pos, name, t)
			if err != nil {
				return nil, err
			}
			stmts = append(stmts, zero(sym))
		}
		c.record(n, t)
		return sequence(stmts), nil
	}

	var lengths []index
	elem := &spec.Type
	for elem.TypeLit != nil {
		at := elem.TypeLit.ArrayType
		if len(lengths) == maxDims {
			return nil, ErrUnsupportedType{Pos: pos}
		}
		length, err := c.expr(&at.ArrayLength)
		if err != nil {
			return nil, err
		}
		if !length.typ.isInteger() {
			return nil, ErrInvalidArrayLength{Pos: at.ArrayLength.Pos}
		}
		length = convert(length, typInt64)
		if length.constant && length.ci < 0 {
			return nil, ErrInvalidArrayLength{Pos: at.ArrayLength.Pos}
		}
		lengths = append(lengths, index{pos: at.ArrayLength.Pos, expr: length.i})
		elem = &at.ElementType
	}
	t, ok := basicTypes[*elem.TypeName]
	if !ok {
		return nil, ErrUnsupportedType{Pos: pos}
	}
	for range lengths {
		t = arrayOf(t)
	}
	for _, name := range spec.IdentList {
		sym, err := c.scope.declare(pos, name, t)
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, allocate(sym, lengths))
	}
	c.record(n, t)
	return sequence(stmts), nil
}

// zero returns a statement that sets the non-array variable sym to its zero
// value.
func zero(sym *symbol) stmt {
	slot := sym.slot
	switch sym.typ.storage() {
	case storageInt:
		return func(s *state) { s.ints[slot] = 0 }
	case storageFloat:
		return func(s *state) { s.floats[slot] = 0 }
	case storageString:
		return func(s *state) { s.strings[slot] = "" }
	default:
		return func(s *state) { s.bools[slot] = false }
	}
}

// allocate returns a statement that sets the array variable sym to a new
// array with a dimension for each of lengths. The statement panics with
// ErrInvalidArrayLength if a length is negative, or if the array would have
// more elements than an int can count.
func allocate(sym *symbol, lengths []index) stmt {
	slot := sym.slot
	k := sym.typ.kind
	size := func(s *state, length index) int {
		n := length.expr(s)
		if n < 0 || n > math.MaxInt {
			panic(ErrInvalidArrayLength{Pos: length.pos})
		}
		return int(n)
	}

	if len(lengths) == 1 {
		length := lengths[0]
		return func(s *state) { s.arrays[slot] = newArray(k, size(s, length), nil) }
	}
	return func(s *state) {
		dims := make([]int, len(lengths))
		empty := false
		for i, length := range lengths {
			dims[i] = size(s, length)
			empty = empty || dims[i] == 0
		}
		n := 0
		if !empty {
			n = 1
			for i, d := range dims {
				if n > math.MaxInt/d {
					panic(ErrInvalidArrayLength{Pos: lengths[i].pos})
				}
				n *= d
			}
		}
		s.arrays[slot] = newArray(k, n, dims)
	}
}

// target is a compiled reference to something that holds a value: a variable
// or an element of an array.
type target struct {
	// typ is the type of the variable or element. It is an array type if
	// the reference names an array without an index, which has no setters.
	typ typ

	// index evaluates and checks the index of an array element, for the
	// setters. It is nil for a variable, whose setters ignore the index.
	index func(*state) int

	// The setter for the storage of typ is set.
	setInt    func(*state, int, int64)
	setFloat  func(*state, int, float64)
	setString func(*state, int, string)
	setBool   func(*state, int, bool)
}

// checkIndex returns i as an index into an array of n elements, or panics
// with ErrInvalidIndex if it is out of range.
func checkIndex(pos lexer.Position, i int64, n int) int {
	if i < 0 || i >= int64(n) {
		panic(ErrInvalidIndex{Pos: pos, Index: int(i), Length: n})
	}
	return int(i)
}

// target compiles the reference n, which is part of the statement at pos.
func (c *compiler) target(pos lexer.Position, n *ast.Reference) (target, error) {
	sym := c.scope.lookup(n.Ident)
	if sym == nil {
		return target{}, ErrUndefined{Pos: pos, Name: n.Ident}
	}
	if sym.constant {
		return target{}, ErrInvalidOperation{Pos: pos}
	}
	slot := sym.slot

	idx, err := c.indices(sym.typ, n.Indices)
	if err != nil {
		return target{}, err
	}
	rt := sym.typ
	for range idx {
		rt = rt.elem()
	}
	c.record(n, rt)

	if !sym.typ.isArray() {
		t := target{typ: sym.typ}
		switch sym.typ.storage() {
		case storageInt:
			t.setInt = func(s *state, _ int, v int64) { s.ints[slot] = v }
		case storageFloat:
			t.setFloat = func(s *state, _ int, v float64) { s.floats[slot] = v }
		case storageString:
			t.setString = func(s *state, _ int, v string) { s.strings[slot] = v }
		case storageBool:
			t.setBool = func(s *state, _ int, v bool) { s.bools[slot] = v }
		}
		return t, nil
	}

	t := target{typ: sym.typ}
	for range idx {
		t.typ = t.typ.elem()
	}
	if t.typ.isArray() {
		return t, nil
	}

	// The setters take an offset into the elements, which is the index
	// itself for an array of one dimension.
	i, ipos := idx[0].expr, idx[0].pos
	switch sym.typ.kind {
	case kindBool:
		t.index = func(s *state) int { return checkIndex(ipos, i(s), len(s.arrays[slot].bools)) }
		t.setBool = func(s *state, k int, v bool) { s.arrays[slot].bools[k] = v }
	case kindInt:
		t.index = func(s *state) int { return checkIndex(ipos, i(s), len(s.arrays[slot].ints)) }
		t.setInt = func(s *state, k int, v int64) { s.arrays[slot].ints[k] = int(v) }
	case kindInt64:
		t.index = func(s *state) int { return checkIndex(ipos, i(s), len(s.arrays[slot].int64s)) }
		t.setInt = func(s *state, k int, v int64) { s.arrays[slot].int64s[k] = v }
	case kindFloat32:
		t.index = func(s *state) int { return checkIndex(ipos, i(s), len(s.arrays[slot].float32s)) }
		t.setFloat = func(s *state, k int, v float64) { s.arrays[slot].float32s[k] = float32(v) }
	case kindFloat64:
		t.index = func(s *state) int { return checkIndex(ipos, i(s), len(s.arrays[slot].float64s)) }
		t.setFloat = func(s *state, k int, v float64) { s.arrays[slot].float64s[k] = v }
	case kindString:
		t.index = func(s *state) int { return checkIndex(ipos, i(s), len(s.arrays[slot].strings)) }
		t.setString = func(s *state, k int, v string) { s.arrays[slot].strings[k] = v }
	}
	if sym.typ.dims > 1 {
		t.index = offset(slot, idx)
	}
	return t, nil
}

func (c *compiler) assign(n *ast.AssignStmt) (stmt, error) {
	t, err := c.target(n.Pos, &n.Ref)
	if err != nil {
		return nil, err
	}
	val, err := c.expr(&n.Value)
	if err != nil {
		return nil, err
	}
	if t.typ.isArray() || !assignable(t.typ, val.typ) {
		return nil, ErrInvalidOperation{Pos: n.Pos}
	}
	if t.typ.isNumeric() {
		val = convert(val, t.typ)
	}

	switch t.typ.storage() {
	case storageInt:
		return store(t.index, t.setInt, val.i), nil
	case storageFloat:
		return store(t.index, t.setFloat, val.f), nil
	case storageString:
		return store(t.index, t.setString, val.s), nil
	default:
		return store(t.index, t.setBool, val.b), nil
	}
}

// store returns a statement that evaluates a target's index, if it has one,
// and then val, and sets the target to the value.
func store[T any, F ~func(*state) T](index func(*state) int, set func(*state, int, T), val F) stmt {
	if index == nil {
		return func(s *state) { set(s, 0, val(s)) }
	}
	return func(s *state) {
		i := index(s)
		set(s, i, val(s))
	}
}

// scanner is a compiled scan or scanln statement. It returns
// ErrUnexpectedEOF if the input ends before all values are read, and panics
// with any error that is not about the input.
type scanner func(*state) error

// stmt returns the statement that runs sc and fails on any error.
func (sc scanner) stmt() stmt {
	return func(s *state) {
		if err := sc(s); err != nil {
			panic(err)
		}
	}
}

// scan compiles a scan statement at pos that reads into refs, or a scanln
// statement if line is true.
func (c *compiler) scan(pos lexer.Position, refs []ast.Reference, line bool) (scanner, error) {
	scanners := make([]scanner, 0, len(refs))
	for k := range refs {
		t, err := c.target(pos, &refs[k])
		if err != nil {
			return nil, err
		}

		var sc scanner
		switch {
		case t.typ.isArray():
		case line:
			if t.typ == typString {
				sc = read(pos, t.index, t.setString, (*Input).readStringLn)
			}
		case t.typ == typBool:
			sc = read(pos, t.index, t.setBool, (*Input).readBool)
		case t.typ == typInt:
			sc = read(pos, t.index, t.setInt, func(in *Input) (int64, error) {
				v, err := in.readInt()
				return int64(v), err
			})
		case t.typ == typInt64:
			sc = read(pos, t.index, t.setInt, (*Input).readInt64)
		case t.typ == typFloat32:
			sc = read(pos, t.index, t.setFloat, func(in *Input) (float64, error) {
				v, err := in.readFloat32()
				return float64(v), err
			})
		case t.typ == typFloat64:
			sc = read(pos, t.index, t.setFloat, (*Input).readFloat64)
		case t.typ == typString:
			sc = read(pos, t.index, t.setString, (*Input).readString)
		}
		if sc == nil {
			return nil, ErrCantScanType{Pos: pos}
		}
		scanners = append(scanners, sc)
	}

	if len(scanners) == 1 {
		return scanners[0], nil
	}
	return func(s *state) error {
		for _, sc := range scanners {
			if err := sc(s); err != nil {
				return err
			}
		}
		return nil
	}, nil
}

// read returns a scanner that evaluates a target's index, if it has one,
// reads a value from the input with fn, and sets the target to it. pos is the
// position of the statement.
func read[T any](pos lexer.Position, index func(*state) int, set func(*state, int, T), fn func(*Input) (T, error)) scanner {
	return func(s *state) error {
		i := 0
		if index != nil {
			i = index(s)
		}
		v, err := fn(s.input)
		if err != nil {
			if err == io.EOF {
				return ErrUnexpectedEOF{Pos: pos}
			}
			if e, ok := err.(ErrBadParse); ok {
				e.Pos = pos
				return e
			}
			return err
		}
		set(s, i, v)
		return nil
	}
}

func (c *compiler) check(n *ast.CheckStmt) (stmt, error) {
	stmts := make([]stmt, 0, len(n.ExprList))
	for k := range n.ExprList {
		x := &n.ExprList[k]
		o, err := c.expr(x)
		if err != nil {
			return nil, err
		}
		if o.typ != typBool {
			return nil, ErrInvalidOperation{Pos: x.Pos}
		}
		cond := o.b
		pos := n.Pos
		values := c.variables(x)
		stmts = append(stmts, func(s *state) {
			if !cond(s) {
				panic(ErrCheckError{Pos: pos, Cursor: s.input.cur, Expr: x, Values: values(s)})
			}
		})
	}
	return sequence(stmts), nil
}

// variables returns a function that collects the values of the names that
// the expression n refers to, as they resolve in the current scope.
func (c *compiler) variables(n *ast.Expr) func(*state) Values {
	syms := map[string]*symbol{}
	ast.Inspect(n, func(n ast.Node) bool {
		if v, ok := n.(*ast.Variable); ok {
			if sym := c.scope.lookup(v.Ident); sym != nil {
				syms[v.Ident] = sym
			}
		}
		return true
	})
	return func(s *state) Values {
		values := Values{}
		for name, sym := range syms {
			values[name] = symbolValue(sym, s)
		}
		return values
	}
}

func (c *compiler) ifStmt(n *ast.IfStmt) (stmt, error) {
	type branch struct {
		cond boolExpr // nil for a final else
		body stmt
	}

	branches := make([]branch, len(n.Branches))
	for k := range n.Branches {
		b := &n.Branches[k]
		if b.Condition != nil {
			o, err := c.expr(b.Condition)
			if err != nil {
				return nil, err
			}
			if o.typ != typBool {
				return nil, ErrInvalidOperation{Pos: b.Condition.Pos}
			}
			branches[k].cond = o.b
		}
		body, err := c.nested(&b.Block)
		if err != nil {
			return nil, err
		}
		branches[k].body = body
	}

	return func(s *state) {
		for k := range branches {
			b := &branches[k]
			if b.cond == nil || b.cond(s) {
				b.body(s)
				return
			}
		}
	}, nil
}

// forStmt compiles the for statement n at pos.
func (c *compiler) forStmt(pos lexer.Position, n *ast.ForStmt) (stmt, error) {
	if n.Range != nil {
		return c.forRange(pos, n)
	}

	var (
		scan scanner
		err  error
	)
	if n.Scan != nil {
		scan, err = c.scan(n.Scan.Pos, n.Scan.RefList, false)
	} else {
		scan, err = c.scan(n.Scanln.Pos, n.Scanln.RefList, true)
	}
	if err != nil {
		return nil, err
	}
	body, err := c.nested(&n.Block)
	if err != nil {
		return nil, err
	}

	// The loop ends when the input runs out during the scan.
	return func(s *state) {
		for {
			if err := scan(s); err != nil {
				if errors.As(err, &ErrUnexpectedEOF{}) {
					return
				}
				panic(err)
			}
			body(s)
		}
	}, nil
}

// forRange compiles a for statement with a range clause. The index is
// declared in the scope of the loop's body, and holds the loop's counter, so
// assigning to it in the body affects the iteration.
func (c *compiler) forRange(pos lexer.Position, n *ast.ForStmt) (stmt, error) {
	bounds := [2]intExpr{}
	for k, x := range []*ast.Expr{&n.Range.Low, &n.Range.High} {
		o, err := c.expr(x)
		if err != nil {
			return nil, err
		}
		if !o.typ.isInteger() {
			return nil, ErrInvalidOperation{Pos: x.Pos}
		}
		bounds[k] = convert(o, typInt64).i
	}
	low, high := bounds[0], bounds[1]

	outer := c.scope
	c.scope = outer.child()
	defer func() { c.scope = outer }()

	sym, err := c.scope.declare(pos, n.Range.Index, typInt)
	if err != nil {
		return nil, err
	}
	c.record(n.Range, typInt)
	slot := sym.slot
	body, err := c.block(&n.Block)
	if err != nil {
		return nil, err
	}

	return func(s *state) {
		end := high(s)
		for s.ints[slot] = low(s); s.ints[slot] < end; s.ints[slot]++ {
			body(s)
		}
	}, nil
}
