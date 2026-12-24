package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var N, M int
	fmt.Fscan(in, &N, &M)
	G := make([][]int, N)
	for i := range G {
		G[i] = make([]int, M)
	}
	_ = G
	var r, c int
	fmt.Fscan(in, &r, &c)
}
