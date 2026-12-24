package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var T int
	fmt.Fscan(in, &T)
	for i := 0; i < T; i++ {
		var n, q int
		fmt.Fscan(in, &n, &q)
		A := make([]int, n)
		for j := 0; j < n; j++ {
			fmt.Fscan(in, &A[j])
		}
		for j := 0; j < q; j++ {
			var c, x, y, idx int
			fmt.Fscan(in, &c)
			if c == 1 {
				fmt.Fscan(in, &x, &y)
			} else if c == 2 {
				fmt.Fscan(in, &idx)
			}
		}
	}
}
