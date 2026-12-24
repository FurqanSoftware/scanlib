package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var N, Q int
	fmt.Fscan(in, &N, &Q)
	A := make([]int, N)
	for i := 0; i < N; i++ {
		fmt.Fscan(in, &A[i])
	}
	for i := 0; i < Q; i++ {
		var q, P, C, L, R, K int
		fmt.Fscan(in, &q)
		if q == 1 {
			fmt.Fscan(in, &P, &C)
		} else if q == 2 {
			fmt.Fscan(in, &L, &R, &K)
		}
	}
}
