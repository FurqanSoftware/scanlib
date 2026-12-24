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
	for i := 0; i < N-1; i++ {
		var U, V int
		fmt.Fscan(in, &U, &V)
	}
	for i := 0; i < Q; i++ {
		var op string
		fmt.Fscan(in, &op)
		var A, B int
		if op == "Add" {
			fmt.Fscan(in, &A, &B)
		} else if op == "Remove" {
			fmt.Fscan(in, &A, &B)
		}
	}
}
