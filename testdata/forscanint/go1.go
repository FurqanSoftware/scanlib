package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var a, b int
	var n int
	for {
		if _, err := fmt.Fscan(in, &a, &b); err != nil {
			break
		}
		n = n + 1
	}
}
