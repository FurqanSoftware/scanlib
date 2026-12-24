package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var X, Y, Z int
	fmt.Fscan(in, &X, &Y, &Z)
	C := make([][][]int64, X)
	for i := range C {
		C[i] = make([][]int64, Y)
		for j := range C[i] {
			C[i][j] = make([]int64, Z)
		}
	}
	for i := 0; i < X; i++ {
		for j := 0; j < Y; j++ {
			for k := 0; k < Z; k++ {
				fmt.Fscan(in, &C[i][j][k])
			}
		}
	}
}
