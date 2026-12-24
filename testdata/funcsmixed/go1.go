package main

import (
	"bufio"
	"fmt"
	"os"
)

func abs[T int | int64 | float32 | float64](x T) T {
	if x < 0 {
		return -x
	}
	return x
}

func main() {
	in := bufio.NewReader(os.Stdin)

	var N int
	var M int64
	var S string
	fmt.Fscan(in, &N, &M, &S)
	var lo, hi int64
	_ = lo
	_ = hi
	lo = min(int64(N), M)
	hi = max(M, 10)
	var d int
	_ = d
	d = abs(N - len(S))
	A := make([]int, max(N, len(S)))
	for i := 0; i < min(N, len(S)); i++ {
		fmt.Fscan(in, &A[i])
	}
}
