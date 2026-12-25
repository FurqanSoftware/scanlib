package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"git.furqansoftware.net/toph/scanlib/gen"
)

func TestEvalFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scanspec")
	spec := "var A, B int\nscan A, B\ncheck A >= 0, A < 10\neol\neof\n"
	if err := os.WriteFile(path, []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := evalFile(path, strings.NewReader("3 2\n")); err != nil {
		t.Errorf("valid input: err = %v", err)
	}

	err := evalFile(path, strings.NewReader("30 2\n"))
	if want := "3:1~1:3: check error A<10 (A=30)"; err == nil || err.Error() != want {
		t.Errorf("invalid input: err = %v, want %q", err, want)
	}

	if err := evalFile(path+".missing", strings.NewReader("")); err == nil {
		t.Error("missing spec: err = nil")
	}
}

func TestCheckFiles(t *testing.T) {
	dir := t.TempDir()
	write := func(name, spec string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(spec), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}

	good := write("good.scanspec", "var N int\nscan N\ncheck N > 0\neol\neof\n")
	undefined := write("undefined.scanspec", "var N int\nscan N\ncheck n > 0\n")
	mismatch := write("mismatch.scanspec", "var N int\nvar S string\nif N > 0\n\tN = S\nend\n")
	syntax := write("syntax.scanspec", "var N\n")

	var buf bytes.Buffer
	failed, err := checkFiles(&buf, []string{good, undefined, mismatch, good})
	if err != nil {
		t.Fatal(err)
	}
	if failed != 2 {
		t.Errorf("failed = %d, want 2", failed)
	}
	want := undefined + ": 3:7: undefined: n\n" +
		mismatch + ": 4:2: invalid operation\n"
	if got := buf.String(); got != want {
		t.Errorf("output = %q, want %q", got, want)
	}

	// A file that doesn't parse is reported like any other failing file.
	buf.Reset()
	failed, err = checkFiles(&buf, []string{syntax})
	if err != nil {
		t.Fatal(err)
	}
	if failed != 1 {
		t.Errorf("failed = %d, want 1", failed)
	}
	if got, prefix := buf.String(), syntax+": "+syntax+":1:"; len(got) < len(prefix) || got[:len(prefix)] != prefix {
		t.Errorf("output = %q, want prefix %q", got, prefix)
	}

	// A file that can't be read stops the run.
	buf.Reset()
	failed, err = checkFiles(&buf, []string{undefined, filepath.Join(dir, "missing.scanspec"), mismatch})
	if err == nil {
		t.Error("err = nil for a missing file")
	}
	if failed != 1 {
		t.Errorf("failed = %d before the missing file, want 1", failed)
	}
}

func TestGenFile(t *testing.T) {
	dir := t.TempDir()
	write := func(name, spec string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(spec), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}

	good := write("good.scanspec", "var A, B int\nscan A, B\ncheck A > 0\neol\neof\n")
	lines := write("lines.scanspec", "var S string\nscanln S\n")
	undefined := write("undefined.scanspec", "var N int\nscan M\n")

	var buf bytes.Buffer
	if err := genFile(&buf, "py3", good); err != nil {
		t.Fatal(err)
	}
	if got, want := buf.String(), "A, B = map(int, input().split())\n"; got != want {
		t.Errorf("py3: output = %q, want %q", got, want)
	}

	// Every language generates code for a spec they all support.
	for _, language := range gen.Languages() {
		buf.Reset()
		if err := genFile(&buf, language, good); err != nil || buf.Len() == 0 {
			t.Errorf("%s: err = %v, %d bytes written", language, err, buf.Len())
		}
	}

	// Errors leave nothing written.
	buf.Reset()
	if err := genFile(&buf, "c99", lines); !errors.Is(err, gen.ErrUnsupported) {
		t.Errorf("unsupported spec: err = %v, want gen.ErrUnsupported", err)
	}
	if err := genFile(&buf, "c99", undefined); err == nil || errors.Is(err, gen.ErrUnsupported) {
		t.Errorf("spec with an error: err = %v, want the error of the spec", err)
	}
	if err := genFile(&buf, "cobol", good); !errors.Is(err, gen.ErrUnknownLanguage) || !strings.Contains(err.Error(), "c99, cpp14, d8, go1, java8, nodejs10, py3") {
		t.Errorf("unknown language: err = %v, want one listing the languages", err)
	}
	if err := genFile(&buf, "py3", filepath.Join(dir, "missing.scanspec")); err == nil {
		t.Error("missing spec: err = nil")
	}
	if buf.Len() != 0 {
		t.Errorf("errors wrote %q", buf.String())
	}
}
