package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
