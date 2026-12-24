// Package eval evaluates a Scanspec AST against input data, scanning values
// and validating constraints.
package eval

import (
	"context"
	"io"

	"git.furqansoftware.net/toph/scanlib/ast"
)

// evaluator holds what the options of an evaluation configure.
type evaluator struct {
	Input *Input
	ctx   context.Context
}

// Evaluate executes a Scanspec AST against the provided input, returning the
// values of the variables declared at the top level of the spec. It returns an
// error if the spec has an error, which is found before any input is read, or
// if the input can't be scanned or fails a check.
func Evaluate(source *ast.Source, input io.Reader, options ...Option) (values Values, err error) {
	e := evaluator{}
	e.Input, err = newInput(input)
	if err != nil {
		return nil, err
	}

	for _, o := range options {
		o.apply(&e)
	}
	if e.ctx == nil {
		e.ctx = context.Background()
	}

	p, err := compile(source)
	if err != nil {
		return nil, err
	}
	return p.evaluate(e.ctx, e.Input)
}
