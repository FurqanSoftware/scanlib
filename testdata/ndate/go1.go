package main

import (
	"bufio"
	"fmt"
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

	var N int
	fmt.Fscan(in, &N)
	in.ReadString('\n')
	for i := 0; i < N; i++ {
		var G string
		_ = G
		G, _ = readLine(in)
	}
	var Q int
	fmt.Fscan(in, &Q)
	in.ReadString('\n')
	for i := 0; i < Q; i++ {
		var Ql string
		_ = Ql
		Ql, _ = readLine(in)
		var Qr string
		_ = Qr
		Qr, _ = readLine(in)
	}
}
