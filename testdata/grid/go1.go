package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var R, C int
	fmt.Fscan(in, &R, &C)
	G := make([]string, R)
	for i := 0; i < R; i++ {
		fmt.Fscan(in, &G[i])
	}
}
