package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var N int
	fmt.Fscan(in, &N)
	U := make([]int, N-1)
	V := make([]int, N-1)
	for i := 0; i < N-1; i++ {
		fmt.Fscan(in, &U[i], &V[i])
	}
}
