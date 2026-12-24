package code

import "testing"

func TestWriterPrintln(t *testing.T) {
	w := NewWriter("\t")
	w.Println("a {")
	w.Indent(1)
	w.Println("b;")
	w.Println()
	w.Print("c")
	w.Println()
	w.Indent(-1)
	w.Println("}")

	// An empty line has no indentation, and ending a line that was started
	// with Print doesn't add any.
	want := "a {\n\tb;\n\n\tc\n}\n"
	if got := string(w.Bytes()); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
