// Copyright 2020 Furqan Software Ltd. All rights reserved.

// Package code provides utilities for code generation.
package code

import (
	"bytes"
	"fmt"
	"strings"
)

// Writer is an indentation-aware code writer.
type Writer struct {
	buf *bytes.Buffer

	indent string
	d      int

	r, c int
}

// NewWriter returns a new Writer that uses the given string for each
// indentation level.
func NewWriter(indent string) *Writer {
	return &Writer{
		buf:    &bytes.Buffer{},
		indent: indent,
	}
}

func (w *Writer) Len() int {
	return w.buf.Len()
}

func (w *Writer) Bytes() []byte {
	return w.buf.Bytes()
}

func (w *Writer) Indent(d int) {
	w.d += d
}

func (w *Writer) printIndent() {
	if w.d > 0 && w.c == 0 {
		n, _ := fmt.Fprint(w.buf, strings.Repeat(w.indent, w.d))
		w.c += n
	}
}

func (w *Writer) Print(a ...interface{}) {
	w.printIndent()
	n, _ := fmt.Fprint(w.buf, a...)
	w.c += n
}

func (w *Writer) Printf(format string, a ...interface{}) {
	w.printIndent()
	n, _ := fmt.Fprintf(w.buf, format, a...)
	w.c += n
}

// Println writes its arguments and ends the line. With no arguments at the
// start of a line, it writes an empty line without indentation.
func (w *Writer) Println(a ...interface{}) {
	if len(a) > 0 {
		w.printIndent()
	}
	fmt.Fprintln(w.buf, a...)
	w.r++
	w.c = 0
}
