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
	A := make([]int, N)
	var s int
	for i := 0; i < N; i++ {
		fmt.Fscan(in, &A[i])
		s = s + A[i]
	}
}
