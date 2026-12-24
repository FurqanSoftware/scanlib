package main

import (
	"bufio"
	"os"
	"strings"
)

func readLine(in *bufio.Reader) (string, error) {
	line, err := in.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimSuffix(line, "\n"), nil
}

func main() {
	in := bufio.NewReader(os.Stdin)

	var S string
	_ = S
	S, _ = readLine(in)
	var A, B string
	_ = A
	_ = B
	A, _ = readLine(in)
	B, _ = readLine(in)
}
