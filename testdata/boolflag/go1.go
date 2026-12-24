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
	var big, odd bool
	_ = big
	_ = odd
	var M int64
	if N > 1000 {
		big = true
		A := make([]int, N)
		for i := 0; i < N; i++ {
			fmt.Fscan(in, &A[i])
		}
	} else if N == 0 || N == 1 {
		big = false
	} else {
		fmt.Fscan(in, &M)
		odd = (M-5000000000)/2*2 != M-5000000000
	}
}
