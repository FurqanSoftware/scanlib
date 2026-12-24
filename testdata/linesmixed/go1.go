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
	var title string
	_ = title
	title, _ = readLine(in)
	L := make([]string, N)
	for i := 0; i < N; i++ {
		var k int
		fmt.Fscan(in, &k)
		in.ReadString('\n')
		L[i], _ = readLine(in)
	}
}
