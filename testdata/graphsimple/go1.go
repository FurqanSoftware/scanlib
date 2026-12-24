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
	U := make([]int, M)
	V := make([]int, M)
	for i := 0; i < M; i++ {
		fmt.Fscan(in, &U[i], &V[i])
	}
}
